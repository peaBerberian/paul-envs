# Changelog

## v0.11.0 (2026-12-07)

### Features

- Add `pi` LLM "agentic" tool through `create --pi`. Its state (`~/.pi/agent`) is kept between runs.

### Bug fixes

- Fix shared-cache access on SELinux systems by labeling Podman's cache mount as shared (`:z`).
- Default new macOS projects to container IDs `1000:1000` to avoid Ubuntu group collisions, and map Podman's VM user to the configured IDs.
- Fix tools initialized by user dotfiles (e.g. atuin's history) using paths outside of the persisted volumes. paul-envs now sets its environment at the start of shell configs instead of the end.
- Fix `.claude/` and `.codex/` in user dotfiles being ignored by Claude Code, and Codex state no longer persisting when `.codex/` is in dotfiles.
- Stop paul-envs from initializing again tools user dotfiles already initialized, which undid their init options (e.g. `atuin init --disable-up-arrow`).

### Improvements

- On macOS and Windows, tell users to run `podman machine start` when a Podman command fails because the Podman machine is stopped, instead of a generic connection error.
- Shell completions now offer `run --engine`, and suggest nothing after `run`'s project name, where arguments go to the container command.

## v0.10.0 (2026-11-28)

### Bug fixes

- Persist Claude Code's `~/.claude.json` by setting `CLAUDE_CONFIG_DIR` to `$XDG_STATE_HOME/claude`.
- Rebuilding now updates mise-installed languages and Claude Code in projects that already ran. They were read from the persisted local volume, which was only filled on a project's first run.

### Changes

- The persisted local volume now only holds run-time state. Tools installed with `mise install` inside a container are no longer kept between containers.
- Claude Code no longer updates itself: rebuild the image to update it.

## v0.9.0 (2026-11-17)

### Features

- Add `stop` and `kill` commands to terminate running project containers
- Show each project's container status in `list`.
- Show image, persisted data, temporary data, and shared cache sizes in `list`.
- Add `version --short` to print only the application version without detecting Docker or Podman.

### Bug fixes

- Fix containers asking for a password at startup with Podman 6.2+.
- Recognize flags after positional arguments in `build`, `remove`, `stop`, `kill`, and `completion`.
- Reject extra project arguments to `build`.
- Stop `run` when the rebuild confirmation prompt fails instead of starting a build.

## v0.8.1 (2026-10-02)

### Bug fixes

- Preserve the host terminal's color capabilities in interactive containers
- Use Corepack for Yarn so projects can select Yarn Classic or Berry through `packageManager`
- When asked, now install Codex with its new standalone installer instead of the previous fetch-from-github solution
- Update to the new official install commands and URLs for Atuin, mise, and Jujutsu

### Improvements

- Add `unzip` and `ripgrep` to the default installed packages on new images (too useful to make optional)

## v0.8.0 (2026-04-19)

### Changes

- `dotfiles` is now in a project-specific directory alongside `build.conf` and `run.conf`, it can still be initially "seeded" by the config's dotfile
- dotfiles now only apply at `run`-time. Updating dotfiles does not lead to a re-build
- `GIT_AUTHOR_NAME` and `GIT_AUTHOR_EMAIL` are now part of `run.conf`, and do not necessitate a re-build when updated
- `create` command flags now don't silently disable other unspecified args (e.g. `--neovim` which - as a tool - would imply no other tool) in CLI mode, confirmation is asked instead
- `run` and `remove` by default now rely on the last relied on container engine
- `clean` command steps now are variable based on the container engine to better reflect what they do

### Features

- Add `DOTFILES_PATH` to `run.conf` to let user configure where dotfiles are
- Add `--engine` flag to `build` command to explicitly force a container engine
- Add `--engine` flag to `run` command to explicitly force a container engine
- Add `--engine` flag to `remove` command to explicitly force a container engine
- Add `--no-prompt` flag to `remove` command
- Add `--no-cache` flag to `build` command
- Add `--no-prompt` flag to `clean` command
- Add `--projects` flag to `clean` command
- Add `--config` flag to `clean` command
- Add `--managed-resources` flag to `clean` command
- Add `--build-cache` flag to `clean` command
- Add `completion` command to generate shell autocompletion (for `bash`, `zsh` and `fish` for now)
- `help` flag per-command
- `list` now considers all engines
- More resilient Dockerfile when firefox installation fails

### Bug fixes

- Restore explicit language version configuration in the TUI

## v0.7.0 (2026-04-14)

### Changes

- Remove `.env` and `compose.yaml` configuration in profit of `build.conf` and `run.conf` files whose influence (necessitate a re-build or not) is much clearer
- make `mise` opt-out, not opt-in, as it is basically needed for fine-grained versions for language tooling
- for languages `latest` now means the latest published stable version of a language, not whatever is present in Ubuntu's repositories
- In the project config directory, put the internal `paul-envs` stuff in `.paul-envs` directory so it's given less importance than the actual config

### Features

- Stop the need for a `compose`-compatible tool (`docker compose` or `podman-compose`), just the base container engine (`docker` or `podman`) is needed now
- Don't re-build if only run-associated config is fixed
- tui: separate agent step from tools step to be more readable

### Bug fixes

- `run` commands (e.g. `paul-envs run my-project <COMMANDS>`) now can be anything availabe when running the shell, including mise-installed tools
- Ensure `mise` make language available when they are configured to be `latest`
- Still set base directory envs (e.g. `XDG_*`) for login shells

## v0.6.0 (2026-04-12)

### Features

- Make it compatible with `podman-compose` to enable rootless usage

### Bug fixes

- Store `.claude` and `.codex` in `$XDG_STATE_HOME` so they persist

## v0.5.0 (2026-02-08)

### Features

- Add `firefox` web browser
- Add `opencode` LLM "agentic" tool

## v0.4.0 (2026-02-06)

### Features

- Add `claude-Code` LLM "agentic" tool
- Add `codex` LLM "agentic" tool

## v0.3.0 (2025-12-10)

### Features

- Add `delta` pager

### Bug fixes

- Replace with newer Dockerfile on `build` and `create`

## v0.2.0 (2025-12-09)

### Features

- Add `Oh My Posh` prompt (due to better support of jujutsu)

### Bug fixes

- `version`: fix `version` command formatting for the tool's version

## v0.1.0 (2025-12-06)

Initial versioned release after rewrite in Go (from BASH)
