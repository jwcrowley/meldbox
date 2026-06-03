package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gitlab.com/homelab/meldbox/internal/config"
)

func TestParseTTL(t *testing.T) {
	ttl, err := parseTTL("24h")
	if err != nil {
		t.Fatal(err)
	}
	if ttl != 24*time.Hour {
		t.Fatalf("ttl = %s, want 24h", ttl)
	}
	if _, err := parseTTL("soon"); err == nil {
		t.Fatal("expected invalid ttl error")
	}
	if _, err := parseTTL("-1h"); err == nil {
		t.Fatal("expected negative ttl error")
	}
}

func TestReadCreateInputRejectsInvalidTTL(t *testing.T) {
	h := &Handler{cfg: config.Config{MaxPasteBytes: 1024}}
	req := httptest.NewRequest(http.MethodPost, "/api/pastes", strings.NewReader("hello"))
	req.Header.Set("X-Meldbox-TTL", "later")
	if _, _, err := h.readCreateInput(req); err == nil {
		t.Fatal("expected invalid ttl error")
	}
}

func TestReadCreateInputTooLargeStatus(t *testing.T) {
	h := &Handler{cfg: config.Config{MaxPasteBytes: 3}}
	req := httptest.NewRequest(http.MethodPost, "/api/pastes", strings.NewReader("hello"))
	_, _, err := h.readCreateInput(req)
	if err == nil {
		t.Fatal("expected max bytes error")
	}
	if got := statusForError(err); got != http.StatusRequestEntityTooLarge {
		t.Fatalf("statusForError = %d, want %d", got, http.StatusRequestEntityTooLarge)
	}
}
