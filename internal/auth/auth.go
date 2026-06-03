package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Role string

const (
	RoleRead  Role = "read"
	RoleWrite Role = "write"
	RoleAdmin Role = "admin"
)

type APIKey struct {
	Name   string
	Role   Role
	Secret string
}

type Options struct {
	UIUsername     string
	UIPasswordHash string
	SessionSecret  string
	SessionTTL     time.Duration
	CookieSecure   bool
	APIKeys        []APIKey
}

type Auth struct {
	uiUsername     string
	uiPasswordHash []byte
	sessionSecret  []byte
	sessionTTL     time.Duration
	cookieSecure   bool
	apiKeys        []APIKey
}

type Principal struct {
	Name string
	Role Role
	Kind string
}

func New(opts Options) (*Auth, error) {
	if opts.UIUsername == "" || opts.UIPasswordHash == "" || opts.SessionSecret == "" {
		return nil, errors.New("ui username, password hash, and session secret are required")
	}
	return &Auth{
		uiUsername:     opts.UIUsername,
		uiPasswordHash: []byte(opts.UIPasswordHash),
		sessionSecret:  []byte(opts.SessionSecret),
		sessionTTL:     opts.SessionTTL,
		cookieSecure:   opts.CookieSecure,
		apiKeys:        opts.APIKeys,
	}, nil
}

func (a *Auth) CheckLogin(username, password string) bool {
	if subtle.ConstantTimeCompare([]byte(username), []byte(a.uiUsername)) != 1 {
		_ = bcrypt.CompareHashAndPassword(a.uiPasswordHash, []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword(a.uiPasswordHash, []byte(password)) == nil
}

func (a *Auth) SetSession(w http.ResponseWriter, username string) error {
	exp := time.Now().Add(a.sessionTTL).Unix()
	nonce := make([]byte, 18)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	payload := username + "|" + base64.RawURLEncoding.EncodeToString(nonce) + "|" + strconv64(exp)
	sig := a.sign(payload)
	value := base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + sig
	http.SetCookie(w, &http.Cookie{
		Name:     "meldbox_session",
		Value:    value,
		Path:     "/",
		Expires:  time.Unix(exp, 0),
		MaxAge:   int(a.sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   a.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (a *Auth) ClearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "meldbox_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.cookieSecure, SameSite: http.SameSiteLaxMode})
}

func (a *Auth) SessionPrincipal(r *http.Request) (Principal, bool) {
	cookie, err := r.Cookie("meldbox_session")
	if err != nil || cookie.Value == "" {
		return Principal{}, false
	}
	pieces := strings.Split(cookie.Value, ".")
	if len(pieces) != 2 {
		return Principal{}, false
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(pieces[0])
	if err != nil {
		return Principal{}, false
	}
	payload := string(payloadBytes)
	if subtle.ConstantTimeCompare([]byte(a.sign(payload)), []byte(pieces[1])) != 1 {
		return Principal{}, false
	}
	fields := strings.Split(payload, "|")
	if len(fields) != 3 || fields[0] != a.uiUsername {
		return Principal{}, false
	}
	exp, ok := parseInt64(fields[2])
	if !ok || time.Now().Unix() > exp {
		return Principal{}, false
	}
	return Principal{Name: fields[0], Role: RoleAdmin, Kind: "ui"}, true
}

func (a *Auth) APIPrincipal(r *http.Request) (Principal, bool) {
	presented := r.Header.Get("X-API-Key")
	if presented == "" {
		if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			presented = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		}
	}
	if presented == "" {
		return Principal{}, false
	}
	for _, key := range a.apiKeys {
		if subtle.ConstantTimeCompare([]byte(presented), []byte(key.Secret)) == 1 {
			return Principal{Name: key.Name, Role: key.Role, Kind: "api"}, true
		}
	}
	return Principal{}, false
}

func HasRole(p Principal, required Role) bool {
	if p.Role == RoleAdmin {
		return true
	}
	if required == RoleRead {
		return p.Role == RoleRead || p.Role == RoleWrite
	}
	return p.Role == required
}

func (a *Auth) sign(payload string) string {
	mac := hmac.New(sha256.New, a.sessionSecret)
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func strconv64(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := v < 0
	if neg {
		v = -v
	}
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func parseInt64(s string) (int64, bool) {
	var out int64
	if s == "" {
		return 0, false
	}
	for i, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		if i > 18 {
			return 0, false
		}
		out = out*10 + int64(ch-'0')
	}
	return out, true
}
