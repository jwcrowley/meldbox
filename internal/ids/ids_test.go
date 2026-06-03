package ids

import "testing"

func TestNewID(t *testing.T) {
	id, err := New(14)
	if err != nil {
		t.Fatal(err)
	}
	if len(id) != 14 {
		t.Fatalf("len(id) = %d, want 14", len(id))
	}
	for _, ch := range id {
		if !contains(alphabet, byte(ch)) {
			t.Fatalf("id contains unexpected character %q", ch)
		}
	}
}

func TestNewRejectsShortLength(t *testing.T) {
	if _, err := New(4); err == nil {
		t.Fatal("expected error")
	}
}

func contains(s string, b byte) bool {
	for i := range s {
		if s[i] == b {
			return true
		}
	}
	return false
}
