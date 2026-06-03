# Upgrade Procedure

1. Read release notes.
2. Back up SQLite with `docs/backup-restore.md`.
3. Pull or build the new image/binary.
4. Restart Meldbox.
5. Check `/readyz` and `/version`.
6. Create and retrieve a test paste.

Migrations run on startup. Roll back by stopping Meldbox, restoring the previous binary/image, and restoring the pre-upgrade database backup if a migration changed schema.
