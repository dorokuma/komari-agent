package update

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/blang/semver"
	"github.com/rhysd/go-github-selfupdate/selfupdate"
)

type fakeSelfUpdater struct {
	detectLatest  func(string) (*selfupdate.Release, bool, error)
	updateTo      func(*selfupdate.Release, string) error
	updateToCalls int
}

func (f *fakeSelfUpdater) DetectLatest(slug string) (*selfupdate.Release, bool, error) {
	return f.detectLatest(slug)
}

func (f *fakeSelfUpdater) UpdateTo(release *selfupdate.Release, cmdPath string) error {
	f.updateToCalls++
	if f.updateTo == nil {
		return nil
	}
	return f.updateTo(release, cmdPath)
}

// TestParseVersion 验证 parseVersion 能够解析各种版本号格式，包括带 v/V 前缀、预发布和构建元数据
func TestParseVersion(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"v1.2.3", "1.2.3"},
		{"V1.2.3", "1.2.3"},
		{"1.2.3-beta.1", "1.2.3-beta.1"},
		{"v1.2.3+meta", "1.2.3+meta"},
		{"1.2.3-pre.1+build.123", "1.2.3-pre.1+build.123"},
		{"  v2.0.0  ", "2.0.0"},
		{"invalid", ""},
	}

	for _, tt := range tests {
		got, err := parseVersion(strings.TrimSpace(tt.input))
		if tt.want == "" {
			if err == nil {
				t.Errorf("parseVersion(%q) expected error, got %v", tt.input, got)
			}
		} else {
			if err != nil {
				t.Errorf("parseVersion(%q) unexpected error: %v", tt.input, err)
				continue
			}
			if got.String() != tt.want {
				t.Errorf("parseVersion(%q) = %q, want %q", tt.input, got.String(), tt.want)
			}
		}
	}
}

// TestNeedUpdate 验证 needUpdate 在不同版本组合下的判断
func TestNeedUpdate(t *testing.T) {
	tests := []struct {
		current string
		latest  string
		want    bool
	}{
		{"1.0.0", "1.0.1", true},
		{"v1.0.0", "1.1.0", true},
		{"1.2.3", "1.2.3", false},
		{"1.2.4", "1.2.3", false},
		{"1.2.3-beta", "1.2.3", true},
		{"1.2.3", "1.2.3-beta", false},
		{"0.0.5", "0.0.6+build.1", true},
		{"0.0.6", "v0.0.6+build.1", false},
	}

	for _, tt := range tests {
		cur, err := parseVersion(strings.TrimSpace(tt.current))
		if err != nil {
			t.Fatalf("parseVersion(%q) error: %v", tt.current, err)
		}
		lat, err := parseVersion(strings.TrimSpace(tt.latest))
		if err != nil {
			t.Fatalf("parseVersion(%q) error: %v", tt.latest, err)
		}
		got := needUpdate(cur, lat)
		if got != tt.want {
			t.Errorf("needUpdate(%q, %q) = %v, want %v", tt.current, tt.latest, got, tt.want)
		}
	}
}

func TestDetectBuildTrack(t *testing.T) {
	tests := []struct {
		version string
		want    buildTrack
	}{
		{"v1.2.3", stableTrack},
		{"1.2.3", stableTrack},
		{"Snapshot-2607061200", snapshotTrack},
		{"invalid", stableTrack},
	}

	for _, tt := range tests {
		got := detectBuildTrack(tt.version)
		if got != tt.want {
			t.Errorf("detectBuildTrack(%q) = %v, want %v", tt.version, got, tt.want)
		}
	}

	if _, err := parseVersion("invalid"); err == nil {
		t.Errorf("invalid non-snapshot version should still fail semver parsing")
	}
}

func TestExpectedAssetName(t *testing.T) {
	tests := []struct {
		goos   string
		goarch string
		want   string
	}{
		{"linux", "amd64", "komari-agent-linux-amd64"},
		{"darwin", "arm64", "komari-agent-darwin-arm64"},
		{"windows", "amd64", "komari-agent-windows-amd64.exe"},
	}

	for _, tt := range tests {
		got := expectedAssetName(tt.goos, tt.goarch)
		if got != tt.want {
			t.Errorf("expectedAssetName(%q, %q) = %q, want %q", tt.goos, tt.goarch, got, tt.want)
		}
	}
}

