package lab

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadAndPrepare(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "backup.json")
	if err := os.WriteFile(path, []byte(`{"task":"Don't run $(echo surprise)","hint":"test","check":"false"}`), 0600); err != nil {
		t.Fatal(err)
	}
	labs, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	exercise := labs["backup"]
	if len(exercise.Solutions) != 1 {
		t.Fatal("missing default solution")
	}
	cmd := exec.Command("sh", "-eu")
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(exercise.SetupScript())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
	out, err := exec.Command("sh", filepath.Join(dir, ".tools/task")).Output()
	if err != nil || string(out) != exercise.Task+"\n" {
		t.Fatalf("task text changed: %q, %v", out, err)
	}
}

func TestNormalizeName(t *testing.T) {
	for _, name := range []string{"Noisy Telemetry", "Noisy_Telemetry", "Nóisy-Telemetry"} {
		if got := NormalizeName(name); got != "noisy-telemetry" {
			t.Errorf("%q normalized to %q", name, got)
		}
	}
}

func TestCategories(t *testing.T) {
	for topic, want := range map[string]string{
		"PostgreSQL": "Databases", "Processes": "Linux Processes", "Gunicorn": "Backend",
		"permissions, symlinks, logs": "Files & Storage, Logs & Monitoring",
		"ports, csv, processes":       "Networking, Shell & Data, Linux Processes",
		"custom":                      "Other",
	} {
		if got := strings.Join(Categories(topic), ", "); got != want {
			t.Errorf("%s: got %s, want %s", topic, got, want)
		}
	}
}

func TestFix(t *testing.T) {
	for want, solutions := range map[string][]string{
		"chmod 755 site": {"#!/bin/sh\nset -eu\ncd /tmp\nchmod 755 site\n"},
		"rm a\nrm b":     {"rm a", "rm b"},
		"cd /tmp":        {"cd /tmp"},
		"":               nil,
	} {
		if got := (Exercise{Solutions: solutions}).Fix(); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}
