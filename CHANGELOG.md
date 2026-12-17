# Changelog

All notable changes to Bqckup are documented in this file.

## v1.0.15

- Allow `bqckup storage link --expires` up to 168h (7 days, the SigV4
  presigned-URL maximum). The default stays 24h.
- Add `bqckup backup rekey <site> --destination <dest> --new-password-file <file>`
  to replace an incremental repository password. The new key is verified
  before the old key file is removed; data stays readable. Update
  `incremental.password` in the site YAML right after a successful rekey.

## Unreleased

- Name `storage link` downloads after the site, backup date, and part, such as
  `site-a_2026-12-16_0821_files.tar.gz` or `site-a_2026-12-16_0821_database.sql.gz`,
  instead of the internal object name. Stored keys, retention, and listing are
  unchanged; keys in other layouts keep their object name.
- Deliver each routed backup result to webhook channels, including routine
  successes and skips; keep incident deduplication and recovery alerts for
  Discord and email channels.
- Keep disappearing descendants as partial backups without immediate alerts;
  retain skipped paths, daily report visibility, and complete recovery sets.
- Persist per-channel incident delivery state: first alert, reminders at most
  every 24 hours for unchanged errors, and one recovery for the same backup
  scope. Silence routine success and minimum-interval skip messages.
- Sync site configuration copies only to destinations used by enabled sites,
  while retaining disabled site YAML in the recovery copies.
- Explain database connection limits, locks, and access errors using fixed,
  credential-safe messages.


## v1.0.14

- Name new full backup folders and package time prefixes in the server process
  timezone, with dots in the local time prefix. Existing UTC keys remain
  readable by listing, retention, and download links.
- Send a `backup_skipped` notification when `minimum_interval` prevents a run,
  so matching routes can alert without changing backup history or skip status.

## v1.0.13

- Log the phase, path, and filesystem error for every source entry omitted from
  a partial file backup, while keeping the run status as `partial`.

- Add `sources.databases[].skip_events` for MySQL/MariaDB backups that need to
  omit scheduled events when the backup account lacks the `EVENT` privilege.
  The default remains to include events.

## v1.0.12

- Add opt-in automatic MyISAM/Aria repair during a database backup after a
  corruption-specific dump error, followed by a retry; omitted `auto_repair`
  remains false and InnoDB is never repaired automatically.

- Retry transient MySQL/MariaDB and PostgreSQL export failures sequentially
  with cleanup between attempts, and use the same transaction-safe MySQL dump
  options for doctor schema probes as normal database exports.
- Allow database doctor probes up to 60 seconds for larger schemas such as
  EPrints installations.
- Add explicit MySQL/MariaDB source database checks and guarded MyISAM/Aria
  table repair; InnoDB repair remains a recovery or restore operation.
- Add `backup run <site> --database` to export enabled databases without
  reprocessing full or incremental file backups. Database-only runs are tracked
  separately, do not reset the full-backup interval, and do not prune full
  backup sets.

## v1.0.11

- Preserve actionable local archive paths in operator failure notifications
  while keeping operational log diagnostics redacted.
- Convert legacy `remote_url` storage entries to the v2 remote credentials
  form and include an empty `backup_prefix` in generated root configuration.
- Make failed-backup notifications report only terminal facts: remove generic
  crash/timeout claims, category filler, and unconditional rerun advice.
- Restore incremental snapshots correctly when a configured source is a single
  file or multiple source roots share the same basename.
- Include MySQL/MariaDB Event Scheduler definitions in database dumps.
- Include the redacted cause chain in failed-backup notifications so operators
  can see the actual repository, archiver, or storage failure; Discord renders
  the failure as a bounded code block for readability.
- Sort incremental multi-root wrapper nodes so source paths do not fail backup
  when their configured order is not alphabetical.
- Copy all site YAML files, including disabled sites, to the server-level
  `config/` folder in each referenced destination on every backup run.
- Ignore Unix sockets such as PM2's `pub.sock` during full archive creation,
  while recording the ignored-socket count in the final JSON backup log.
- Emit `backup_succeeded` notifications after successful backup runs so
  webhook consumers can observe recovery after a failure.
- Include the configured `server_id` in all notification and scheduled report
  payloads to provide a stable host identity across network and container changes.

## v1.0.10

- Fix storage listing and retention for backups with a multi-segment
  `backup_prefix` and the readable full-backup date/run layout.

## v1.0.9

- Cap each full-archive file at the size recorded in its tar header, so an
  actively growing log file cannot fail a backup with `archive/tar: write too long`.

