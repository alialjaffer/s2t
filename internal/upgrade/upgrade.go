package upgrade

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	repo = "alialjaffer/s2t"

	// BrewFormula is the tap formula s2t upgrades through when the running
	// binary sits in a Homebrew Cellar.
	BrewFormula = "alialjaffer/tap/s2t"
)

var (
	releasesAPI = "https://api.github.com/repos/" + repo + "/releases/latest"
	downloadURL = "https://github.com/" + repo + "/releases/download"
	httpClient  = &http.Client{Timeout: 2 * time.Minute}
)

// LatestTag returns the tag name of the latest GitHub release.
func LatestTag() (string, error) {
	resp, err := httpClient.Get(releasesAPI)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s", releasesAPI, resp.Status)
	}
	var r struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil || r.TagName == "" {
		return "", fmt.Errorf("unexpected response from %s", releasesAPI)
	}
	return r.TagName, nil
}

// IsNewer reports whether version a is greater than b, comparing the numeric
// dot-separated parts, ignoring a "-dev" style suffix. Anything unparseable
// counts as not newer.
func IsNewer(a, b string) bool {
	pa, pb := versionParts(a), versionParts(b)
	if pa == nil || pb == nil {
		return false
	}
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func versionParts(v string) []int {
	core, _, _ := strings.Cut(strings.TrimPrefix(v, "v"), "-")
	var parts []int
	for _, s := range strings.Split(core, ".") {
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil
		}
		parts = append(parts, n)
	}
	return parts
}

// AssetName is the release asset file name for a GOOS/GOARCH pair.
func AssetName(goos, goarch string) string {
	name := "s2t-" + goos + "-" + goarch
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

// IsHomebrewPath reports whether p looks like a Homebrew-managed binary.
func IsHomebrewPath(p string) bool {
	return strings.Contains(filepath.ToSlash(p), "/Cellar/")
}

// DownloadAndReplace downloads the release binary for this platform, verifies
// its checksum, and swaps it in for exe.
func DownloadAndReplace(tag, exe string) error {
	asset := AssetName(runtime.GOOS, runtime.GOARCH)
	body, err := httpGet(downloadURL + "/" + tag + "/" + asset)
	if err != nil {
		return fmt.Errorf("no release binary for %s/%s: %w", runtime.GOOS, runtime.GOARCH, err)
	}
	sums, err := httpGet(downloadURL + "/" + tag + "/checksums.txt")
	if err != nil {
		return err
	}
	want := ""
	for _, line := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[1] == asset {
			want = f[0]
		}
	}
	got := sha256.Sum256(body)
	if want == "" || hex.EncodeToString(got[:]) != want {
		return fmt.Errorf("checksum mismatch for %s; refusing to install", asset)
	}

	tmp, err := os.CreateTemp(filepath.Dir(exe), ".s2t-upgrade-*")
	if err != nil {
		return fmt.Errorf("cannot write next to %s (try sudo): %w", exe, err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	return replaceBinary(tmp.Name(), exe, runtime.GOOS == "windows")
}

// replaceBinary swaps tmp in for exe. With moveAside set (Windows), a running
// .exe can be renamed but not overwritten, so exe is moved to exe.old first
// and must be moved back if the second rename fails.
func replaceBinary(tmp, exe string, moveAside bool) error {
	if !moveAside {
		return os.Rename(tmp, exe)
	}
	old := exe + ".old"
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return err
	}
	if err := os.Rename(tmp, exe); err != nil {
		os.Rename(old, exe)
		return err
	}
	return nil
}

func httpGet(url string) ([]byte, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}
