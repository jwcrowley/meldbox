# Backup and Restore

Meldbox stores MVP data in one SQLite database.

Default path:

```text
/var/lib/meldbox/meldbox.db
```

## Online Backup

Use SQLite's backup command while the service is running:

```sh
sqlite3 /var/lib/meldbox/meldbox.db ".backup '/var/backups/meldbox/meldbox-$(date -u +%Y%m%dT%H%M%SZ).db'"
```

For Docker:

```sh
docker exec meldbox sh -c 'sqlite3 /var/lib/meldbox/meldbox.db ".backup /var/lib/meldbox/meldbox.backup.db"'
docker cp meldbox:/var/lib/meldbox/meldbox.backup.db ./meldbox.backup.db
```

## Cold Backup

```sh
systemctl stop meldbox
cp /var/lib/meldbox/meldbox.db /var/backups/meldbox/meldbox.db
systemctl start meldbox
```

If WAL files exist, copy `meldbox.db`, `meldbox.db-wal`, and `meldbox.db-shm` together.

## Restore

```sh
systemctl stop meldbox
install -o meldbox -g meldbox -m 0600 meldbox.backup.db /var/lib/meldbox/meldbox.db
systemctl start meldbox
curl http://127.0.0.1:8080/readyz
```

For Docker, stop the container, replace the database in the mounted volume, then start it again.

## Disaster Recovery

1. Provision a replacement host.
2. Install Meldbox with the same config secrets.
3. Restore the latest SQLite backup.
4. Point DNS or the reverse proxy to the new host.
5. Verify `/readyz`, login, paste creation, and raw retrieval.
