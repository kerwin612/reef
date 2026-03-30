package enhancement

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// Installer manages probe plugin files in the OC extensions directory.
type Installer struct {
	extensionsDir string
	probeFS       fs.FS
}

// NewInstaller creates a new Installer. The target directory is {ocStateDir}/extensions/reef-probe.
// probeFS provides the embedded probe files and may be nil.
func NewInstaller(ocStateDir string, probeFS fs.FS) *Installer {
	return &Installer{
		extensionsDir: filepath.Join(ocStateDir, "extensions", "reef-probe"),
		probeFS:       probeFS,
	}
}

// IsInstalled returns true if openclaw.plugin.json exists in the target directory.
func (inst *Installer) IsInstalled() bool {
	_, err := os.Stat(filepath.Join(inst.extensionsDir, "openclaw.plugin.json"))
	return err == nil
}

// ocStateDir returns the OC state directory (two levels up from extensionsDir).
func (inst *Installer) ocStateDir() string {
	return filepath.Dir(filepath.Dir(inst.extensionsDir))
}

// CheckOCStateDir verifies that the OC state directory looks valid.
func (inst *Installer) CheckOCStateDir() error {
	stateDir := inst.ocStateDir()
	if _, err := os.Stat(stateDir); os.IsNotExist(err) {
		return fmt.Errorf("OpenClaw state directory not found: %s", stateDir)
	}
	agentsDir := filepath.Join(stateDir, "agents")
	if _, err := os.Stat(agentsDir); os.IsNotExist(err) {
		return fmt.Errorf("OpenClaw state directory invalid: %s/agents not found", stateDir)
	}
	return nil
}

// pluginListEntry represents one plugin from `openclaw plugins list --json`.
type pluginListEntry struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
	Status  string `json:"status"` // "loaded", "disabled", "error", etc.
	Error   string `json:"error,omitempty"`
}

// CheckOCStatus queries the OC CLI to verify whether the probe plugin is recognized.
// Returns (isLoaded, statusLabel, errorMessage).
func (inst *Installer) CheckOCStatus() (bool, string, string) {
	if !inst.IsInstalled() {
		return false, "not_installed", ""
	}

	ocBin, err := exec.LookPath("openclaw")
	if err != nil {
		return false, "oc_not_found", "openclaw CLI not found in PATH"
	}

	cmd := exec.Command(ocBin, "plugins", "list", "--json")
	output, err := cmd.Output()
	if err != nil {
		return false, "oc_cli_error", fmt.Sprintf("openclaw plugins list failed: %v", err)
	}

	// OC may return an array or an object with plugins field.
	var plugins []pluginListEntry
	if err := json.Unmarshal(output, &plugins); err != nil {
		// Try wrapping in object.
		var wrapper struct {
			Plugins []pluginListEntry `json:"plugins"`
		}
		if err2 := json.Unmarshal(output, &wrapper); err2 != nil {
			return false, "parse_error", fmt.Sprintf("cannot parse openclaw output: %v", err)
		}
		plugins = wrapper.Plugins
	}

	for _, p := range plugins {
		if p.ID == "reef-probe" {
			return p.Status == "loaded" || p.Enabled, p.Status, p.Error
		}
	}

	return false, "not_recognized", "plugin files exist but OpenClaw does not recognize it (may need restart)"
}

// Install copies the embedded probe files to the OC extensions directory.
func (inst *Installer) Install() error {
	if inst.probeFS == nil {
		return fmt.Errorf("probe dist not available (built without embedded probe?)")
	}

	// Verify OC state directory.
	if err := inst.CheckOCStateDir(); err != nil {
		return fmt.Errorf("%w. Please ensure OpenClaw is installed and has been run at least once.", err)
	}

	// Copy files.
	if err := inst.copyFiles(); err != nil {
		return err
	}

	// Try to enable via OC CLI (best-effort).
	if ocBin, err := exec.LookPath("openclaw"); err == nil {
		_ = exec.Command(ocBin, "plugins", "enable", "reef-probe").Run()
	}

	return nil
}

// Uninstall removes the probe directory and tries to disable via OC CLI.
func (inst *Installer) Uninstall() error {
	// Try to disable via OC CLI first (best-effort).
	if ocBin, err := exec.LookPath("openclaw"); err == nil {
		_ = exec.Command(ocBin, "plugins", "disable", "reef-probe").Run()
	}

	return os.RemoveAll(inst.extensionsDir)
}

// copyFiles walks probeFS and writes all files to the extensions directory.
func (inst *Installer) copyFiles() error {
	return fs.WalkDir(inst.probeFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(inst.extensionsDir, path)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		src, err := inst.probeFS.Open(path)
		if err != nil {
			return fmt.Errorf("open embedded %s: %w", path, err)
		}
		defer src.Close()
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		dst, err := os.Create(target)
		if err != nil {
			return fmt.Errorf("create %s: %w", target, err)
		}
		defer dst.Close()
		if _, err := io.Copy(dst, src); err != nil {
			return fmt.Errorf("copy %s: %w", path, err)
		}
		return nil
	})
}
