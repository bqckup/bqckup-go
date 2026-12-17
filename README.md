# Bqckup

**Fast, simple, and reliable backups for files and databases.**

Bqckup is a self-hosted command-line backup tool for Linux servers. It backs
up files, MySQL/MariaDB, and PostgreSQL databases to local storage, Amazon S3,
Cloudflare R2, or another S3-compatible service.

> **Backup and forget.** Configure each site once, run Bqckup from your system
> scheduler, and keep control of your data, credentials, and storage provider.

## Features

- File and directory backups
- MySQL/MariaDB and PostgreSQL database exports
- Full `.tar.gz` archives and compressed SQL dumps
- Database-only reruns that leave file backups untouched
- Encrypted, deduplicated incremental file snapshots
- Local, Amazon S3, Cloudflare R2, and S3-compatible storage
- Multiple required destinations per site
- Local SQLite history for every backup run
- Configuration validation and environment diagnostics
- Text and JSON command output
- No external Restic binary required

## Installation

### From a clone

```bash
git clone https://github.com/bqckup/bqckup-go.git
cd bqckup-go
sudo make setup
```

### With the installer

```bash
curl -fsSL https://raw.githubusercontent.com/bqckup/bqckup-go/main/scripts/install.sh | sudo bash
```

### Build manually

```bash
make build
sudo make install
```

Building from source requires Linux, Go 1.26, GCC, and CGO. Install
`mysqldump` or `pg_dump` only for the database types you back up.

## Quick start

Initialize the default configuration tree:

```bash
sudo bqckup init
sudoedit /etc/bqckup/config/storages.yaml
sudoedit /etc/bqckup/sites/example.yaml
sudo chmod 600 /etc/bqckup/config/storages.yaml /etc/bqckup/sites/*.yaml
```

Set the example site's source paths and destination, change `enabled` to
`true`, then validate and run it:

```bash
sudo bqckup config validate
sudo bqckup doctor
sudo bqckup backup run example --force
sudo bqckup history list --details
```

## Configuration

The default configuration directory is `/etc/bqckup`:

```text
/etc/bqckup/bqckup.yaml
/etc/bqckup/config/storages.yaml
/etc/bqckup/sites/<site>.yaml
```

Ready-to-edit examples are in [`configs/`](configs/). Use
`--config-dir <directory>` to load a different configuration tree.

Common options:

| Field | Available values |
| --- | --- |
| `backup_prefix` | optional safe relative path below `bqckup/` |
| `app.log_level` | `debug`, `info`, `warn`, `error` |
| `storage.type` | `local`, `s3`, `r2` |
| `site.backup_mode` | `full` (default), `incremental` |
| `database.engine` | `mysql`, `postgres` |
| `database.auto_repair` | `false` by default; opt-in MyISAM/Aria repair after a corruption error |
| `notifications.channels.<name>.type` | `smtp`, `webhook`, `discord` |
| `notifications.routes[].events[]` | `all`, `backup_failed`, `backup_partial`, `backup_cancelled`, `backup_skipped`, `backup_no_change`, `backup_succeeded`, `daily_report`, `monthly_report` |

In examples, replace placeholders such as `<site>`, `<password>`, `<bucket>`,
and `<webhook-url>` with real values. Do not copy angle-bracket placeholders
into a production configuration.

The `configs/sites/failure-test.yaml` example is intentionally enabled and
uses a missing source path so notification and failure-history behavior can be
tested with `bqckup backup run failure-test --force`.

The installer creates `/var/log/bqckup` and configures
`/var/log/bqckup/bqckup.log` as the default operational log.

Credential-bearing YAML files must be regular files, not symbolic links, and
must have mode `0600`. Never commit real passwords or storage keys.

Each `backup run` also copies every site YAML, including disabled sites, to
`bqckup/<backup_prefix>/<server_id>/config/<filename>.yaml` in every storage
referenced by an enabled site. These are plaintext recovery copies and are replaced
atomically; keep every destination private.

To convert a legacy configuration tree, install PyYAML and run:

```bash
python3 -m pip install -r scripts/requirements-converter.txt
sudo mv /etc/bqckup /etc/bqckup_old
python3 scripts/convert_legacy_config.py
sudo bqckup --config-dir /etc/bqckup config validate
```

Without arguments, it reads `/etc/bqckup_old` and writes `/etc/bqckup`. If old
files are still in `/etc/bqckup`, they are preserved first. Use `--input-dir`
and `--output-dir` for another layout. The converter never prints credentials,
does not modify the preserved tree, skips existing schema-v2 files, maps
legacy `remote_url` storage entries to the v2 `credentials.source: remote`
form, and maps legacy database type `postgresql` to `postgres`. The generated
root file includes an empty `backup_prefix` so the namespace can be set
explicitly without changing the legacy layout by default.

## Backup modes

### Full backup

Full mode is the default. It creates portable `.tar.gz` file archives and
compressed `.sql.gz` database dumps below
`bqckup/<server_id>/<site>/<DD-Month-YYYY>/<HH-mm-ss>-<package>.gz` in each destination.
Set optional `backup_prefix` in `bqckup.yaml` to place the server namespace
below `bqckup/<backup_prefix>/`.
If a child file disappears during archive creation, bqckup retries it briefly
and saves the remaining archive as `partial` when it is still unavailable.

### Incremental backup

Incremental mode stores encrypted, deduplicated file snapshots below
`bqckup/<server_id>/<site>/incremental-backup/` in each destination. Set `backup_mode: incremental` and set
`incremental.password` directly to the repository password. Keep the site YAML
as a regular, non-symlink file with mode `0600`. The built-in engine is always
used. A run is `success` when every source entry in the configured scope was
read, `partial` when an incomplete but usable snapshot was saved, and `failed`
when a root source, repository, destination, or database operation could not
complete. Retention cleanup errors are recorded as warnings after a successful
backup and do not change its `success` status. A cancelled run remains
`cancelled`. Excluded paths are outside the configured scope and do not make a
run partial.

## Commands

```text
bqckup init
bqckup config validate
bqckup config fix-permissions
bqckup doctor [--site <name>]
bqckup database check <site> --source <name>
bqckup database repair <site> --source <name> --table <table> --force
bqckup backup list
bqckup backup summary [--site <name>]
bqckup backup run <site> [--force] [--database]
bqckup backup active [--site <name>]
bqckup backup stop <site> [--timeout 1m]
bqckup backup stop --all [--timeout 1m]
bqckup backup check <site> --destination <name> [--read-data]
bqckup backup unlock <site>
bqckup backup snapshots <site> --destination <name>
bqckup backup restore <site> --destination <name> --target <directory>
bqckup storage list <destination> --site <site>
bqckup storage link <destination> --key <key>
bqckup history list [--site <name>] [--limit <n>] [--details]
bqckup update [--version <version>]
bqckup version
```

`storage link` prints a temporary download URL (24h by default, up to 168h).
A browser saves the package as `<site>_<YYYY-MM-DD>_<HHMM>_files.tar.gz` or
`<site>_<YYYY-MM-DD>_<HHMM>_database.sql.gz` (`database-<name>.sql.gz` when the
site has several databases). Stored object names do not change. With `wget`,
add `--content-disposition` to use the same name.

Use `--output json` for machine-readable output. Run `bqckup --help` or any
subcommand with `--help` to see all available options. In text mode,
`backup run` reports each site as soon as it starts and prints its result as
soon as it finishes; batch runs can finish out of configuration order because
independent full and incremental sites run concurrently. Single-site runs show
a loading spinner in an interactive terminal (or a five-second heartbeat when
redirected). JSON mode suppresses progress text.
`update` likewise shows an interactive spinner (or a five-second heartbeat
when redirected) while it downloads, verifies, and installs the release.

`storage list` displays full-mode archives as stored objects. For incremental
sites it displays file snapshots separately; when the site has enabled
databases, a `DATABASE PACKAGES` section also lists the timestamped database
exports.