## v1.0.8

- Allow site YAML filenames to differ from `site.name`; duplicate site names
  and unsafe site names remain invalid.

## v1.0.7

- Automatically tighten loose modes on credential-bearing regular YAML files
  to `0600` during configuration load; symlink and non-regular protections
  remain strict.

## v1.0.6

- Add `config fix-permissions` to explicitly set credential-bearing regular
  configuration files to mode `0600` without weakening validation.

## v1.0.5

- Store new full backup package folders with the human-readable UTC date
  layout `DD-Month-YYYY` while retaining support for existing layouts.

## v1.0.4

- Check local temporary free space before creating a full archive or a
  database dump with a known size estimate.
- Add local `backup active` process visibility and SIGTERM-only `backup stop`
  controls. Verified lock-owner metadata distinguishes live, stale, and legacy
  unknown runs without allowing `--force` to bypass a site lock.
- Protect completed recovery points with per-run completion markers so failed
  or partial backups cannot consume `keep_last` slots or trigger retention.
- Extend `backup check` to full-mode backups, including package size and remote
  metadata checks plus optional end-to-end SHA-256 verification with
  `--read-data`.
- Simplify backup progress, logging, and storage internals while removing the
  unused progress-bar dependencies without changing the CLI contract.

- Send a standardized `bqckup/<version>` User-Agent header across all outbound
  HTTP requests (remote storage configuration, webhook notifications, Discord
  embeds, and self-update downloads), replacing Go's default client signature and
  `bqckup/remote-config`.

## v1.0.3

- Add optional `backup_prefix` namespace support so backup keys can use
  `bqckup/<backup_prefix>/<server_id>/<site>/...` while preserving the legacy
  layout when the field is empty.
- Emit application logs as JSON Lines and expand the default `info` events with
  backup plans, stage durations, stored object details, and final run statistics
  while keeping secrets and absolute source paths out of log output.
- Run enabled full and incremental sites in bounded concurrent lanes so a
  long-running incremental backup does not block independent full backups,
  while preserving per-site locks and deterministic result ordering.

## v1.0.2

- Retry volatile child archive entries briefly and save a usable `partial`
  full backup when a source entry remains unavailable, while keeping other
  archive errors fatal.

## v1.0.1

- Keep successfully stored backups as `success` when post-backup retention
  cleanup fails; expose the deferred cleanup as a warning in CLI, JSON, and
  history output while continuing retention attempts for other destinations.

## v1.0.0

- Show an elapsed-time spinner while incremental backups prepare the
  repository, back up each destination, and apply retention.
- Save a usable `partial` incremental snapshot when individual source entries
  disappear or cannot be read, while keeping root, repository, and storage
  errors fatal and cancellation non-partial.
- Remove automatic ephemeral detection based on directory names such as
  `tmp`, `cache`, and `sessions`; configured excludes remain the explicit
  definition of data outside the backup scope.
- Show partial status and skipped-entry counts in CLI and JSON results,
  history, notifications, and scheduled reports, with a dedicated
  `backup_partial` notification event.

## v0.0.9

- Provide the S3 transfer manager with the package size so large multipart
  uploads automatically stay within the 10,000-part limit.

## v0.0.8

- Retry transient S3 upload failures up to ten times with the AWS SDK's
  standard exponential backoff, including incremental repository uploads.
- Show byte-level progress during backup and update operations, while retaining
  a heartbeat for redirected output.
- Add read-only incremental repository integrity checks, with optional
  full blob authentication and machine-readable findings.
- Add a locked `backup repair-index` operation that rebuilds indexes from pack
  headers before removing the old index files.
- Place batch backup spacing between site result blocks instead of between a
  site's start and result lines.
- Show immediate update progress, an interactive spinner, and a redirected
  heartbeat while `bqckup update` downloads, verifies, and installs a release.
- Simplify the operator documentation and list supported configuration values
  beside examples, including notification route events and channel types.
- Align command references with the delivered snapshot listing, restore,
  summary, and notification features.

## v0.0.7

- Reuse unchanged files and directory trees from the previous matching
  incremental snapshot, reducing repeated chunk reads while preserving parent
  snapshot metadata and Restic-compatible output.
- Calculate SHA-256 and compressed package size while writing full file archives
  and database exports, avoiding a second read of the completed package.

## v0.0.6

- Add `bqckup update` to download and SHA-256 verify the selected Linux
  release before atomically replacing the installed binary.
