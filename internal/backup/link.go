package backup

import (
	"context"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/bqckup/bqckup-go/internal/apperror"
	"github.com/bqckup/bqckup-go/internal/config"
	"github.com/bqckup/bqckup-go/internal/storage"
)

// linkGenerator is the narrow interface remote stores satisfy for download
// links. Only s3compat.Store implements it; a failed assertion on a local
// store is exactly the "local destinations have no download link" error.
type linkGenerator interface {
	PresignLink(ctx context.Context, key, filename string, expires time.Duration) (storage.DownloadLink, error)
}

// localPathProvider resolves an object key to a local filesystem path, used
// only for the local-destination error message.
type localPathProvider interface {
	LocalPath(key string) (string, error)
}

// Linker creates download links for stored packages.
type Linker struct{}

func (l *Linker) Link(ctx context.Context, destination string, site config.Site, store storage.Store, key string, expires time.Duration) (storage.DownloadLink, error) {
	if err := ctx.Err(); err != nil {
		return storage.DownloadLink{}, err
	}
	generator, ok := store.(linkGenerator)
	if !ok {
		if provider, ok := store.(localPathProvider); ok {
			if localPath, err := provider.LocalPath(key); err == nil {
				return storage.DownloadLink{}, apperror.Wrap(apperror.CategoryConfig, fmt.Sprintf(
					"destination %q is local; the file is at %s and has no download link",
					destination, localPath), nil)
			}
		}
		return storage.DownloadLink{}, apperror.Wrap(apperror.CategoryConfig, fmt.Sprintf(
			"destination %q is local; local files have no download link", destination), nil)
	}
	if site.BackupMode != "full" && !isDatabasePackageForSite(key, site) {
		return storage.DownloadLink{}, apperror.Wrap(apperror.CategoryConfig, fmt.Sprintf(
			"site %q uses incremental backups; download links are available for its database packages, while file snapshots must be downloaded with restore",
			site.Name), nil)
	}
	link, err := generator.PresignLink(ctx, key, downloadName(site, key), expires)
	if err != nil {
		return storage.DownloadLink{}, apperror.Wrap(apperror.CategoryStorage, "could not create the download link", err)
	}
	return link, nil
}

// downloadName is the file name a browser saves for a package:
// <site>_<YYYY-MM-DD>_<HHMM>_files.tar.gz or _database.sql.gz, using the run
// time written in the key. A site with several databases gets
// _database-<name>.sql.gz. Keys in other layouts keep their object name.
func downloadName(site config.Site, key string) string {
	base := path.Base(key)
	_, createdAt, err := storage.BackupSetForPackage(path.Base(path.Dir(key)), base)
	if err != nil {
		return base
	}
	part := ""
	switch {
	case strings.HasSuffix(base, "-files.tar.gz"):
		part = "files.tar.gz"
	case strings.HasSuffix(base, ".sql.gz"):
		part = "database.sql.gz"
		if len(site.Sources.Databases) > 1 {
			for _, source := range site.Sources.Databases {
				if strings.HasSuffix(base, "-"+source.Name+".sql.gz") {
					part = "database-" + safeFileName(source.Name) + ".sql.gz"
				}
			}
		}
	default:
		return base
	}
	return safeFileName(site.Name) + "_" + createdAt.Format("2006-01-02_1504") + "_" + part
}

// safeFileName keeps letters, digits, dots, underscores and hyphens so the
// name is safe inside a quoted Content-Disposition header.
func safeFileName(value string) string {
	return strings.Map(func(r rune) rune {
		if r < 128 && (r == '.' || r == '_' || r == '-' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return r
		}
		return '-'
	}, value)
}

func isDatabasePackageForSite(key string, site config.Site) bool {
	if _, _, err := storage.BackupSetForPackage(path.Base(path.Dir(key)), path.Base(key)); err != nil {
		return false
	}
	for _, source := range site.Sources.Databases {
		if source.Enabled && strings.HasSuffix(key, "-"+source.Name+".sql.gz") {
			return true
		}
	}
	return false
}
