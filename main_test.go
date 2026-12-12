package main

import (
	"slices"
	"testing"
)

func TestReleasePlatform(t *testing.T) {
	got, err := releasePlatform("deb", "arm")
	if err != nil || got != "linux-deb-armhf" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := releasePlatform("deb", "386"); err == nil {
		t.Error("386 should be rejected")
	}
}

func TestParseVersion(t *testing.T) {
	for in, want := range map[string]string{
		"installed 1.147.0-1794903003": "1.147.0",
		"installed 1.147.0":            "1.147.0",
		"config-files 1.147.0-1":       "",
		"":                             "",
	} {
		if got := parseVersion(in); got != want {
			t.Errorf("parseVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestInstallCommandReinstall(t *testing.T) {
	_, args := installCommand("deb", "code.deb", "1.0.0", "1.0.0")
	if !slices.Contains(args, "--reinstall") {
		t.Errorf("missing --reinstall: %v", args)
	}
}
