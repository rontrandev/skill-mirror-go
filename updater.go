package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const maxUpdateSize = 512 << 20

type updateAsset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}
type updateRelease struct {
	Tag        string        `json:"tag_name"`
	Draft      bool          `json:"draft"`
	Prerelease bool          `json:"prerelease"`
	Assets     []updateAsset `json:"assets"`
}

func platformAsset() (string, error) {
	var osName string
	switch runtime.GOOS {
	case "darwin":
		osName = "macos"
	case "linux":
		osName = "linux"
	case "windows":
		osName = "windows"
	default:
		return "", fmt.Errorf("automatic updates are not supported on %s", runtime.GOOS)
	}
	if runtime.GOARCH != "amd64" && !(runtime.GOOS == "darwin" && runtime.GOARCH == "arm64") {
		return "", fmt.Errorf("automatic updates are not supported on %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	ext := ".zip"
	if runtime.GOOS == "linux" {
		ext = ".tar.gz"
	} else if runtime.GOOS == "darwin" {
		ext = ".dmg"
	}
	return "skill-mirror-" + osName + "-" + runtime.GOARCH + ext, nil
}

// InstallUpdate downloads and verifies the release, then exits so a helper can replace the app.
func (a *App) InstallUpdate(expectedVersion string) error {
	info, err := a.CheckForUpdates()
	if err != nil {
		return err
	}
	if !info.Available || info.Latest != expectedVersion {
		return fmt.Errorf("the selected update is no longer the latest release; check again")
	}
	assetName, err := platformAsset()
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/"+releaseRepository+"/releases/latest", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "skill-mirror/"+appVersion)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("fetch release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch release: %s", resp.Status)
	}
	var release updateRelease
	if err = json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&release); err != nil {
		return err
	}
	if release.Tag != expectedVersion || release.Draft || release.Prerelease {
		return fmt.Errorf("release changed; check again")
	}
	var asset *updateAsset
	for i := range release.Assets {
		if release.Assets[i].Name == assetName {
			if asset != nil {
				return fmt.Errorf("duplicate release asset")
			}
			asset = &release.Assets[i]
		}
	}
	if asset == nil {
		return fmt.Errorf("no update package is available for this platform")
	}
	expectedURL := "https://github.com/" + releaseRepository + "/releases/download/" + release.Tag + "/" + assetName
	if asset.URL != expectedURL || asset.Size <= 0 || asset.Size > maxUpdateSize || !strings.HasPrefix(asset.Digest, "sha256:") {
		return fmt.Errorf("release asset is missing a valid URL, size or SHA-256 digest")
	}
	digest, err := hex.DecodeString(strings.TrimPrefix(asset.Digest, "sha256:"))
	if err != nil || len(digest) != sha256.Size {
		return fmt.Errorf("invalid release checksum")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	target, relativeExe, err := installationTarget(exe)
	if err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(target), ".skill-mirror-update-")
	if err != nil {
		return fmt.Errorf("cannot write beside the installed app: %w", err)
	}
	success := false
	defer func() {
		if !success {
			os.RemoveAll(stage)
		}
	}()
	archive, err := os.CreateTemp("", "skill-mirror-download-*")
	if err != nil {
		return err
	}
	defer os.Remove(archive.Name())
	request, err := http.NewRequest(http.MethodGet, asset.URL, nil)
	if err != nil {
		archive.Close()
		return err
	}
	download, err := client.Do(request)
	if err != nil {
		archive.Close()
		return fmt.Errorf("download update: %w", err)
	}
	if download.StatusCode != http.StatusOK {
		download.Body.Close()
		archive.Close()
		return fmt.Errorf("download update: %s", download.Status)
	}
	hash := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(archive, hash), io.LimitReader(download.Body, maxUpdateSize+1))
	download.Body.Close()
	closeErr := archive.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if written != asset.Size || written > maxUpdateSize || !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), hex.EncodeToString(digest)) {
		return fmt.Errorf("download size or checksum does not match the release")
	}
	staged := filepath.Join(stage, "new")
	if runtime.GOOS == "linux" {
		err = extractLinux(archive.Name(), staged)
	} else if runtime.GOOS == "darwin" {
		err = extractDMG(archive.Name(), stage)
	} else {
		err = extractZip(archive.Name(), stage, false)
	}
	if err != nil {
		return fmt.Errorf("unpack update: %w", err)
	}
	if runtime.GOOS == "darwin" {
		staged = filepath.Join(stage, "Skill Mirror.app")
	} else if runtime.GOOS == "windows" {
		staged = filepath.Join(stage, "skill-mirror.exe")
	}
	stat, err := os.Stat(filepath.Join(staged, relativeExe))
	if relativeExe == "" {
		stat, err = os.Stat(staged)
	}
	if err != nil || stat.IsDir() {
		return fmt.Errorf("update package does not contain the expected executable")
	}
	helperDir, err := os.MkdirTemp("", "skill-mirror-helper-")
	if err != nil {
		return err
	}
	helper := filepath.Join(helperDir, "updater")
	if runtime.GOOS == "windows" {
		helper += ".exe"
	}
	if err = copyFile(exe, helper, 0700); err != nil {
		os.RemoveAll(helperDir)
		return err
	}
	cmd := exec.Command(helper, "--apply-update", strconv.Itoa(os.Getpid()), target, staged, relativeExe, stage, helperDir)
	if err = cmd.Start(); err != nil {
		os.RemoveAll(helperDir)
		return fmt.Errorf("start update helper: %w", err)
	}
	_ = cmd.Process.Release()
	success = true
	go func() { time.Sleep(500 * time.Millisecond); wruntime.Quit(a.ctx) }()
	return nil
}
func installationTarget(exe string) (string, string, error) {
	if runtime.GOOS != "darwin" {
		return exe, "", nil
	}
	macos := filepath.Dir(exe)
	contents := filepath.Dir(macos)
	bundle := filepath.Dir(contents)
	if filepath.Base(macos) != "MacOS" || filepath.Base(contents) != "Contents" || !strings.HasSuffix(strings.ToLower(bundle), ".app") {
		return "", "", fmt.Errorf("install updates from an app bundle, not a development build")
	}
	return bundle, filepath.Join("Contents", "MacOS", "skill-mirror"), nil
}

