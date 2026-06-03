package auth

import (
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestLoginSessionAndAPIKeys(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	a, err := New(Options{
		UIUsername:     "admin",
		UIPasswordHash: string(hash),
		SessionSecret:  "0123456789abcdef0123456789abcdef",
		SessionTTL:     time.Hour,
		APIKeys: []APIKey{
			{Name: "reader", Role: RoleRead, Secret: "read-secret"},
			{Name: "writer", Role: RoleWrite, Secret: "write-secret"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !a.CheckLogin("admin", "secret") {
		t.Fatal("expected login to succeed")
	}
	if a.CheckLogin("admin", "wrong") {
		t.Fatal("expected login to fail")
	}

	rr := httptest.NewRecorder()
	if err := a.SetSession(rr, "admin"); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/", nil)
	for _, cookie := range rr.Result().Cookies() {
		req.AddCookie(cookie)
	}
	p, ok := a.SessionPrincipal(req)
	if !ok || p.Role != RoleAdmin {
		t.Fatalf("session principal = %#v, %v", p, ok)
	}

	apiReq := httptest.NewRequest("GET", "/", nil)
	apiReq.Header.Set("X-API-Key", "write-secret")
	p, ok = a.APIPrincipal(apiReq)
	if !ok || p.Role != RoleWrite || !HasRole(p, RoleRead) {
		t.Fatalf("api principal = %#v, %v", p, ok)
	}
}
