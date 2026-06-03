package sqlite

import (
	"context"
	"testing"
	"time"

	"gitlab.com/homelab/meldbox/internal/paste"
)

func TestSQLitePasteLifecycle(t *testing.T) {
	store, err := Open(t.TempDir() + "/meldbox.db")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	expires := time.Now().UTC().Add(time.Hour)
	created, err := store.Create(context.Background(), paste.Paste{
		ID:            "abc12345",
		ContentType:   "text/plain; charset=utf-8",
		Visibility:    paste.VisibilityPrivate,
		Body:          "hello",
		BodySize:      5,
		SHA256:        "hash",
		BurnAfterRead: true,
		CreatedAt:     time.Now().UTC(),
		ExpiresAt:     &expires,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "abc12345" {
		t.Fatalf("created id = %s", created.ID)
	}
	got, err := store.Get(context.Background(), "abc12345")
	if err != nil {
		t.Fatal(err)
	}
	if got.Body != "hello" || !got.BurnAfterRead {
		t.Fatalf("got = %#v", got)
	}
	page, err := store.List(context.Background(), paste.ListQuery{Limit: 10, Query: "hell"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Pastes) != 1 {
		t.Fatalf("len(page.Pastes) = %d", len(page.Pastes))
	}
	burned, err := store.MarkRead(context.Background(), "abc12345")
	if err != nil {
		t.Fatal(err)
	}
	if !burned {
		t.Fatal("expected burn-after-read to burn")
	}
	if _, err := store.Get(context.Background(), "abc12345"); !IsNotFound(err) {
		t.Fatalf("expected not found after burn, got %v", err)
	}
}

func TestSQLiteCleanupExpired(t *testing.T) {
	store, err := Open(t.TempDir() + "/meldbox.db")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	expired := time.Now().UTC().Add(-time.Minute)
	_, err = store.Create(context.Background(), paste.Paste{
		ID:          "expired1",
		ContentType: "text/plain; charset=utf-8",
		Visibility:  paste.VisibilityPrivate,
		Body:        "old",
		BodySize:    3,
		SHA256:      "hash",
		CreatedAt:   time.Now().UTC().Add(-time.Hour),
		ExpiresAt:   &expired,
	})
	if err != nil {
		t.Fatal(err)
	}
	count, err := store.CleanupExpired(context.Background(), time.Now().UTC(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("cleanup count = %d, want 1", count)
	}
	if _, err := store.Get(context.Background(), "expired1"); !IsNotFound(err) {
		t.Fatalf("expected not found after cleanup, got %v", err)
	}
}
