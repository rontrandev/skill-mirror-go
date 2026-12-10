package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"regexp"
	"time"
)

// Set by the release workflow with -ldflags.
var appVersion = "dev"
var releaseRepository = "rontrandev/skill-mirror-go"
var repositoryPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
var versionPattern = regexp.MustCompile(`^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

type VersionInfo struct {
	Current    string `json:"current"`
	Repository string `json:"repository"`
}
type UpdateInfo struct {
	Current    string `json:"current"`
	Latest     string `json:"latest"`
	Available  bool   `json:"available"`
	ReleaseURL string `json:"releaseURL"`
}

func (a *App) GetVersion() VersionInfo {
	return VersionInfo{Current: appVersion, Repository: releaseRepository}
}

// CheckForUpdates checks public stable GitHub releases without installing software.
func (a *App) CheckForUpdates() (*UpdateInfo, error) {
	if !repositoryPattern.MatchString(releaseRepository) {
		return nil, fmt.Errorf("this build has no GitHub release repository configured")
	}
	if !versionPattern.MatchString(appVersion) {
		return nil, fmt.Errorf("update checks require a versioned release build; this is %s", appVersion)
	}
	return checkForUpdates(&http.Client{Timeout: 12 * time.Second}, "https://api.github.com/repos/"+releaseRepository+"/releases/latest")
}

func checkForUpdates(client *http.Client, endpoint string) (*UpdateInfo, error) {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "skill-mirror/"+appVersion)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("check GitHub releases: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub release check returned %s", response.Status)
	}
	var release struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err = json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&release); err != nil {
		return nil, fmt.Errorf("read release response: %w", err)
	}
	if release.Draft || release.Prerelease || !versionPattern.MatchString(release.Tag) {
		return nil, fmt.Errorf("latest release has an unsupported version: %q", release.Tag)
	}
	return &UpdateInfo{Current: appVersion, Latest: release.Tag, Available: versionGreater(release.Tag, appVersion), ReleaseURL: "https://github.com/" + releaseRepository + "/releases/tag/" + release.Tag}, nil
}
func versionGreater(a, b string) bool {
	aa, bb := versionPattern.FindStringSubmatch(a), versionPattern.FindStringSubmatch(b)
	if aa == nil || bb == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		x, _ := new(big.Int).SetString(aa[i], 10)
		y, _ := new(big.Int).SetString(bb[i], 10)
		if cmp := x.Cmp(y); cmp != 0 {
			return cmp > 0
		}
	}
	return false
}
