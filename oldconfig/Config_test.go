package config

import (
	"os"
	"path/filepath"
	"testing"

	"main/config/layout"
)

func TestLoadFileIncludesSupportedConfigTypes(t *testing.T) {
	root := t.TempDir()
	writeFile := func(relativePath, contents string) {
		t.Helper()
		path := filepath.Join(root, relativePath)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	writeFile("root.gsc", `$include { "parts/*" "packages" }
setup {
  resolution = "1600x900"
  window_mode = "fullscreen"
}
`)
	writeFile("parts/included.gsc", "included {\n  value = 42\n}\n")
	writeFile("parts/ignored.style", "ignored { value = true }\n")
	writeFile("parts/ignored.comment", "ignored { value = true }\n")
	writeFile("parts/ignored.txt", "ignored { value = true }\n")
	writeFile("packages/audio.gsc.package", "volume = 7\n")
	writeFile("packages/audio/core.gsc.package", "enabled = true\n")

	loaded := NewConfig()
	if err := LoadFile(filepath.Join(root, "root.gsc"), &loaded); err != nil {
		t.Fatal(err)
	}

	if got := loaded.Get("setup.resolution"); got != "1600x900" {
		t.Errorf("setup.resolution = %#v, want %q", got, "1600x900")
	}
	if got := loaded.Get("included.value"); got != int64(42) {
		t.Errorf("included.value = %#v, want 42", got)
	}
	if got := loaded.Get("audio.core.enabled"); got != true {
		t.Errorf("audio.core.enabled = %#v, want true", got)
	}
	if got := loaded.Get("audio.volume"); got != int64(7) {
		t.Errorf("audio.volume = %#v, want 7", got)
	}
	if got := loaded.Get("ignored.value"); got != nil {
		t.Errorf("ignored.value = %#v, want nil", got)
	}
}

func TestStripCommentKeepsQuotedSlashes(t *testing.T) {
	got := layout.StripComment(`url = "https://example.test/a//b" // ignored`)
	want := `url = "https://example.test/a//b" `
	if got != want {
		t.Errorf("StripComment() = %q, want %q", got, want)
	}
}
