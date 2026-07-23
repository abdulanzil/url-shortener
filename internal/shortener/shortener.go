// Package shortener generates short codes and validates input URLs.
package shortener

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/url"
	"strings"
)

// base62 is the code alphabet: URL-safe, case-sensitive, no special chars.
const base62 = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// CodeLength of 7 gives 62^7 (~3.5 trillion) possible codes, making random
// collisions negligible at small scale while keeping links compact.
const CodeLength = 7

// GenerateCode returns a cryptographically random base62 code.
// crypto/rand avoids the predictability of math/rand, so codes cannot be
// guessed or enumerated by a third party.
func GenerateCode() (string, error) {
	var sb strings.Builder
	sb.Grow(CodeLength)

	max := big.NewInt(int64(len(base62)))
	for i := 0; i < CodeLength; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generating random index: %w", err)
		}
		sb.WriteByte(base62[n.Int64()])
	}
	return sb.String(), nil
}

// ValidateURL rejects anything that is not an absolute http or https URL,
// preventing open-redirect abuse via schemes like javascript: or file:.
func ValidateURL(raw string) error {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("unsupported scheme %q: only http and https are allowed", parsed.Scheme)
	}
	if parsed.Host == "" {
		return fmt.Errorf("URL must include a host")
	}
	return nil
}