// extractDMG mounts the verified release image read-only and copies its app bundle.
func extractDMG(image, stage string) error {
	mount, err := os.MkdirTemp("", "skill-mirror-mount-*")
	if err != nil {
		return err
	}
	defer os.Remove(mount)
	if output, err := exec.Command("hdiutil", "attach", "-readonly", "-nobrowse", "-mountpoint", mount, image).CombinedOutput(); err != nil {
		return fmt.Errorf("mount disk image: %w: %s", err, output)
	}
	defer exec.Command("hdiutil", "detach", mount).Run()
	bundle := filepath.Join(mount, "Skill Mirror.app")
	if info, err := os.Lstat(bundle); err != nil || !info.IsDir() {
		return fmt.Errorf("disk image does not contain the expected app bundle")
	}
	if output, err := exec.Command("ditto", bundle, filepath.Join(stage, "Skill Mirror.app")).CombinedOutput(); err != nil {
		return fmt.Errorf("copy app bundle: %w: %s", err, output)
	}
	return nil
}
func extractLinux(archive, target string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	h, err := tr.Next()
	if err != nil {
		return err
	}
	if h.Name != "skill-mirror" || h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > maxUpdateSize {
		return fmt.Errorf("unexpected Linux package")
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, tr)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if _, err = tr.Next(); err != io.EOF {
		return fmt.Errorf("unexpected extra archive entries")
	}
	return nil
}
func extractZip(archive, stage string, mac bool) error {
	z, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer z.Close()
	var total uint64
	for _, f := range z.File {
		name := strings.ReplaceAll(f.Name, "\\", "/")
		if strings.HasPrefix(name, "__MACOSX/") {
			continue
		}
		if mac {
			if name != "skill-mirror.app/" && !strings.HasPrefix(name, "skill-mirror.app/") {
				return fmt.Errorf("unexpected archive entry: %s", name)
			}
		} else if name != "skill-mirror.exe" {
			return fmt.Errorf("unexpected archive entry: %s", name)
		}
		clean := filepath.Clean(filepath.FromSlash(name))
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || (mac && clean != "skill-mirror.app" && !strings.HasPrefix(clean, "skill-mirror.app"+string(filepath.Separator))) {
			return fmt.Errorf("unsafe archive entry")
		}
		if f.Mode()&os.ModeSymlink != 0 || (!f.FileInfo().IsDir() && !f.Mode().IsRegular()) {
			return fmt.Errorf("unsupported archive entry: %s", name)
		}
		total += f.UncompressedSize64
		if total > maxUpdateSize {
			return fmt.Errorf("update expands beyond size limit")
		}
		target := filepath.Join(stage, clean)
		if f.FileInfo().IsDir() {
			if err = os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if err = os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		mode := f.Mode().Perm()
		if mode == 0 {
			mode = 0644
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			in.Close()
			return err
		}
		_, copyErr := io.Copy(out, io.LimitReader(in, maxUpdateSize+1))
		in.Close()
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
