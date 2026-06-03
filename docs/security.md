# Security Notes

Meldbox is intended for trusted small groups, but it should still be deployed as an internet-facing service only behind HTTPS.

Recommended:

- Terminate TLS with Caddy.
- Use long random API keys and session secrets.
- Store secrets in a vault or root-readable env file.
- Keep default visibility as `private`.
- Keep metrics disabled unless protected.
- Back up the SQLite database.
- Do not enable public anonymous writes.

CORS is disabled by default. Browser mutations use CSRF tokens. Paste bodies are escaped in rendered HTML and served as `text/plain` from raw endpoints.
