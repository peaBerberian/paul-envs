package files

import (
	"strings"
	"testing"
)

func TestEmbeddedEntrypointContainsRuntimeManagement(t *testing.T) {
	content, err := assets.ReadFile("embeds/entrypoint.sh")
	if err != nil {
		t.Fatalf("read embedded entrypoint: %v", err)
	}
	script := string(content)

	checks := []string{
		"write_shell_files()",
		"sync_dotfiles()",
		"apply_git_config()",
		"--exclude=.container-cache",
		`--exclude=".container-env.*"`,
		`--exclude=".container-init.*"`,
		`tar -C "$HOME" --dereference -xf -`,
		"paul-envs managed $1 env",
		"paul-envs managed $1 init",
		"paul-envs managed fish env",
		"paul-envs managed fish init",
		"git config --global user.name",
		"git config --global user.email",
		`export COREPACK_HOME="${HOME_DIR}/.container-cache/corepack"`,
		"set -gx COREPACK_HOME ${HOME_DIR}/.container-cache/corepack",
	}
	for _, check := range checks {
		if !strings.Contains(script, check) {
			t.Fatalf("entrypoint missing expected content: %s", check)
		}
	}
}
