package paste

import "time"

type Visibility string

const (
	VisibilityPrivate  Visibility = "private"
	VisibilityUnlisted Visibility = "unlisted"
	VisibilityShared   Visibility = "shared"
)

type Paste struct {
	ID            string     `json:"id"`
	Title         string     `json:"title,omitempty"`
	Filename      string     `json:"filename,omitempty"`
	Language      string     `json:"language,omitempty"`
	ContentType   string     `json:"content_type"`
	Visibility    Visibility `json:"visibility"`
	Body          string     `json:"body,omitempty"`
	BodySize      int64      `json:"body_size"`
	SHA256        string     `json:"sha256"`
	BurnAfterRead bool       `json:"burn_after_read"`
	ReadCount     int        `json:"read_count"`
	CreatedAt     time.Time  `json:"created_at"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
}

type CreatePaste struct {
	Title         string
	Filename      string
	Language      string
	ContentType   string
	Visibility    Visibility
	Body          string
	TTL           time.Duration
	BurnAfterRead bool
}

type ListQuery struct {
	Query      string
	Visibility string
	Limit      int
	Cursor     string
}

type Page struct {
	Pastes []Paste `json:"pastes"`
	Next   string  `json:"next_cursor,omitempty"`
}

type Response struct {
	Paste       Paste  `json:"paste"`
	ViewURL     string `json:"view_url"`
	RawURL      string `json:"raw_url"`
	MetadataURL string `json:"metadata_url"`
}
