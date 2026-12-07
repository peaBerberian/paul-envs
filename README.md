# paul-envs

`paul-envs` gives each project its own dev container.

I can work in it myself or let a coding agent run commands, install tools
without changing what’s installed on my machine, and read only what I choose to
share.

<video src="https://github.com/user-attachments/assets/4bebeed3-de20-4dfc-bc32-6218a2b60284"></video>

_Video: Creating and running a project with `paul-envs`. Here even development
itself can take place inside the container._

## What's this

`paul-envs` is both a wrapper over container-engine `build` / `run` workflows
(`docker` or `podman`) and a configuration generator for them.

The goal is to allow for a minimal ephemeral dev environment both to directly
develop on it (e.g. through neovim) and/or for letting an LLM agent work on it,
without fearing about environment pollution or oversharing.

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

## Why creating this

I often have to switch between projects at work. Some are large JS projects
where dependencies change all the time and tools like `mkcert` can change
system files. My setup is also different enough from the other developers'
that I run into issues they don't see.

I wanted to work on those projects without changing my own setup. Since I
mostly use Neovim and CLI tools, I could do the work inside an Ubuntu LTS
container with just the tools I needed.

Then came LLM agents, which became another good reason to rely on this project:
I only give the agent an isolated env with mounts and tools I choose.

Today I still rely on this double usage with this project.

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
paul-envs create ~/work/api \
  --name myapp \
  --shell zsh \
  --nodejs 22.11.0 \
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

# Clean up paul-envs configuration and managed container resources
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
