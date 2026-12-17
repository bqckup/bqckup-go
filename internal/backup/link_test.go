package backup

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bqckup/bqckup-go/internal/apperror"
	"github.com/bqckup/bqckup-go/internal/config"
	"github.com/bqckup/bqckup-go/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeLinkGenerator struct {
	link    storage.DownloadLink
	err     error
	gotKey  string
	gotName string
	gotExp  time.Duration
}

func (f *fakeLinkGenerator) PresignLink(_ context.Context, key, filename string, expires time.Duration) (storage.DownloadLink, error) {
	f.gotKey = key
	f.gotName = filename
	f.gotExp = expires
	return f.link, f.err
}

func (f *fakeLinkGenerator) Put(context.Context, storage.Package, string) (storage.StoredPackage, error) {
	return storage.StoredPackage{}, errors.New("unused")
}
func (f *fakeLinkGenerator) Delete(context.Context, string) error { return errors.New("unused") }
func (f *fakeLinkGenerator) ListBackupSets(context.Context, string) ([]storage.BackupSet, error) {
	return nil, errors.New("unused")
}
func (f *fakeLinkGenerator) Probe(context.Context) error { return nil }

func TestLinkFullModeReturnsTheLink(t *testing.T) {
	generator := &fakeLinkGenerator{link: storage.DownloadLink{URL: "https://example.test/signed", Key: "k", ExpiresAt: time.Now()}}
	linker := &Linker{}

	link, err := linker.Link(context.Background(), "s3-primary", fullSite(), generator, "bqckup/site-a/2026-08-05T00-00-00Z/files.tar.gz", time.Hour)
	require.NoError(t, err)
	assert.Equal(t, "https://example.test/signed", link.URL)
	assert.Equal(t, "bqckup/site-a/2026-08-05T00-00-00Z/files.tar.gz", generator.gotKey)
	assert.Equal(t, time.Hour, generator.gotExp)
}

func TestLinkNamesDownloadsAfterSiteDateAndPart(t *testing.T) {
	const prefix = "bqckup/hosting_client/1.2.3.4/site-a/16-December-2026/08.21.15-01540a48-"
	oneDatabase := fullSite()
	oneDatabase.Sources.Databases = []config.DatabaseSource{{Name: "site_db", Enabled: true}}
	twoDatabases := fullSite()
	twoDatabases.Sources.Databases = []config.DatabaseSource{{Name: "site_db", Enabled: true}, {Name: "stats", Enabled: true}}

	tests := []struct {
		name, key, want string
		site            config.Site
	}{
		{name: "files", site: oneDatabase, key: prefix + "files.tar.gz", want: "site-a_2026-12-16_0821_files.tar.gz"},
		{name: "only database", site: oneDatabase, key: prefix + "site_db.sql.gz", want: "site-a_2026-12-16_0821_database.sql.gz"},
		{name: "one of several databases", site: twoDatabases, key: prefix + "stats.sql.gz", want: "site-a_2026-12-16_0821_database-stats.sql.gz"},
		{name: "legacy utc package", site: oneDatabase, key: "bqckup/site-a/30-August-2026/04-42-59-files.tar.gz", want: "site-a_2026-08-30_0442_files.tar.gz"},
		{name: "unparsed layout keeps object name", site: oneDatabase, key: "bqckup/site-a/2026-08-05T00-00-00Z/files.tar.gz", want: "files.tar.gz"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			generator := &fakeLinkGenerator{link: storage.DownloadLink{URL: "https://example.test/signed"}}
			_, err := (&Linker{}).Link(context.Background(), "s3-primary", test.site, generator, test.key, time.Hour)
			require.NoError(t, err)
			assert.Equal(t, test.key, generator.gotKey)
			assert.Equal(t, test.want, generator.gotName)
		})
	}
}

func TestLinkDownloadNameReplacesUnsafeSiteCharacters(t *testing.T) {
	site := fullSite()
	site.Name = `my site;"x"`
	generator := &fakeLinkGenerator{link: storage.DownloadLink{URL: "https://example.test/signed"}}

	_, err := (&Linker{}).Link(context.Background(), "s3-primary", site, generator, "bqckup/s/16-December-2026/08.21.15-01540a48-files.tar.gz", time.Hour)
	require.NoError(t, err)
	assert.Equal(t, "my-site--x-_2026-12-16_0821_files.tar.gz", generator.gotName)
}

func TestLinkIncrementalModeAllowsConfiguredDatabasePackage(t *testing.T) {
	generator := &fakeLinkGenerator{link: storage.DownloadLink{URL: "https://example.test/signed"}}
	site := fullSite()
	site.BackupMode = "incremental"
	site.Sources.Databases = []config.DatabaseSource{{Name: "eprintspare345_new", Enabled: true}}

	link, err := (&Linker{}).Link(context.Background(), "s3-primary", site, generator, "bqckup/site-a/01-October-2026/18-00-08-47ab3720-eprintspare345_new.sql.gz", time.Hour)
	require.NoError(t, err)
	assert.Equal(t, "https://example.test/signed", link.URL)
}

func TestLinkIncrementalModeRejectsSnapshotsAndUnconfiguredDatabasePackages(t *testing.T) {
	generator := &fakeLinkGenerator{link: storage.DownloadLink{URL: "https://example.test/signed"}}
	site := fullSite()
	site.BackupMode = "incremental"
	site.Sources.Databases = []config.DatabaseSource{{Name: "configured-db", Enabled: true}}
	linker := &Linker{}

	for _, key := range []string{
		"bqckup/site-a/incremental-backup/snapshot/files.tar.gz",
		"bqckup/site-a/01-October-2026/18-00-08-unconfigured-db.sql.gz",
	} {
		_, err := linker.Link(context.Background(), "s3-primary", site, generator, key, time.Hour)
		require.Error(t, err)
		assert.Equal(t, apperror.CategoryConfig, apperror.CategoryOf(err))
		assert.Contains(t, err.Error(), "restore")
	}
}

func TestLinkLocalDestinationShowsLocalPath(t *testing.T) {
	_, err := (&Linker{}).Link(context.Background(), "local-disk", fullSite(), fakeLocalStore{}, "bqckup/site-a/2026-08-05T00-00-00Z/files.tar.gz", time.Hour)
	require.Error(t, err)
	assert.Equal(t, apperror.CategoryConfig, apperror.CategoryOf(err))
	assert.Contains(t, err.Error(), "/srv/backups/bqckup/site-a/2026-08-05T00-00-00Z/files.tar.gz")
}

func TestLinkGeneratorFailureKeepsStorageCategory(t *testing.T) {
	generator := &fakeLinkGenerator{err: errors.New("provider secret response")}

	_, err := (&Linker{}).Link(context.Background(), "s3-primary", fullSite(), generator, "bqckup/site-a/2026-08-05T00-00-00Z/files.tar.gz", time.Hour)
	require.Error(t, err)
	assert.Equal(t, apperror.CategoryStorage, apperror.CategoryOf(err))
}

func TestLinkPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := (&Linker{}).Link(ctx, "s3-primary", fullSite(), &fakeLinkGenerator{}, "bqckup/site-a/2026-08-05T00-00-00Z/files.tar.gz", time.Hour)
	require.ErrorIs(t, err, context.Canceled)
}
