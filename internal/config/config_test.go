package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := Default()

	if cfg.Appearance.Theme != "nord" {
		t.Errorf("expected default theme 'nord', got %q", cfg.Appearance.Theme)
	}
	if cfg.Appearance.TimestampFormat != "3:04 PM" {
		t.Errorf("expected default timestamp format '3:04 PM', got %q", cfg.Appearance.TimestampFormat)
	}
	if !cfg.Notifications.Enabled {
		t.Error("expected notifications enabled by default")
	}
	if cfg.General.DownloadDir != "~/Downloads" {
		t.Errorf("expected default download_dir '~/Downloads', got %q", cfg.General.DownloadDir)
	}
}

func TestLoadConfigFromFile(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	err := os.WriteFile(configPath, []byte(`
[general]
default_workspace = "myteam"

[appearance]
theme = "light"

[animations]
enabled = false

[cache]
message_retention_days = 7
`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Appearance.Theme != "light" {
		t.Errorf("expected theme 'light', got %q", cfg.Appearance.Theme)
	}
}

// TestLoadConfig_DownloadDirExpansion covers Load()'s handling of
// general.download_dir: the default (and any user-supplied "~"-prefixed
// value) is expanded against the real home directory, while an absolute
// path passes through unchanged.
func TestLoadConfig_DownloadDirExpansion(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory available in this environment")
	}

	cases := []struct {
		name     string
		toml     string
		expected string
	}{
		{
			name:     "unset uses default and expands",
			toml:     "",
			expected: filepath.Join(home, "Downloads"),
		},
		{
			name:     "tilde path expands",
			toml:     "[general]\ndownload_dir = \"~/slack-files\"\n",
			expected: filepath.Join(home, "slack-files"),
		},
		{
			name:     "absolute path passes through unchanged",
			toml:     "[general]\ndownload_dir = \"/custom/downloads\"\n",
			expected: "/custom/downloads",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.toml")
			if err := os.WriteFile(path, []byte(tc.toml), 0644); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.General.DownloadDir != tc.expected {
				t.Errorf("expected download_dir %q, got %q", tc.expected, cfg.General.DownloadDir)
			}
		})
	}
}

