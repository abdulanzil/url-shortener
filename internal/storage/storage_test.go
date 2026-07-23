package storage

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestSaveAndGet(t *testing.T) {
	store := NewMemoryStore()
	link := Link{Code: "abc1234", URL: "https://example.com", CreatedAt: time.Now()}

	if err := store.Save(link); err != nil {
		t.Fatalf("Save returned unexpected error: %v", err)
	}

	got, err := store.Get("abc1234")
	if err != nil {
		t.Fatalf("Get returned unexpected error: %v", err)
	}
	if got.URL != link.URL {
		t.Errorf("Get URL = %q, want %q", got.URL, link.URL)
	}
}

func TestSaveRejectsDuplicateCode(t *testing.T) {
	store := NewMemoryStore()
	link := Link{Code: "abc1234", URL: "https://example.com"}

	if err := store.Save(link); err != nil {
		t.Fatalf("first Save failed: %v", err)
	}
	if err := store.Save(link); !errors.Is(err, ErrCodeTaken) {
		t.Errorf("second Save error = %v, want ErrCodeTaken", err)
	}
}

func TestGetMissingCode(t *testing.T) {
	store := NewMemoryStore()

	if _, err := store.Get("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get error = %v, want ErrNotFound", err)
	}
}

func TestIncrementClicksIsConcurrencySafe(t *testing.T) {
	store := NewMemoryStore()
	if err := store.Save(Link{Code: "abc1234", URL: "https://example.com"}); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	const workers = 100
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			_ = store.IncrementClicks("abc1234")
		}()
	}
	wg.Wait()

	link, err := store.Get("abc1234")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if link.Clicks != workers {
		t.Errorf("Clicks = %d, want %d", link.Clicks, workers)
	}
}
