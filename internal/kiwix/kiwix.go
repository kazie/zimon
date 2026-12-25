// Package kiwix finds, fetches and starts kiwix-serve.
package kiwix

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// errNotInstalled means find found no kiwix-serve.
var errNotInstalled = errors.New("kiwix-serve not found")

// InstallHint says how to install kiwix-serve, for when zimon can't fetch it.
const InstallHint = "install kiwix-tools: your distro's kiwix-tools package, Kiwix's static build from " +
	DownloadURL + ", or nix shell nixpkgs#kiwix-tools"

// find returns the kiwix-serve binary: the configured path, else the one on
// PATH, else the one Fetch put in stateDir.
func find(configured, stateDir string) (string, error) {
	if configured != "" {
		if _, err := os.Stat(configured); err != nil {
			return "", fmt.Errorf("serve.kiwix_serve_path: %w", err)
		}
		return configured, nil
	}
	if p, err := exec.LookPath("kiwix-serve"); err == nil {
		return p, nil
	}
	if p, ok := own(stateDir); ok {
		return p, nil
	}
	return "", errNotInstalled
}

// Options for kiwix-serve.
type Options struct {
	Library   string // the file LibraryFor picks
	Address   string // an IP, or all/ipv4/ipv6; empty leaves it to kiwix-serve (all)
	Port      int
	AttachPID int // exit when this process does (0: never)
}

// LibraryFor picks the library file bin reads: xml for kiwix-serve 3 and
// older, opds for 4 and later, and for one that doesn't say.
func LibraryFor(ctx context.Context, bin, xml, opds string) string {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "--version")
	cmd.WaitDelay = time.Second // a wrapper script's child may keep stdout open
	out, err := cmd.Output()
	if err != nil {
		return opds
	}
	// The first line is "kiwix-tools 3.8.2".
	version, _ := strings.CutPrefix(string(out), "kiwix-tools ")
	major, _, _ := strings.Cut(version, ".")
	if n, err := strconv.Atoi(major); err == nil && n < 4 {
		return xml
	}
	return opds
}

// Args builds the kiwix-serve command line. --nodatealiases gives every book
// a URL without the date, so links keep working after zimon updates a ZIM.
func Args(o Options) []string {
	args := []string{
		"--library",
		"--monitorLibrary",
		"--nodatealiases",
		"--skipInvalid",
		"--port=" + strconv.Itoa(o.Port),
	}
	if o.Address != "" {
		args = append(args, "--address="+o.Address)
	}
	if o.AttachPID > 0 {
		args = append(args, "--attachToProcess="+strconv.Itoa(o.AttachPID))
	}
	return append(args, o.Library)
}
