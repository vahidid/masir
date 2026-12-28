package macos

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Runs the real script in a temporary folder, with stand-ins for the commands that need root.
func TestInstallScript(t *testing.T) {
	for name, want := range map[string]struct {
		service string
		code    int
		loaded  bool
	}{
		"allowed": {"#!/bin/sh\nexit 0\n", 0, true},
		"blocked": {"#!/bin/sh\nkill -9 $$\n", exitBlocked, false},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			bin := filepath.Join(root, "bin")
			_ = os.MkdirAll(bin, 0o755)
			_ = os.MkdirAll(filepath.Join(root, "Library/LaunchDaemons"), 0o755)
			source := filepath.Join(root, "it's masird")
			_ = os.WriteFile(source, []byte(want.service), 0o755)
			_ = os.WriteFile(filepath.Join(bin, "launchctl"), []byte("#!/bin/sh\n[ $1 = bootstrap ] && touch "+root+"/loaded\nexit 0\n"), 0o755)
			_ = os.WriteFile(filepath.Join(bin, "chown"), []byte("#!/bin/sh\n"), 0o755)
			_ = os.WriteFile(filepath.Join(bin, "install"), []byte("#!/bin/sh\ncp \"$7\" \"$8\"\n"), 0o755)
			script := strings.ReplaceAll(installScript(source, 501), "/Library/", root+"/Library/")
			for range 2 { // installing again must work too
				command := exec.Command("/bin/sh", "-c", script)
				command.Env = []string{"PATH=" + bin + ":/usr/bin:/bin"}
				output, _ := command.CombinedOutput()
				if code := command.ProcessState.ExitCode(); code != want.code {
					t.Fatalf("exit %d, want %d: %s", code, want.code, output)
				}
				_, plistError := os.Stat(root + servicePlist)
				_, loadError := os.Stat(root + "/loaded")
				if (plistError == nil) != want.loaded || (loadError == nil) != want.loaded {
					t.Fatalf("plist: %v, loaded: %v", plistError, loadError)
				}
			}
		})
	}
}