func TestSelectLatestSnapshotRelease(t *testing.T) {
	assetName := "komari-agent-linux-amd64"
	base := time.Date(2026, 7, 6, 12, 0, 0, 0, time.UTC)

	releases := []githubRelease{
		testRelease("v9.9.9", false, false, base.Add(5*time.Hour), assetName),
		testRelease("Snapshot-2607061400", true, true, base.Add(4*time.Hour), assetName),
		testRelease("beta-2607061500", true, false, base.Add(6*time.Hour), assetName),
		testRelease("Snapshot-2607061600", true, false, base.Add(7*time.Hour), "komari-agent-linux-arm64"),
		testRelease("Snapshot-2607061200", true, false, base, assetName),
		testRelease("Snapshot-2607061300", true, false, base.Add(time.Hour), assetName),
	}

	got, ok := selectLatestSnapshotRelease(releases, assetName)
	if !ok {
		t.Fatalf("selectLatestSnapshotRelease() found no candidate")
	}
	if got.TagName != "Snapshot-2607061300" {
		t.Errorf("selectLatestSnapshotRelease() tag = %q, want %q", got.TagName, "Snapshot-2607061300")
	}
	if got.Asset.Name != assetName {
		t.Errorf("selectLatestSnapshotRelease() asset = %q, want %q", got.Asset.Name, assetName)
	}
}

func TestSelectLatestSnapshotReleaseTieBreaksByTag(t *testing.T) {
	assetName := "komari-agent-linux-amd64"
	publishedAt := time.Date(2026, 7, 6, 12, 0, 0, 0, time.UTC)

	releases := []githubRelease{
		testRelease("Snapshot-2607061200", true, false, publishedAt, assetName),
		testRelease("Snapshot-2607061201", true, false, publishedAt, assetName),
	}

	got, ok := selectLatestSnapshotRelease(releases, assetName)
	if !ok {
		t.Fatalf("selectLatestSnapshotRelease() found no candidate")
	}
	if got.TagName != "Snapshot-2607061201" {
		t.Errorf("selectLatestSnapshotRelease() tag = %q, want %q", got.TagName, "Snapshot-2607061201")
	}
}

func TestSelectLatestSnapshotReleaseNoMatch(t *testing.T) {
	releases := []githubRelease{
		testRelease("v1.2.3", false, false, time.Now(), "komari-agent-linux-amd64"),
		testRelease("Snapshot-2607061200", true, true, time.Now(), "komari-agent-linux-amd64"),
		testRelease("Snapshot-2607061300", true, false, time.Now(), "komari-agent-linux-arm64"),
	}

	if got, ok := selectLatestSnapshotRelease(releases, "komari-agent-linux-amd64"); ok {
		t.Fatalf("selectLatestSnapshotRelease() = %+v, want no candidate", got)
	}
}

func TestSnapshotNeedsUpdate(t *testing.T) {
	latest := snapshotReleaseCandidate{TagName: "Snapshot-2607061200"}

	if snapshotNeedsUpdate("Snapshot-2607061200", latest) {
		t.Errorf("snapshotNeedsUpdate() should be false for the current snapshot tag")
	}
	if !snapshotNeedsUpdate("Snapshot-2607061100", latest) {
		t.Errorf("snapshotNeedsUpdate() should be true for an older snapshot tag")
	}
}