// TestLoadConfig_DownloadDirFallsBackWhenHomeUnresolvable covers the
// case where "~" expansion can't resolve a home directory (e.g. $HOME
// unset): Load() must fall back to the pre-configurable-directory
// default rather than leaving a literal, unusable "~/..." path.
func TestLoadConfig_DownloadDirFallsBackWhenHomeUnresolvable(t *testing.T) {
	t.Setenv("HOME", "")

	if _, err := os.UserHomeDir(); err == nil {
		t.Skip("os.UserHomeDir() still resolves with HOME unset on this platform")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	expected := filepath.Join(os.TempDir(), "slk-files")
	if cfg.General.DownloadDir != expected {
		t.Errorf("expected fallback download_dir %q, got %q", expected, cfg.General.DownloadDir)
	}
}

func TestThemeParsing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	data := []byte(`
[theme]
primary = "#FF0000"
accent = "#00FF00"
`)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme.Primary != "#FF0000" {
		t.Errorf("expected primary #FF0000, got %q", cfg.Theme.Primary)
	}
	if cfg.Theme.Accent != "#00FF00" {
		t.Errorf("expected accent #00FF00, got %q", cfg.Theme.Accent)
	}
	if cfg.Theme.Background != "" {
		t.Errorf("expected empty background, got %q", cfg.Theme.Background)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	cfg, err := Load("/nonexistent/path/config.toml")
	if err != nil {
		t.Fatal("expected no error for missing file, got:", err)
	}
	// Should return defaults
	if cfg.Appearance.Theme != "nord" {
		t.Errorf("expected default theme 'nord', got %q", cfg.Appearance.Theme)
	}
}

func TestConfig_ImageDefaults(t *testing.T) {
	// Loading a missing/empty config file should yield image-related defaults.
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Appearance.ImageProtocol != "auto" {
		t.Errorf("expected default image_protocol 'auto', got %q", cfg.Appearance.ImageProtocol)
	}
	if cfg.Appearance.MaxImageRows != 20 {
		t.Errorf("expected default max_image_rows 20, got %d", cfg.Appearance.MaxImageRows)
	}
	if cfg.Cache.MaxImageCacheMB != 200 {
		t.Errorf("expected default max_image_cache_mb 200, got %d", cfg.Cache.MaxImageCacheMB)
	}

	// Default() directly should also yield these values.
	d := Default()
	if d.Appearance.ImageProtocol != "auto" {
		t.Errorf("Default() image_protocol = %q, want 'auto'", d.Appearance.ImageProtocol)
	}
	if d.Appearance.MaxImageRows != 20 {
		t.Errorf("Default() max_image_rows = %d, want 20", d.Appearance.MaxImageRows)
	}
	if d.Cache.MaxImageCacheMB != 200 {
		t.Errorf("Default() max_image_cache_mb = %d, want 200", d.Cache.MaxImageCacheMB)
	}

}

// MouseWheelLines: default is 3, an unset/zero value is coerced to 3 on
// Load (defends against partial [appearance] blocks), and an explicit
// positive value passes through.
func TestConfig_MouseWheelLines(t *testing.T) {
	// Default value from Default().
	if d := Default(); d.Appearance.MouseWheelLines != 3 {
		t.Errorf("Default() mouse_wheel_lines = %d, want 3", d.Appearance.MouseWheelLines)
	}

	// Missing key in [appearance]: Load should fall back to 3.
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("[appearance]\ntheme = \"nord\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Appearance.MouseWheelLines != 3 {
		t.Errorf("missing key: mouse_wheel_lines = %d, want 3", cfg.Appearance.MouseWheelLines)
	}

	// Explicit override passes through.
	path2 := filepath.Join(dir, "config2.toml")
	if err := os.WriteFile(path2, []byte("[appearance]\nmouse_wheel_lines = 7\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg2, err := Load(path2)
	if err != nil {
		t.Fatal(err)
	}
	if cfg2.Appearance.MouseWheelLines != 7 {
		t.Errorf("override: mouse_wheel_lines = %d, want 7", cfg2.Appearance.MouseWheelLines)
	}

	// Negative or zero explicit values are clamped to the default 3.
	path3 := filepath.Join(dir, "config3.toml")
	if err := os.WriteFile(path3, []byte("[appearance]\nmouse_wheel_lines = -2\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg3, err := Load(path3)
	if err != nil {
		t.Fatal(err)
	}
	if cfg3.Appearance.MouseWheelLines != 3 {
		t.Errorf("negative clamp: mouse_wheel_lines = %d, want 3", cfg3.Appearance.MouseWheelLines)
	}
}

func TestConfig_ImageOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	data := []byte(`
[appearance]
image_protocol = "halfblock"
max_image_rows = 10

[cache]
max_image_cache_mb = 50
identity_ttl_days = 0
`)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Appearance.ImageProtocol != "halfblock" {
		t.Errorf("expected image_protocol 'halfblock', got %q", cfg.Appearance.ImageProtocol)
	}
	if cfg.Appearance.MaxImageRows != 10 {
		t.Errorf("expected max_image_rows 10, got %d", cfg.Appearance.MaxImageRows)
	}
	if cfg.Cache.MaxImageCacheMB != 50 {
		t.Errorf("expected max_image_cache_mb 50, got %d", cfg.Cache.MaxImageCacheMB)
	}
}

func loadConfigString(t *testing.T, body string) Config {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// The two [marks] options default in opposite directions: an unset
// config yields persist_all off (lowercase marks temporary) and
// show_jump_overlay on.
func TestConfig_MarksDefaults(t *testing.T) {
	cfg := loadConfigString(t, "")
	if cfg.Marks.PersistAll {
		t.Error("persist_all must default to off (lowercase marks are session-only)")
	}
	if cfg.Marks.ShowJumpOverlay != nil {
		t.Fatalf("show_jump_overlay must be unset (nil) by default, got %v", *cfg.Marks.ShowJumpOverlay)
	}
	if !cfg.EffectiveShowJumpOverlay() {
		t.Error("unset show_jump_overlay must resolve to on")
	}
}

func TestConfig_MarksPersistAllExplicit(t *testing.T) {
	cfg := loadConfigString(t, "[marks]\npersist_all = true\n")
	if !cfg.Marks.PersistAll {
		t.Error("persist_all = true must be honoured")
	}
}

func TestConfig_MarksShowJumpOverlayExplicit(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want bool
	}{
		{"on", "[marks]\nshow_jump_overlay = true\n", true},
		{"off", "[marks]\nshow_jump_overlay = false\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := loadConfigString(t, tc.body)
			if cfg.Marks.ShowJumpOverlay == nil {
				t.Fatal("an explicit show_jump_overlay must set the pointer")
			}
			if got := cfg.EffectiveShowJumpOverlay(); got != tc.want {
				t.Fatalf("EffectiveShowJumpOverlay = %v, want %v", got, tc.want)
			}
		})
	}
}

// The whole point of the *bool: an explicit false must be
// distinguishable from leaving the option unset, so a user who flips
// the option off is not silently re-defaulted to on.
func TestConfig_MarksShowJumpOverlayFalseDistinguishableFromUnset(t *testing.T) {
	unset := loadConfigString(t, "")
	off := loadConfigString(t, "[marks]\nshow_jump_overlay = false\n")

	if unset.Marks.ShowJumpOverlay != nil {
		t.Fatalf("unset must leave the pointer nil, got %v", *unset.Marks.ShowJumpOverlay)
	}
	if off.Marks.ShowJumpOverlay == nil || *off.Marks.ShowJumpOverlay {
		t.Fatalf("explicit false must set the pointer to false, got %v", off.Marks.ShowJumpOverlay)
	}
	if unset.EffectiveShowJumpOverlay() == off.EffectiveShowJumpOverlay() {
		t.Fatal("unset and explicit false must resolve differently")
	}
}

// An unset [compose].stay_in_insert_after_send is off: sending drops back
// to normal mode unless the user asks otherwise.
func TestConfig_ComposeStayInInsertDefault(t *testing.T) {
	if loadConfigString(t, "").Compose.StayInInsertAfterSend {
		t.Error("unset stay_in_insert_after_send must be off")
	}
}

func TestConfig_ComposeStayInInsertExplicit(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want bool
	}{
		{"on", "[compose]\nstay_in_insert_after_send = true\n", true},
		{"off", "[compose]\nstay_in_insert_after_send = false\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := loadConfigString(t, tc.body).Compose.StayInInsertAfterSend; got != tc.want {
				t.Fatalf("StayInInsertAfterSend = %v, want %v", got, tc.want)
			}
		})
	}
}
