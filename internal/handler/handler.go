// Package handler wires HTTP endpoints to the shortener and storage layers.
package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/abdulanzil/url-shortener/internal/shortener"
	"github.com/abdulanzil/url-shortener/internal/storage"
)

// maxCodeAttempts bounds collision retries so a pathological store cannot
// trap the handler in an infinite loop.
const maxCodeAttempts = 5

// Handler holds dependencies shared by all endpoints.
type Handler struct {
	store   storage.Store
	baseURL string
	logger  *slog.Logger
}

// New returns a Handler backed by the given store.
// baseURL is the public origin used to build full short links in responses.
func New(store storage.Store, baseURL string, logger *slog.Logger) *Handler {
	return &Handler{store: store, baseURL: baseURL, logger: logger}
}

// Routes registers all endpoints on a new ServeMux using Go 1.22
// method-and-path patterns.
func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shorten", h.shorten)
	mux.HandleFunc("GET /api/stats/{code}", h.stats)
	mux.HandleFunc("GET /{code}", h.redirect)
	mux.HandleFunc("GET /healthz", h.health)
	return mux
}

// shortenRequest is the JSON body accepted by POST /api/shorten.
type shortenRequest struct {
	URL string `json:"url"`
}

// shortenResponse is the JSON body returned on successful shortening.
type shortenResponse struct {
	Code     string `json:"code"`
	ShortURL string `json:"short_url"`
	URL      string `json:"url"`
}

// shorten validates the URL, generates a unique code, and stores the link.
func (h *Handler) shorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "request body must be JSON with a \"url\" field")
		return
	}

	if err := shortener.ValidateURL(req.URL); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Retry on collision: with 62^7 codes a clash is rare, but handling it
	// explicitly makes the invariant (one code, one URL) hold under any odds.
	var saved storage.Link
	for attempt := 0; attempt < maxCodeAttempts; attempt++ {
		code, err := shortener.GenerateCode()
		if err != nil {
			h.logger.Error("code generation failed", "error", err)
			h.writeError(w, http.StatusInternalServerError, "could not generate short code")
			return
		}

		link := storage.Link{Code: code, URL: req.URL, CreatedAt: time.Now().UTC()}
		err = h.store.Save(link)
		if err == nil {
			saved = link
			break
		}
		if !errors.Is(err, storage.ErrCodeTaken) {
			h.logger.Error("store save failed", "error", err)
			h.writeError(w, http.StatusInternalServerError, "could not save link")
			return
		}
	}
	if saved.Code == "" {
		h.writeError(w, http.StatusInternalServerError, "could not allocate a unique code")
		return
	}

	h.writeJSON(w, http.StatusCreated, shortenResponse{
		Code:     saved.Code,
		ShortURL: h.baseURL + "/" + saved.Code,
		URL:      saved.URL,
	})
}

// redirect resolves a code and issues a 302 to the original URL.
// 302 (not 301) keeps browsers from caching the hop, so every visit is
// counted and destinations remain editable in a future version.
func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	link, err := h.store.Get(code)
	if errors.Is(err, storage.ErrNotFound) {
		h.writeError(w, http.StatusNotFound, "short link not found")
		return
	}
	if err != nil {
		h.logger.Error("store get failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "lookup failed")
		return
	}

	// Click tracking is best-effort: a counter failure must never block the
	// user's redirect.
	if err := h.store.IncrementClicks(code); err != nil {
		h.logger.Warn("click increment failed", "code", code, "error", err)
	}

	http.Redirect(w, r, link.URL, http.StatusFound)
}

// stats returns the stored link, including its click count.
func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	link, err := h.store.Get(code)
	if errors.Is(err, storage.ErrNotFound) {
		h.writeError(w, http.StatusNotFound, "short link not found")
		return
	}
	if err != nil {
		h.logger.Error("store get failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "lookup failed")
		return
	}

	h.writeJSON(w, http.StatusOK, link)
}

// health reports liveness for load balancers and container orchestrators.
func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// writeJSON serializes v with the given status code.
func (h *Handler) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		h.logger.Error("response encoding failed", "error", err)
	}
}

// writeError returns a JSON error body with the given status code.
func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{"error": message})
}