func TestStableUpdateReturnsRestartRequired(t *testing.T) {
	current := semver.MustParse("1.2.3")
	hookCalls := 0
	RegisterPreExitHook(func() { hookCalls++ })
	t.Cleanup(func() { RegisterPreExitHook(nil) })

	latest := &selfupdate.Release{Version: semver.MustParse("1.2.4")}
	updater := &fakeSelfUpdater{
		detectLatest: func(gotRepo string) (*selfupdate.Release, bool, error) {
			if gotRepo != Repo {
				t.Fatalf("DetectLatest repo = %q, want %q", gotRepo, Repo)
			}
			return latest, true, nil
		},
		updateTo: func(gotRelease *selfupdate.Release, gotPath string) error {
			if gotRelease != latest {
				t.Fatalf("UpdateTo release = %+v, want the detected release %+v", gotRelease, latest)
			}
			if gotPath != "/tmp/fake-agent" {
				t.Fatalf("UpdateTo path = %q, want injected executable path", gotPath)
			}
			return nil
		},
	}

	err := checkAndUpdateStable(current, updater, func() (string, error) { return "/tmp/fake-agent", nil })
	if !errors.Is(err, ErrRestartRequired) {
		t.Fatalf("checkAndUpdateStable() error = %v, want ErrRestartRequired", err)
	}
	if updater.updateToCalls != 1 {
		t.Fatalf("UpdateTo calls = %d, want 1", updater.updateToCalls)
	}
	if hookCalls != 1 {
		t.Fatalf("pre-exit hook calls = %d, want 1", hookCalls)
	}
}

// TestStableNoDowngrade 验证 latest <= current（含相等、仅构建元数据不同、
// 本地 dev/高版本）时 checkAndUpdateStable 不调用 UpdateTo、不触发重启钩子。
func TestStableNoDowngrade(t *testing.T) {
	tests := []struct {
		name    string
		current string
		latest  string
	}{
		{"equal-ignores-build-meta", "1.5.11-fork.1+g0123456", "1.5.11-fork.1"},
		{"dev-build-newer-than-release", "1.5.11-fork.1.dev.g0123456", "1.5.11-fork.1"},
		{"local-newer-base-version", "1.5.12-fork.1", "1.5.11-fork.2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hookCalls := 0
			RegisterPreExitHook(func() { hookCalls++ })
			t.Cleanup(func() { RegisterPreExitHook(nil) })

			updater := &fakeSelfUpdater{
				detectLatest: func(slug string) (*selfupdate.Release, bool, error) {
					return &selfupdate.Release{Version: semver.MustParse(tt.latest)}, true, nil
				},
			}

			err := checkAndUpdateStable(semver.MustParse(tt.current), updater, func() (string, error) {
				t.Fatal("execPathFn must not be called when no update is needed")
				return "", nil
			})
			if err != nil {
				t.Fatalf("checkAndUpdateStable() error = %v, want nil", err)
			}
			if updater.updateToCalls != 0 {
				t.Fatalf("UpdateTo calls = %d, want 0 (no downgrade)", updater.updateToCalls)
			}
			if hookCalls != 0 {
				t.Fatalf("pre-exit hook calls = %d, want 0", hookCalls)
			}
		})
	}
}

func TestSnapshotUpdateReturnsRestartRequired(t *testing.T) {
	oldVersion := CurrentVersion
	CurrentVersion = "Snapshot-2607061100"
	t.Cleanup(func() { CurrentVersion = oldVersion })

	assetName := expectedAssetName(runtime.GOOS, runtime.GOARCH)
	release := testRelease("Snapshot-2607061200", true, false, time.Now(), assetName)
	updater := &fakeSelfUpdater{
		updateTo: func(gotRelease *selfupdate.Release, gotPath string) error {
			if gotRelease.AssetURL != release.Assets[0].BrowserDownloadURL {
				t.Fatalf("UpdateTo asset = %q, want %q", gotRelease.AssetURL, release.Assets[0].BrowserDownloadURL)
			}
			if gotPath == "" {
				t.Fatal("UpdateTo received an empty executable path")
			}
			return nil
		},
	}
	lister := func(owner, repo string) ([]githubRelease, error) {
		if owner != "dorokuma" || repo != "komari-agent" {
			t.Fatalf("list releases repo = %s/%s, want dorokuma/komari-agent", owner, repo)
		}
		return []githubRelease{release}, nil
	}

	if err := checkAndUpdateSnapshot(updater, lister, func() bool { return false }); !errors.Is(err, ErrRestartRequired) {
		t.Fatalf("checkAndUpdateSnapshot() error = %v, want ErrRestartRequired", err)
	}
}

