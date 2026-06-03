package paste

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"gitlab.com/homelab/meldbox/internal/ids"
)

var (
	ErrEmpty      = errors.New("paste body is empty")
	ErrTooLarge   = errors.New("paste body exceeds configured maximum")
	ErrBadTTL     = errors.New("paste ttl exceeds configured maximum")
	ErrBadVisible = errors.New("invalid visibility")
)

type Store interface {
	Create(ctx context.Context, p Paste) (Paste, error)
	Get(ctx context.Context, id string) (Paste, error)
	List(ctx context.Context, q ListQuery) (Page, error)
	Delete(ctx context.Context, id string) error
	MarkRead(ctx context.Context, id string) (bool, error)
	CleanupExpired(ctx context.Context, now time.Time, limit int) (int, error)
	Health(ctx context.Context) error
}

type Options struct {
	BaseURL           string
	MaxPasteBytes     int64
	DefaultTTL        time.Duration
	MaxTTL            time.Duration
	DefaultVisibility string
	IDLength          int
	WriteKeyCanDelete bool
}

type Service struct {
	store Store
	opts  Options
}

func NewService(store Store, opts Options) *Service {
	return &Service{store: store, opts: opts}
}

func (s *Service) Create(ctx context.Context, in CreatePaste) (Response, error) {
	body := strings.TrimRight(in.Body, "\x00")
	if strings.TrimSpace(body) == "" {
		return Response{}, ErrEmpty
	}
	if int64(len([]byte(body))) > s.opts.MaxPasteBytes {
		return Response{}, ErrTooLarge
	}
	visibility := in.Visibility
	if visibility == "" {
		visibility = Visibility(s.opts.DefaultVisibility)
	}
	if !validVisibility(visibility) {
		return Response{}, ErrBadVisible
	}
	ttl := in.TTL
	if ttl == 0 {
		ttl = s.opts.DefaultTTL
	}
	if s.opts.MaxTTL > 0 && ttl > s.opts.MaxTTL {
		return Response{}, ErrBadTTL
	}
	var expiresAt *time.Time
	if ttl > 0 {
		exp := time.Now().UTC().Add(ttl)
		expiresAt = &exp
	}
	id, err := ids.New(s.opts.IDLength)
	if err != nil {
		return Response{}, err
	}
	hash := sha256.Sum256([]byte(body))
	contentType := strings.TrimSpace(in.ContentType)
	if contentType == "" {
		contentType = "text/plain; charset=utf-8"
	}
	p := Paste{
		ID:            id,
		Title:         strings.TrimSpace(in.Title),
		Filename:      strings.TrimSpace(in.Filename),
		Language:      strings.TrimSpace(in.Language),
		ContentType:   contentType,
		Visibility:    visibility,
		Body:          body,
		BodySize:      int64(len([]byte(body))),
		SHA256:        hex.EncodeToString(hash[:]),
		BurnAfterRead: in.BurnAfterRead,
		CreatedAt:     time.Now().UTC(),
		ExpiresAt:     expiresAt,
	}
	created, err := s.store.Create(ctx, p)
	if err != nil {
		return Response{}, err
	}
	return s.response(created), nil
}

func (s *Service) Get(ctx context.Context, id string) (Paste, error) {
	return s.store.Get(ctx, id)
}

func (s *Service) List(ctx context.Context, q ListQuery) (Page, error) {
	if q.Limit <= 0 || q.Limit > 100 {
		q.Limit = 25
	}
	return s.store.List(ctx, q)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.store.Delete(ctx, id)
}

func (s *Service) MarkRead(ctx context.Context, id string) (bool, error) {
	return s.store.MarkRead(ctx, id)
}

func (s *Service) ResponseFor(p Paste) Response {
	return s.response(p)
}

func (s *Service) response(p Paste) Response {
	base := strings.TrimRight(s.opts.BaseURL, "/")
	return Response{
		Paste:       p,
		ViewURL:     fmt.Sprintf("%s/p/%s", base, p.ID),
		RawURL:      fmt.Sprintf("%s/raw/%s", base, p.ID),
		MetadataURL: fmt.Sprintf("%s/api/pastes/%s/metadata", base, p.ID),
	}
}

func validVisibility(v Visibility) bool {
	return v == VisibilityPrivate || v == VisibilityUnlisted || v == VisibilityShared
}
