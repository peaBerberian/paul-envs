package versions

import "github.com/peaberberian/paul-envs/internal/utils"

// Version of this application
// TODO: automatize
var Version = utils.Version{
	Major: 0,
	Minor: 11,
	Patch: 0,
}

// Version the Dockerfile and generated project files have as semver.
// It could be considered that project files have a dependency on the base
// Dockerfile. As such a new minor for base files is
// still compatible to older project files with the same major, but not
// vice-versa.
//
// # Changes
//   - 1.0.0: Base version
//   - 1.1.0: Added `INSTALL_OH_MY_POSH` env installing the `Oh My Posh` prompt
//   - 1.2.0: Added `INSTALL_CLAUDE_CODE` and `INSTALL_CODEX` envs
//   - 1.3.0: Added `INSTALL_OPEN_CODE`, `INSTALL_FIREFOX` envs
//   - 1.4.0: Added `userns_mode: keep-id` for Podman parity with Docker
//     Redirect in Dockerfile `.claude` and `.codex` to XDG_DATA_HOME for persistence
//   - 1.5.0: Set envs (XDG_* etc.) in global shellrc confs, so it's available in login shells
//   - 2.0.0: Replace per-project compose/env files with build.conf/run.conf
//   - 2.1.0: Move dotfiles sync, git identity, and managed shell overrides to container start
//   - 2.1.1: Install Codex through its standalone installer so its complete package is available
//   - 2.2.0: Keep mise and Claude Code installs in the image instead of the
//     persisted local volume, which is no longer seeded at container start.
//     Disable Claude Code's auto-updater. Set `CLAUDE_CONFIG_DIR` so
//     `~/.claude.json` persists. Export tool-specific envs per install step
//     instead of through `ENV`.
//   - 2.3.0: Added `INSTALL_PI` env, keeping pi's state in the persisted
//     local volume. Set shell envs at the start of shell configs, so user
//     dotfiles see them. Only initialize tools user dotfiles did not
//     initialize. Follow symlinked directories (e.g. `~/.claude`) when
//     syncing dotfiles.
var DockerfileVersion = utils.Version{
	Major: 2,
	Minor: 3,
	Patch: 0,
}

// Format of generated build.conf files.
//
// # Changes
//   - 1.2.0: Added `INSTALL_PI` directive
var BuildConfigVersion = utils.Version{
	Major: 1,
	Minor: 2,
	Patch: 0,
}

// Format of generated run.conf files.
var RuntimeConfigVersion = utils.Version{
	Major: 1,
	Minor: 1,
	Patch: 0,
}

// Format of the "project.lock" files: the lockfiles of the various projects.
var ProjectLockVersion = utils.Version{
	Major: 1,
	Minor: 0,
	Patch: 0,
}

// Format of the "project.buildinfo" files: Information on the last build performed for a project
var BuildInfoVersion = utils.Version{
	Major: 2,
	Minor: 0,
	Patch: 0,
}
