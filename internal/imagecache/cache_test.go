package imagecache

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

var tinyPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

func TestFetchDataURLAndCache(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(tinyPNG)
	}))
	defer srv.Close()

	cache := New(t.TempDir())
	first, err := cache.FetchDataURL(srv.URL + "/cover.png")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(first, "data:image/png;base64,") {
		t.Fatalf("unexpected data URL: %q", first[:min(40, len(first))])
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(first, "data:image/png;base64,"))
	if err != nil || len(raw) != len(tinyPNG) {
		t.Fatalf("decoded image mismatch: %v len=%d", err, len(raw))
	}

	second, err := cache.FetchDataURL(srv.URL + "/cover.png")
	if err != nil {
		t.Fatal(err)
	}
	if second != first {
		t.Error("cached response differs")
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Errorf("server hits = %d, want 1 (second call should use disk cache)", hits)
	}

	// A fresh cache instance on the same directory should also use the cache.
	fresh := New(cache.dir)
	if _, err := fresh.FetchDataURL(srv.URL + "/cover.png"); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Errorf("server hits after new cache instance = %d, want 1", hits)
	}
}

func TestFetchDataURLPassThrough(t *testing.T) {
	cache := New(t.TempDir())
	input := "data:image/png;base64,AAAA"
	got, err := cache.FetchDataURL(input)
	if err != nil || got != input {
		t.Fatalf("data URL pass-through failed: %q, %v", got, err)
	}
	if _, err := cache.FetchDataURL("data:text/html;base64,AAAA"); err == nil {
		t.Error("non-image data URL should be rejected")
	}
}

func TestFetchDataURLErrors(t *testing.T) {
	cache := New(t.TempDir())
	for _, u := range []string{"", "file:///C:/Windows/win.ini", "ftp://example.com/a.png", "not-a-url"} {
		if _, err := cache.FetchDataURL(u); err == nil {
			t.Errorf("FetchDataURL(%q) expected error", u)
		}
	}

	notImage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>not an image</html>"))
	}))
	defer notImage.Close()
	if _, err := cache.FetchDataURL(notImage.URL); err == nil {
		t.Error("expected error for non-image response")
	}

	notFound := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer notFound.Close()
	if _, err := cache.FetchDataURL(notFound.URL); err == nil {
		t.Error("expected error for 404 response")
	}
}