`backup run --force` ignores only the configured minimum backup interval. It
does not bypass the per-site lock while another backup of that site is active.
Use `backup run <site> --database --force` to export enabled databases only;
the option requires one site, skips full and incremental file backup work, and
does not reset the interval for the next full backup. Database-only runs do not
apply set retention, so their SQL dumps are not automatically removed by
`keep_last`.

For full-mode archives and database dumps with a known estimate, Bqckup checks
free space in its local temporary directory before writing the artifact. It
reserves the larger of 10% or 64 MiB; remote S3/R2 quota remains verified by
the upload itself because providers do not expose a reliable capacity check.

`backup active` is a local Linux process view. It reports `running` only when
the held site lock has a verified PID identity, `stale` when history still says
`running` after that process/lock has gone, and `unknown` for a legacy or
corrupt held lock. Use `backup stop <site>` only for a verified single-site
process, or `backup stop --all` when a batch process owns multiple site locks.
Stop sends SIGTERM and waits for normal cleanup; it never sends SIGKILL,
removes locks, rewrites history, or starts another backup.

`backup check` supports both modes. For full backups it verifies every package
from the latest successful run at the selected destination; `--read-data`
streams each package and verifies its SHA-256. For incremental backups it
checks repository metadata and optionally authenticates all stored data.

## Notifications

Add an optional `notifications:` section to `bqckup.yaml`:

```yaml
notifications:
  channels:
    email:
      type: smtp
      host: <smtp-host>
      port: 587
      username: <smtp-user>
      password: <smtp-password>
      from: <sender-address>
      to: [<recipient-address>]
  routes:
    # events: all | backup_failed | backup_partial | backup_cancelled | backup_skipped | backup_no_change | backup_succeeded | daily_report | monthly_report
    - events: [backup_failed]
      channels: [email]
```

Available channel types are `smtp`, `webhook`, and `discord`. Partial runs use
the `backup_partial` event. Successful runs emit `backup_succeeded`; route it
to receive recovery signals after a failure. A `minimum_interval` skip emits
`backup_skipped` without creating a history run; route it for an alert. Lock
contention and preflight failures stay silent. Delivery is best effort and
never changes the run result or history.
Keep credential-bearing root YAML at mode `0600`; `config validate` checks URL
format and permissions.

## Scheduling

Run Bqckup with cron, systemd timers, or another scheduler. A daily cron job
for one site could look like this:

```cron
0 2 * * * root /usr/bin/bqckup backup run example
0 5 * * 0 root /usr/bin/bqckup backup check example --destination local-primary --read-data
```

Run the integrity check after the backup window, not concurrently with the
same site's backup. A check complements—but does not replace—a regular restore
drill into an isolated directory and test database.

## Help and contributing

The [User Guide](USER-GUIDE.md) covers complete configuration examples, daily
operations, troubleshooting, and security guidance. Report bugs or propose
features through this repository's GitHub issues and pull requests.

See [CHANGELOG.md](CHANGELOG.md) for release notes. Bqckup is released under
the [MIT License](LICENSE).

### Quiet incident notifications

Files that disappear after directory enumeration remain recorded as `partial`
with category `source_disappeared`. They appear in history and scheduled reports,
but do not trigger immediate notifications. Missing configured roots, permission
errors, and mixed failures still alert. Partial backups never prune complete
recovery sets. No cache list or application profile is required.

For failed, partial, and cancelled runs, each channel sends the first incident
and at most one reminder per 24 hours for the same event/category/message.
Changed errors alert immediately. Delivery state survives CLI restarts in SQLite;
failed deliveries remain eligible for retry on a subsequent run. A complete
successful or no-change run sends one recovery to channels with an open incident,
even when their route only selects failures. Database-only runs have separate
incident state and cannot close a full-backup incident. Routine success messages
and minimum-interval skip messages are suppressed. Per-run facts and failure counts remain in local history;
external webhook consumers only receive delivered alerts and recoveries, not
an update for every suppressed run.

Database connection-limit, lock, and access errors use fixed diagnostic messages
without exposing exporter stderr. This does not remove MyISAM table locks or
repair network routing. Persistent upload queues and chunked database exports
are not implemented by this change.
