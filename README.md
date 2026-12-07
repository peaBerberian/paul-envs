# paul-envs

`paul-envs` is a dev container manager to let me easily work on multiple large
projects with rapidly changing dependencies in isolated and minimal
preconfigured environments.

<video src="https://github.com/user-attachments/assets/4bebeed3-de20-4dfc-bc32-6218a2b60284"></video>

_Video: Creating and running a project with `paul-envs`. Here even development
itself can take place inside the container._

## What's this

`paul-envs` is both a wrapper over container-engine `build` / `run` workflows
(`docker` or `podman`) and a configuration generator for them.

The goal is to allow for a clean ephemeral environment to dev on various projects
directly in the container without fearing about poor platform compatibility or
environment pollution

Each of the created containers is similar in a way to [dev
containers](https://containers.dev/) in that they are targeted for development
usages but mine is optimized for multi-projects workflows and CLI-heavy usage.

Key features:

- **Ephemeral by default**: Only project files and key directories (e.g.
  terminal history, installed tools' stored data, editor plugins...) are
  persisted. Everything else resets on exit, keeping the environment clean.

- **Multi-projects**: Multiple images can be handled, each being linked to a
  project directory on your host.

- **Minimal base**: The containers are just Ubuntu LTS and your chosen CLI
  tools. This means no unnecessary package and a very common - thus tested -
  base.

- **Dev-oriented**: Possibility to opt-in to the installation of many popular
  CLI tools (`neovim`, `atuin`, `mise`, `jujutsu`, `zellij`, `claude code`...)
  as well as many language toolkits (Node.js + npm, Rust + cargo, go, python +
  pip + venv and WebAssembly tools like binaryen) or even a web browser.

- **optional SSH**: You can opt-in to ssh access from the host (e.g. for
  relying on your host's GUI editor), just like "devcontainers".

- **Shared caches**: cache directories are shared across all projects to avoid
  redundant downloads.

- **Fast setup**: Single shared `Dockerfile` means new project containers
  build quickly.

- **Easy to use**: I made it compatible with MacOS, Linux and Windows, with
  automatic x86_64 or arm64 container creation depending on the host.

  The `paul-envs` binary also guides you when you call any command without
  argument.

## Comparison with other similar tools

Regarding **alternatives**, `paul-envs` fit in a sweet spot for me:

**vs. dev containers:**
Dev containers include IDE integration, is generally plug-and-play, and has a
rich ecosystem. `paul-envs` is editor-agnostic, CLI-specialized, handle multiple
projects directly and is simpler conceptually.

**vs. Devbox:**
Devbox has deterministic and reproducible environments thanks to `nix`, yet
doesn't provide complete isolation - e.g. your own `$HOME` directory can still
be updated by your project's scripts.
`paul-envs` rely on full container isolation at the cost of less
reproducibility, it also relies on a familiar Ubuntu LTS instead of `nix`.

**vs. docker / podman directly:**
`paul-envs` wraps `docker` / `podman` calls and adds multi-project management,
project initialization, and good defaults for a CLI-based development
environment.
It can be seen as a "convenience layer" on top of direct container engine
commands.

**vs. bubblewrap:**
`bubblewrap` is more low-level: it is great to isolate one command with specific
mounts and restrictions. `paul-envs` is more opinionated, but it manages a whole
per-project development environment with image builds, runtime config, installed
tools and persistent caches.

**vs. nix-shell / direnv:**
These manipulate your environment (PATH, env vars) but don't provide container
isolation (same issue than with `devbox`).

## Why creating this

I often have to switch between projects at work.

Some of those projects are very fast-moving JS projects with a lot of
dependencies churning, and new tools being added very frequently. Some of those
update system files (e.g. the `mkcert` tool) without my explicit agreement.

Moreover, most of those developers also have very similar environments between
each other, which is sadly not close to mine, so I encounter a lot of issues
that they never encounter. As those are huge projects and not my main focus, the
right action which would be to just fix those issues is very time-consuming.

I thus decided to rely on containers for developing on those projects to
protect my own system from unwanted changes and to provide a more "barebone"
and popular environment (ubuntu LTS, adding only my current developing tools to
it).
As my setup is only terminal-based (neovim, CLI tools), this can be done
easily.

At first I was just relying on `systemd-nspawn`, as this is a tool that I knew.
But by using it for this, I thought that having a base with an ephemeral
"overlay" and a few mounted "volumes" from the host (for the source code, caches
and some minimal controlled state such as shell history) was the most flexible
solution for my setup, so I ended up with a shared `Dockerfile` plus
per-project configuration files and now rely directly on a compatible container
engine.

In the end I spent some efforts making sure those files are minimal, portable
and optimized enough to efficienty be relied on for multi-projects setups, each
with its own container. For example, the order of instruction in the
`Dockerfile` have been carefully thought out to perform tasks from the
less-likely to change to the most likely for efficient caching and some
package-side caching (e.g. `yarn`, `npm` etc.) is shared between all containers
through persistent volumes.

## How to run it

First, download the latest binary [in the releases
page](https://github.com/peaBerberian/paul-envs/releases/latest).

Running that executable without any argument will list all available operations
and corresponding flags.

### 1. Create a new container's config

The idea is to create a separate container for each project (that will rely on a
same base with variations).

This container first need to be configured to point to your project and have the
right arguments (e.g. the right tools and git configuration). This is done
through the `paul-envs create` "command".

First ensure the target project is present locally in your host, then run:

```sh
paul-envs create <path/to/your/project>
```

Optionally, you may add a lot of flags to better configure that container.
Here's an example of a real-life usage:

```sh
# Will create a container named `myapp` with a default `zsh` shell and many
# configurations. Also mount your `.git-credentials` readonly to the container.
paul-envs create myapp ~/work/api \
  --name myProject \
  --shell zsh \
  --node-version 22.11.0 \
  --git-name "John Doe" \
  --git-email "john@example.com" \
  --port 8000 \
  --port 5432 \
  --package fzf \
  --package ripgrep \
  --volume ~/.git-credentials:/home/dev/.git-credentials:ro
```

Without the corresponding flags, prompts will be proposed by `paul-envs` for
important parameters (choosen shell, wanted pre-mounted volumes etc.).

What this step does is just to create both a `build.conf` and a `run.conf`
file containing your container's configuration in your application data
directory (advertised after the command succeeds). It doesn't build anything
yet.

If a global dotfiles template exists at
`$XDG_CONFIG_HOME/paul-envs/dotfiles` (or the platform-equivalent config
directory), interactive `create` will also ask whether the new project's
`dotfiles/` directory should be initialized from it. In non-interactive mode,
you can request that explicitly with `--seed-dotfiles`.

### 2. Build the container

The previous step created a `build.conf` file for build-time configuration and
a `run.conf` file for run-time configuration.

This step relies directly on an installed container engine:

- `docker` for Docker
- `podman` for Podman

To build a container, just run the `paul-envs build <NAME>` command.
For example, with a container named `myApp`, you would just do:

```sh
paul-envs build myApp
```

This will take some time as the initialization of the container is going on:
packages are loaded, tools are set-up etc.

### 3. Run the container

Now that the container is built. It can be run at any time, with the
`paul-envs run` command.
For example, with a container named `myApp`, you would do:

```sh
paul-envs run myApp
```

You will directly switch to the mounted project directory inside that container.

You can go out of that container at any time (e.g. by calling `exit` or hitting
`Ctrl+D`), as you exit that container, everything that is not part of the
"persisted volume" (see `What gets preserved vs. ephemeral` chapter) is reset to
the state it was at build-time.

### Other commands

`paul-envs` also proposes multiple other commands:

```sh
# List all created configurations, built or not
paul-envs list

# Remove the configuration file and container data for the `myApp` project
paul-envs remove myApp

# Get version information
paul-envs version

# Print shell completions
paul-envs completion bash

# Start an interactive session
paul-envs interactive

# Display global help
paul-envs help

# Uninstall paul-envs completely from your system (remove all projects, config etc.)
paul-envs clean

# Gracefully stop a project and all joined sessions (optional timeout in seconds)
# Not needed most of the time because exiting the container stops it automatically
paul-envs stop --timeout 10 myApp

# Immediately kill a project's containers and all joined sessions
paul-envs kill myApp

```

To install completions in common user-local locations:

```sh
# bash
paul-envs completion bash > ~/.local/share/bash-completion/completions/paul-envs

# zsh
paul-envs completion zsh > ~/.local/share/zsh/site-functions/_paul-envs

# fish
paul-envs completion fish > ~/.config/fish/completions/paul-envs.fish
```

### Note: The dotfiles directory

Each generated project now gets its own `dotfiles/` directory next to
`build.conf` and `run.conf`.

If you keep a reusable global template at
`$XDG_CONFIG_HOME/paul-envs/dotfiles`, `paul-envs create` can copy it into the
new project's `dotfiles/` directory:

```sh
paul-envs create ~/projects/myapp --no-prompt --seed-dotfiles
```

In interactive mode, that choice is proposed automatically when the global
template directory exists and is non-empty.

That path is referenced from `run.conf` through `DOTFILES_PATH`, which defaults
to the project-local `dotfiles/` directory. On container start, paul-envs mounts
that directory read-only and syncs its contents into the container user's
`$HOME`.

This means:

- `build.conf` only controls image capabilities and still determines rebuilds.
- `run.conf` controls session behavior such as bind mounts, ports, git identity,
  and dotfiles sync.
- changing files under `dotfiles/` does not invalidate the built image.

The dotfiles sync is broad by default, so you can keep normal sibling file
layouts such as:

```
dotfiles/
├── .bashrc
└── .config/
    ├── starship.toml
    └── nvim/
```

paul-envs keeps a small set of runtime-owned paths out of that sync, including
`.container-cache/`, `.container-local/`, `.initial-cache/`,
and the generated `.container-env.*` and `.container-init.*` files used for shell
integration.

Files deleted from `dotfiles/.claude/`, `dotfiles/.codex/` or
`dotfiles/.pi/agent/` stay in the container, as those directories are kept
between runs.

paul-envs sets its environment (tool paths, `XDG_*`, `PATH`...) at the start of
your shell config, so your dotfiles already see it and may change it. It
initializes tools (mise, starship, oh-my-posh, atuin) at the end, and only those
your dotfiles did not initialize themselves.

## What gets preserved vs. ephemeral

When working inside the container, here's what you can expect to be either
"preserved" (changes will stay from container to container) or "ephemeral" (it
will be removed when the container is exited).

- **Preserved**: the mounted project directory (`~/projects/<NAME>`), the
  "cache" directory (mounted as `~/.container-cache`) and the "local" directory
  (mounted as `~/.container-local`)

- **Ephemeral**: All other changes (further installed global packages, global
  system configurations etc.)