func TestScheduledUpdateStopsAfterRestartRequired(t *testing.T) {
	ticks := make(chan time.Time, 3)
	ticks <- time.Now()
	ticks <- time.Now()
	ticks <- time.Now()

	checks := 0
	restarts := 0
	runScheduledUpdates(
		ticks,
		func() error {
			checks++
			if checks == 1 {
				return errors.New("transient update check failure")
			}
			return ErrRestartRequired
		},
		func() { restarts++ },
	)

	if checks != 2 {
		t.Fatalf("scheduled checks = %d, want 2", checks)
	}
	if restarts != 1 {
		t.Fatalf("restart handoffs = %d, want 1", restarts)
	}
}

// TestParseVersionForkBuilds 验证 build_all.sh 注入的我方 Fork 版本号格式
// （含纯数字前导零短 SHA 经 g 前缀合法化的用例）均可被 parseVersion 解析，
// 且 v<upstream>-fork.<N> 相对上游同版本为合法预发布低版本。
func TestParseVersionForkBuilds(t *testing.T) {
	inputs := []string{
		"1.5.11-fork.g0123456",
		"1.5.11-fork.1+g0123456",
		"1.5.11-fork.1.dev.g0123456",
	}
	for _, in := range inputs {
		if _, err := parseVersion(in); err != nil {
			t.Errorf("parseVersion(%q) unexpected error: %v", in, err)
		}
	}

	forkRel, err := parseVersion("1.5.11-fork.1")
	if err != nil {
		t.Fatalf("parseVersion fork release error: %v", err)
	}
	upstream, err := parseVersion("1.5.11")
	if err != nil {
		t.Fatalf("parseVersion upstream error: %v", err)
	}
	// 1.5.11-fork.1 为 1.5.11 的预发布版本：上游更新应被判定为需要更新
	if !needUpdate(forkRel, upstream) {
		t.Errorf("needUpdate(1.5.11-fork.1, 1.5.11) = false, want true")
	}
	if needUpdate(upstream, forkRel) {
		t.Errorf("needUpdate(1.5.11, 1.5.11-fork.1) = true, want false")
	}
}

func testRelease(tag string, prerelease, draft bool, publishedAt time.Time, assetNames ...string) githubRelease {
	assets := make([]githubReleaseAsset, 0, len(assetNames))
	for i, name := range assetNames {
		assets = append(assets, githubReleaseAsset{
			ID:                 int64(i + 1),
			Name:               name,
			Size:               1024,
			BrowserDownloadURL: "https://example.com/" + name,
		})
	}

	return githubRelease{
		TagName:     tag,
		Name:        tag,
		Body:        "test release",
		Draft:       draft,
		Prerelease:  prerelease,
		HTMLURL:     "https://example.com/" + tag,
		PublishedAt: publishedAt,
		Assets:      assets,
	}
}

func TestListGitHubReleasesUsesLocalClientWithoutMutatingDefaultClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/dorokuma/komari-agent/releases" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`[{"tag_name":"Snapshot-2607061200","prerelease":true,"draft":false,"assets":[]}]`))
	}))
	defer srv.Close()

	origDefault := http.DefaultClient
	localClient := &http.Client{Timeout: 5 * time.Second}

	// Concurrently read http.DefaultClient while calling listGitHubReleasesWithClient
	// to confirm no data race or global mutation occurs under -race.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			if http.DefaultClient != origDefault {
				t.Errorf("http.DefaultClient pointer was mutated")
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		releases, err := listGitHubReleasesWithClient(localClient, srv.URL, "dorokuma", "komari-agent")
		if err != nil {
			t.Errorf("listGitHubReleasesWithClient error: %v", err)
			return
		}
		if len(releases) != 1 || releases[0].TagName != "Snapshot-2607061200" {
			t.Errorf("unexpected releases: %+v", releases)
		}
	}()
	wg.Wait()

	if http.DefaultClient != origDefault {
		t.Fatal("http.DefaultClient was unexpectedly modified")
	}
}