- Support multiple full-backup source paths with descriptive archive roots,
  including paths such as `etc/crowdsec`, `var/lib/crowdsec`, and
  `usr/lib/crowdsec`.
- Store full backup packages in sortable date folders using
  `<HH-mm-ss>-<run_id>-<package>.gz` names, with multiple database dumps in
  the same run grouped by their shared time and run ID.
- Update S3/local listing and retention to discover and remove flat package
  runs as one unit.

## v0.0.5

- Show immediate per-site start/completion progress, an interactive loading
  spinner, and a redirected-output heartbeat for `backup run` while keeping
  JSON output clean for automation.
- Simplify text summary headings to the site name without repeating the
  `Backup Summary for` command context.
- Use ASCII-only status markers (`[OK]`, `[FAIL]`, `[WARN]`) across text CLI
  output for reliable display in minimal terminals.
- Add configurable application logging with `app.log_file` and level filtering
  for `debug`, `info`, `warn`, and `error`.
- Treat `no_change` backup results as successful informational outcomes with
  exit code 0 instead of exit status 5.
- Add usage and example hints to invalid command input errors.
- Format CLI input errors as readable blocks with `[FAIL]`, `Usage`, and
  `Example` sections.
- Derive command usage and examples from Cobra command metadata to keep CLI
  help and validation guidance synchronized.
- Show incremental database exports separately from file snapshots in storage
  listings, including structured JSON when both kinds are present.
- Resolve `storage link` site names from the current
  `bqckup/<server_id>/<site>/...` object-key layout and clarify that package
  keys must be supplied with `--key`.
- Format text download-link metadata with a clear heading and aligned labels.
- Use one compact UTC format (`02 Jan 2006 15:04 UTC`) for human-readable CLI
  timestamps; structured JSON retains machine-readable RFC3339 timestamps.
- Add an enabled `failure-test` site example with a missing source path for
  testing backup failure notifications and history.
- Add a Python converter for legacy `storages.yml`, site files, and
  `bqckup.cnf` configuration trees.
- Configure the converter and installer to use `/var/log/bqckup/bqckup.log`.
- Let the converter auto-detect `/etc/bqckup_old` as input and `/etc/bqckup`
  as output when no paths are supplied.
- Detect legacy files still located in `/etc/bqckup` and use
  `/etc/bqckup_old` as the preserved source before writing the converted
  config back to `/etc/bqckup`.
- Report malformed legacy site files with their path instead of a Python
  traceback.
- Skip existing schema-v2 site templates found alongside legacy site files.
- Normalize legacy database type `postgresql` to the v2 `postgres` engine.
- Accept uppercase letters in site, storage, database, and notification names
  for compatibility with legacy configurations.
- Make MySQL exports ignore conflicting client credentials in system option
  files and use the password supplied by Bqckup configuration.
- Allow `--force` to regenerate an existing `/etc/bqckup` output from the
  preserved `/etc/bqckup_old` source.
- Remove duplicate output-path validation so `--force` is handled consistently.
- Document the migration layout using `/etc/bqckup_old` as the preserved
  legacy tree and `/etc/bqckup` as the generated active tree.
- Show each batch failure beside its site and replace the duplicated trailing
  error detail with one concise batch-failure message.
- Shorten run IDs in text output and wrap long failure reasons for narrow
  terminals; JSON keeps the complete run IDs.
- Added global `server_id` namespacing under `bqckup/<server_id>/<site>/`.
- Renamed internal incremental packages from `restic` to `incremental` while
  preserving official Restic repository compatibility.
- Rebuild releases on every push to `main` by recreating the `v0.0.5` tag.
- Accept notification credentials and webhook URLs directly in the protected
  root config, with strict URL checks and mandatory `0600` permissions.
- Read incremental repository passwords and remote storage provider URLs
  directly from protected YAML instead of resolving environment variables.
- Make YAML values authoritative by removing environment overrides for root
  application paths and log level.

## v0.0.4

- Added global completion notifications through SMTP email, generic webhooks,
  and Discord webhooks, configured from the root `bqckup.yaml`.
- Improved run summaries and history details with notification delivery status
  and richer per-destination results.
- Hardened storage handling for local and S3-compatible destinations, including
  clearer backup artifact paths and safer destination result tracking.
- Updated configuration, architecture, and README documentation for notification
  settings and environment-backed secrets.

## v0.0.3

- Incremental backups, improved repository handling and history, plus releases
  created automatically from `main`.

## v0.0.2

- File and database backups through the command line with local, S3, and R2
  storage.

## v0.0.1

- First Linux release with a command-line installer.
