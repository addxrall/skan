package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetFolder(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "skan.json")
	a := newApp(defaultConfig(), cfgPath)

	if _, err := a.setFolder("relative/dir"); err == nil {
		t.Fatal("relative path accepted")
	}

	want := filepath.Join(tmp, "nowy", "folder")
	got, err := a.setFolder(want + "/")
	if err != nil || got != want {
		t.Fatalf("setFolder = %q, %v; want %q", got, err, want)
	}
	if st, err := os.Stat(want); err != nil || !st.IsDir() {
		t.Fatal("folder not created")
	}
	cfg, err := loadConfig(cfgPath)
	if err != nil || cfg.OutputDir != want {
		t.Fatalf("config not saved: %v %q", err, cfg.OutputDir)
	}

	home, _ := os.UserHomeDir()
	a.cfgPath = filepath.Join(tmp, "skan2.json")
	if got, _ := a.setFolder("~"); got != home {
		t.Fatalf("~ expanded to %q", got)
	}
	if strings.Contains(a.cfg.OutputDir, "~") {
		t.Fatal("tilde kept")
	}
}
