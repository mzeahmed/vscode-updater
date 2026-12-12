// vscode-updater installs or updates Visual Studio Code on Linux from the official Microsoft packages.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const api = "https://update.code.visualstudio.com/api"

var version = "dev" // overridden with -ldflags "-X main.version=..."

const (
	red    = "\033[0;31m"
	green  = "\033[0;32m"
	yellow = "\033[1;33m"
	cyan   = "\033[0;36m"
	reset  = "\033[0m"
)

var versionPattern = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func info(format string, a ...any) { fmt.Printf(cyan+format+reset+"\n", a...) }
func ok(format string, a ...any)   { fmt.Printf(green+format+reset+"\n", a...) }
func warn(format string, a ...any) { fmt.Printf(yellow+format+reset+"\n", a...) }

// release is the subset of the update API response that the tool needs.
type release struct {
	URL     string `json:"url"`
	Version string `json:"productVersion"`
	SHA256  string `json:"sha256hash"`
}

func main() {
	var (
		showVersion = flag.Bool("version", false, "print vscode-updater version")
		check       = flag.Bool("check", false, "only check whether a newer version is available")
		force       = flag.Bool("force", false, "reinstall even if the version is already installed")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: vscode-updater [flags] [version]\n\n")
		fmt.Fprintf(os.Stderr, "Installs or updates Visual Studio Code (latest stable if no version is given).\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("vscode-updater", version)

		return
	}

	if err := run(strings.TrimPrefix(flag.Arg(0), "v"), *check, *force); err != nil {
		fmt.Fprintf(os.Stderr, red+"Error: %v"+reset+"\n", err)
		os.Exit(1)
	}
}

func run(target string, check, force bool) error {
	if runtime.GOOS != "linux" {
		return errors.New("only Linux is supported")
	}

	if target != "" && !versionPattern.MatchString(target) {
		return fmt.Errorf("invalid version %q (expected e.g. 1.100.0)", target)
	}

	format, err := packageFormat()

	if err != nil {
		return err
	}

	platform, err := releasePlatform(format, runtime.GOARCH)

	if err != nil {
		return err
	}

	info("Looking up the VS Code release...")
	rel, err := fetchRelease(target, platform)

	if err != nil {
		return err
	}

	current := installedVersion(format)

	if current == "" {
		warn("VS Code is not installed.")
	} else {
		info("Installed: %s — Target: %s", current, rel.Version)
	}

	if check {
		if current == rel.Version {
			ok("Up to date.")
		} else {
			warn("Update available: %s", rel.Version)
		}

		return nil
	}

	if current == rel.Version && !force {
		ok("VS Code %s is already installed (use --force to reinstall).", rel.Version)

		return nil
	}

	if os.Geteuid() != 0 {
		return reexecWithSudo()
	}

	return install(rel, format, current)
}

// packageFormat returns "deb" or "rpm" depending on the system's package manager.
func packageFormat() (string, error) {
	// apt-get is tested first: rpm is sometimes installed on Debian systems.
	if _, err := exec.LookPath("apt-get"); err == nil {
		return "deb", nil
	}

	if _, err := exec.LookPath("rpm"); err == nil {
		return "rpm", nil
	}

	return "", errors.New("unsupported distribution: neither apt-get nor rpm found")
}

// releasePlatform builds the platform identifier used by the update API.
func releasePlatform(format, goarch string) (string, error) {
	archs := map[string]string{"amd64": "x64", "arm64": "arm64", "arm": "armhf"}
	arch, found := archs[goarch]

	if !found {
		return "", fmt.Errorf("unsupported architecture: %s", goarch)
	}

	return "linux-" + format + "-" + arch, nil
}

// fetchRelease returns the given stable version, or the latest one if target is empty.
func fetchRelease(target, platform string) (release, error) {
	url := api + "/update/" + platform + "/stable/latest"

	if target != "" {
		url = api + "/versions/" + target + "/" + platform + "/stable"
	}

	var rel release

	resp, err := (&http.Client{Timeout: 30 * time.Second}).Get(url)

	if err != nil {
		return rel, err
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound && target != "" {
		return rel, fmt.Errorf("version %s not found", target)
	}

	if resp.StatusCode != http.StatusOK {
		return rel, fmt.Errorf("update API: %s", resp.Status)
	}

	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return rel, err
	}

	if rel.URL == "" || rel.Version == "" || rel.SHA256 == "" {
		return rel, errors.New("update API: incomplete response")
	}

	return rel, nil
}

// installedVersion returns the version of the installed `code` package, or "" if unavailable.
// The package database is queried because `code --version` refuses to run as root.
func installedVersion(format string) string {
	cmd := exec.Command("dpkg-query", "-W", "-f=${db:Status-Status} ${Version}", "code")

	if format == "rpm" {
		cmd = exec.Command("rpm", "-q", "--qf", "installed %{VERSION}", "code")
	}

	out, err := cmd.Output()

	if err != nil {
		return ""
	}

	return parseVersion(string(out))
}

// parseVersion extracts "1.2.3" from a "installed 1.2.3-1700000000" query result.
func parseVersion(out string) string {
	fields := strings.Fields(out)

	if len(fields) != 2 || fields[0] != "installed" {
		return ""
	}

	v, _, _ := strings.Cut(fields[1], "-")

	return v
}

func reexecWithSudo() error {
	self, err := os.Executable()

	if err != nil {
		return err
	}

	warn("Root privileges required, re-running with sudo...")
	cmd := exec.Command("sudo", append([]string{self}, os.Args[1:]...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	return cmd.Run()
}

func install(rel release, format, current string) error {
	tmp, err := os.MkdirTemp("", "vscode-updater-")

	if err != nil {
		return err
	}

	defer os.RemoveAll(tmp)

	// Readable by apt's unprivileged "_apt" user.
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}

	info("Downloading VS Code %s...", rel.Version)
	pkg := filepath.Join(tmp, "code."+format)
	sum, err := download(rel.URL, pkg)

	if err != nil {
		return err
	}

	if !strings.EqualFold(sum, rel.SHA256) {
		return errors.New("checksum mismatch, aborting")
	}

	ok("Checksum verified.")

	info("Installing the %s package...", format)
	name, args := installCommand(format, pkg, current, rel.Version)
	cmd := exec.Command(name, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	ok("VS Code %s has been successfully installed.", rel.Version)
	warn("Restart any running VS Code window to use the new version.")

	return nil
}

// installCommand returns the package manager command that installs pkg.
// Flags allow an explicit downgrade or a reinstall of the current version.
func installCommand(format, pkg, current, target string) (string, []string) {
	if format == "deb" {
		args := []string{"install", "-y", "--allow-downgrades"}

		if current == target {
			args = append(args, "--reinstall")
		}

		return "apt-get", append(args, pkg)
	}

	// rpm handles local files, downgrades and reinstalls the same way on every distribution.
	return "rpm", []string{"-Uvh", "--oldpackage", "--replacepkgs", pkg}
}

// download saves url to dest and returns the SHA-256 of the content.
func download(url, dest string) (string, error) {
	resp, err := http.Get(url)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: %s", url, resp.Status)
	}

	f, err := os.Create(dest)

	if err != nil {
		return "", err
	}

	h := sha256.New()

	if _, err := io.Copy(io.MultiWriter(f, h), resp.Body); err != nil {
		f.Close()

		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), f.Close()
}
