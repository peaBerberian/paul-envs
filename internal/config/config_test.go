package config

import (
	"os"
	"runtime"
	"strconv"
	"testing"
)

func TestNewDefaultIdentity(t *testing.T) {
	for _, sudoUser := range []string{"", "paul-envs-nonexistent-test-user"} {
		t.Run("sudo="+sudoUser, func(t *testing.T) {
			t.Setenv("SUDO_USER", sudoUser)
			cfg := New("developer", ShellFish)
			wantUID, wantGID := "1000", "1000"
			if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
				wantUID = strconv.Itoa(os.Getuid())
				wantGID = strconv.Itoa(os.Getgid())
			}
			if cfg.UID != wantUID || cfg.GID != wantGID {
				t.Fatalf("New() identity = %s:%s, want %s:%s on %s", cfg.UID, cfg.GID, wantUID, wantGID, runtime.GOOS)
			}
			if cfg.Username != "developer" || cfg.Shell != ShellFish {
				t.Fatalf("New() changed username or shell: %+v", cfg)
			}
		})
	}
}
