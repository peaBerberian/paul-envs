#!/bin/bash

set -eu

# This is the container's entry point. All containers start here so runtime
# state, shell overrides, and optional services can be initialized before the
# user shell or command runs.

CONTAINER_USERNAME="${CONTAINER_USERNAME:-dev}"
USER_SHELL="${USER_SHELL:-/usr/bin/bash}"
HOME_DIR="/home/${CONTAINER_USERNAME}"
INITIAL_CACHE_DIR="${INITIAL_CACHE_DIR:-${HOME_DIR}/.initial-cache}"
CONTAINER_CACHE_DIR="${CONTAINER_CACHE_DIR:-${HOME_DIR}/.container-cache}"
CONTAINER_LOCAL_DIR="${CONTAINER_LOCAL_DIR:-${HOME_DIR}/.container-local}"
CACHE_MARKER="${CONTAINER_CACHE_DIR}/.initialized"
DOTFILES_MOUNT_DIR="${DOTFILES_MOUNT_DIR:-/paul-env/dotfiles}"

env_block() {
    case "$1" in
        bash|zsh)
            cat <<EOF
# paul-envs managed $1 env
[ -f ~/.container-env.$1 ] && source ~/.container-env.$1
EOF
            ;;
        fish)
            cat <<'EOF'
# paul-envs managed fish env
if test -f ~/.container-env.fish
    source ~/.container-env.fish
end
EOF
            ;;
    esac
}

init_block() {
    case "$1" in
        bash|zsh)
            cat <<EOF
# paul-envs managed $1 init
[ -f ~/.container-init.$1 ] && source ~/.container-init.$1
EOF
            ;;
        fish)
            cat <<'EOF'
# paul-envs managed fish init
if test -f ~/.container-init.fish
    source ~/.container-init.fish
end
EOF
            ;;
    esac
}

# The env block goes first, so the user's config (e.g. dotfiles initializing a
# tool) already sees paul-envs paths and may change them. The init block goes
# last, as tools ask for their init to be at the end of the shell config.
ensure_managed_blocks() {
    target_file="$1"
    shell_kind="$2"

    mkdir -p "$(dirname "$target_file")"
    touch "$target_file"

    if ! grep -qF "paul-envs managed ${shell_kind} env" "$target_file"; then
        tmp_file="$(mktemp)"
        { env_block "$shell_kind"; cat "$target_file"; } > "$tmp_file"
        # Written back through `cat` to keep symlinks, owner and mode
        cat "$tmp_file" > "$target_file"
        rm -f "$tmp_file"
    fi

    if ! grep -qF "paul-envs managed ${shell_kind} init" "$target_file"; then
        # Starts on its own line, even if the user's config has no final newline
        { echo; init_block "$shell_kind"; } >> "$target_file"
    fi
}

write_shell_files() {
    cat > "${HOME_DIR}/.container-env.bash" <<EOF
export XDG_CACHE_HOME="${HOME_DIR}/.container-cache/cache"
export XDG_STATE_HOME="${HOME_DIR}/.container-local/state"
export XDG_DATA_HOME="${HOME_DIR}/.container-local/data"
export _ZO_DATA_DIR="${HOME_DIR}/.container-local/zoxide"
export STARSHIP_CACHE="${HOME_DIR}/.container-local/starship"
export ATUIN_DB_PATH="${HOME_DIR}/.container-local/atuin/history.db"
export COREPACK_HOME="${HOME_DIR}/.container-cache/corepack"
# Claude ignores XDG; this also moves ~/.claude.json
export CLAUDE_CONFIG_DIR="${HOME_DIR}/.container-local/state/claude"
# pi is updated by rebuilding the image
export PI_SKIP_VERSION_CHECK=1
export HISTFILE="${HOME_DIR}/.container-local/.bash_history"
export PIP_CACHE_DIR="\$HOME/.container-cache/pip"
export GOPATH="\$HOME/.container-local/gopath"
export GOMODCACHE="\$HOME/.container-cache/go/mod"
export PATH="\$HOME/.local/bin:\$HOME/.opencode/bin:\$GOPATH/bin:\$PATH"
if [ -f "\$HOME/.cargo/env" ]; then
    . "\$HOME/.cargo/env"
fi
if command -v mise >/dev/null 2>&1; then
    export MISE_DATA_DIR="${HOME_DIR}/.local/share/mise"
fi
EOF

    # Each tool is only initialized if the user's config did not already do it,
    # so the user's init options win. Checked through a function each tool's
    # init defines.
    cat > "${HOME_DIR}/.container-init.bash" <<'EOF'
if command -v mise >/dev/null 2>&1 && ! declare -F mise >/dev/null; then
    eval "$(mise activate bash)"
fi
if command -v starship >/dev/null 2>&1 && ! declare -F starship_precmd >/dev/null; then
    eval "$(starship init bash)"
fi
if command -v oh-my-posh >/dev/null 2>&1 && ! declare -F set_poshcontext >/dev/null; then
    eval "$(oh-my-posh init bash)"
fi
if command -v atuin >/dev/null 2>&1 && ! declare -F __atuin_preexec >/dev/null; then
    eval "$(atuin init bash)"
fi
EOF

    cat > "${HOME_DIR}/.container-env.zsh" <<EOF
export XDG_CACHE_HOME="${HOME_DIR}/.container-cache/cache"
export XDG_STATE_HOME="${HOME_DIR}/.container-local/state"
export XDG_DATA_HOME="${HOME_DIR}/.container-local/data"
export _ZO_DATA_DIR="${HOME_DIR}/.container-local/zoxide"
export STARSHIP_CACHE="${HOME_DIR}/.container-local/starship"
export ATUIN_DB_PATH="${HOME_DIR}/.container-local/atuin/history.db"
export COREPACK_HOME="${HOME_DIR}/.container-cache/corepack"
# Claude ignores XDG; this also moves ~/.claude.json
export CLAUDE_CONFIG_DIR="${HOME_DIR}/.container-local/state/claude"
# pi is updated by rebuilding the image
export PI_SKIP_VERSION_CHECK=1
export HISTFILE="${HOME_DIR}/.container-local/.zsh_history"
export PIP_CACHE_DIR="\$HOME/.container-cache/pip"
export GOPATH="\$HOME/.container-local/gopath"
export GOMODCACHE="\$HOME/.container-cache/go/mod"
export PATH="\$HOME/.local/bin:\$HOME/.opencode/bin:\$GOPATH/bin:\$PATH"
if [ -f "\$HOME/.cargo/env" ]; then
    . "\$HOME/.cargo/env"
fi
if command -v mise >/dev/null 2>&1; then
    export MISE_DATA_DIR="${HOME_DIR}/.local/share/mise"
fi
EOF

    cat > "${HOME_DIR}/.container-init.zsh" <<'EOF'
if command -v mise >/dev/null 2>&1 && (( ! $+functions[mise] )); then
    eval "$(mise activate zsh)"
fi
if command -v starship >/dev/null 2>&1 && (( ! $+functions[prompt_starship_precmd] )); then
    eval "$(starship init zsh)"
fi
if command -v oh-my-posh >/dev/null 2>&1 && (( ! $+functions[set_poshcontext] )); then
    eval "$(oh-my-posh init zsh)"
fi
if command -v atuin >/dev/null 2>&1 && (( ! $+functions[_atuin_preexec] )); then
    eval "$(atuin init zsh)"
fi
EOF

    cat > "${HOME_DIR}/.container-env.fish" <<EOF
set -gx XDG_CACHE_HOME ${HOME_DIR}/.container-cache/cache
set -gx XDG_STATE_HOME ${HOME_DIR}/.container-local/state
set -gx XDG_DATA_HOME ${HOME_DIR}/.container-local/data
set -gx _ZO_DATA_DIR ${HOME_DIR}/.container-local/zoxide
set -gx STARSHIP_CACHE ${HOME_DIR}/.container-local/starship
set -gx ATUIN_DB_PATH ${HOME_DIR}/.container-local/atuin/history.db
set -gx COREPACK_HOME ${HOME_DIR}/.container-cache/corepack
# Claude ignores XDG; this also moves ~/.claude.json
set -gx CLAUDE_CONFIG_DIR ${HOME_DIR}/.container-local/state/claude
# pi is updated by rebuilding the image
set -gx PI_SKIP_VERSION_CHECK 1
set -gx PIP_CACHE_DIR \$HOME/.container-cache/pip
set -gx GOPATH \$HOME/.container-local/gopath
set -gx GOMODCACHE \$HOME/.container-cache/go/mod
set -gx PATH \$HOME/.local/bin \$HOME/.opencode/bin \$GOPATH/bin \$PATH
if test -f \$HOME/.cargo/env
    set -gx PATH \$HOME/.cargo/bin \$PATH
end
if type -q mise
    set -gx MISE_DATA_DIR ${HOME_DIR}/.local/share/mise
end
EOF

    cat > "${HOME_DIR}/.container-init.fish" <<'EOF'
if type -q mise; and not functions -q mise
    mise activate fish | source
end
if type -q starship; and not functions -q enable_transience
    starship init fish | source
end
if type -q oh-my-posh; and not functions -q set_poshcontext
    oh-my-posh init fish | source
end
if type -q atuin; and not functions -q _atuin_preexec
    atuin init fish | source
end
EOF

    chown "${CONTAINER_USERNAME}:${CONTAINER_USERNAME}" \
        "${HOME_DIR}/.container-env.bash" \
        "${HOME_DIR}/.container-env.zsh" \
        "${HOME_DIR}/.container-env.fish" \
        "${HOME_DIR}/.container-init.bash" \
        "${HOME_DIR}/.container-init.zsh" \
        "${HOME_DIR}/.container-init.fish"
}

sync_dotfiles() {
    if [ ! -d "$DOTFILES_MOUNT_DIR" ]; then
        return
    fi
    if [ -z "$(find "$DOTFILES_MOUNT_DIR" -mindepth 1 -print -quit 2>/dev/null)" ]; then
        return
    fi

    # `--dereference` on extraction: some $HOME directories (e.g. `~/.claude`,
    # `~/.codex`) are symlinks into the persisted local volume. Without the flag,
    # tar replaces them with plain directories: the tool then never sees the
    # synced files (Claude reads `$CLAUDE_CONFIG_DIR`) or its state stops
    # being persisted. `--keep-directory-symlink` is not enough: tar versions
    # patched for CVE-2025-45582 refuse to follow a symlink leaving its
    # parent directory, which `--dereference` disables.
    su "${CONTAINER_USERNAME}" -s /bin/sh -c '
        set -eu
        cd "'"$DOTFILES_MOUNT_DIR"'"
        tar \
            --exclude=.container-cache \
            --exclude=.container-local \
            --exclude=.initial-cache \
            --exclude=".container-env.*" \
            --exclude=".container-init.*" \
            --exclude=.paul-env \
            --exclude=.paul-envs \
            -cf - . | tar -C "$HOME" --dereference -xf -
    '
}

apply_git_config() {
    su "${CONTAINER_USERNAME}" -s /bin/sh -c '
        set -eu
        git config --global merge.conflictstyle zdiff3
        if command -v delta >/dev/null 2>&1; then
            git config --global core.pager delta
            git config --global interactive.diffFilter "delta --color-only"
            git config --global delta.navigate true
            git config --global merge.conflictstyle diff3
            git config --global diff.colorMoved default
        fi
        if [ -n "${GIT_AUTHOR_NAME:-}" ]; then
            git config --global user.name "${GIT_AUTHOR_NAME}"
            if command -v jj >/dev/null 2>&1; then
                jj config set --user user.name "${GIT_AUTHOR_NAME}"
            fi
        fi
        if [ -n "${GIT_AUTHOR_EMAIL:-}" ]; then
            git config --global user.email "${GIT_AUTHOR_EMAIL}"
            if command -v jj >/dev/null 2>&1; then
                jj config set --user user.email "${GIT_AUTHOR_EMAIL}"
            fi
        fi
    '
}

# Initialize shared cache (only if not already initialized by another container)
if [ ! -f "$CACHE_MARKER" ]; then
    echo "Initializing shared cache..."
    mkdir -p "$CONTAINER_CACHE_DIR"
    cp -a "$INITIAL_CACHE_DIR/." "$CONTAINER_CACHE_DIR/" 2>/dev/null || true
    touch "$CACHE_MARKER"
fi
chown -R "${CONTAINER_USERNAME}:${CONTAINER_USERNAME}" "$CONTAINER_CACHE_DIR" 2>/dev/null || true

# Local state starts empty; only symlinks from $HOME into it need a target
for link in "${HOME_DIR}/.claude" "${HOME_DIR}/.codex" "${HOME_DIR}/.pi/agent"; do
    if [ -L "$link" ]; then
        mkdir -p "$(readlink "$link")"
    fi
done
chown -R "${CONTAINER_USERNAME}:${CONTAINER_USERNAME}" "$CONTAINER_LOCAL_DIR" 2>/dev/null || true

sync_dotfiles
write_shell_files
ensure_managed_blocks "${HOME_DIR}/.bashrc" "bash"
ensure_managed_blocks "${HOME_DIR}/.bash_profile" "bash"
ensure_managed_blocks "${HOME_DIR}/.zshrc" "zsh"
ensure_managed_blocks "${HOME_DIR}/.zprofile" "zsh"
ensure_managed_blocks "${HOME_DIR}/.config/fish/config.fish" "fish"
chown "${CONTAINER_USERNAME}:${CONTAINER_USERNAME}" \
    "${HOME_DIR}/.bashrc" \
    "${HOME_DIR}/.bash_profile" \
    "${HOME_DIR}/.zshrc" \
    "${HOME_DIR}/.zprofile" \
    "${HOME_DIR}/.config/fish/config.fish"
apply_git_config

# SSH daemon setup
if [[ -d /var/run/sshd ]] && ! pgrep -x sshd >/dev/null; then
    /usr/sbin/sshd -D &
    if [[ -t 0 ]] && [[ $# -eq 0 ]]; then
        IP=$(hostname -I | awk "{print \$1}")
        echo "NOTE: Listening for ssh connections at ${CONTAINER_USERNAME}@${IP}:22"
    fi
fi

# Execute command or start shell
if [[ $# -eq 0 ]]; then
    exec su "${CONTAINER_USERNAME}" -s "${USER_SHELL}"
else
    case "$USER_SHELL" in
        *fish)
            exec su "${CONTAINER_USERNAME}" -s "${USER_SHELL}" -c 'source $HOME/.container-env.fish; source $HOME/.container-init.fish; exec $argv[1] $argv[2..]' -- "$@"
            ;;
        *zsh)
            exec su "${CONTAINER_USERNAME}" -s "${USER_SHELL}" -c 'source $HOME/.container-env.zsh; source $HOME/.container-init.zsh; exec "$0" "$@"' -- "$@"
            ;;
        *)
            exec su "${CONTAINER_USERNAME}" -s "${USER_SHELL}" -c 'source $HOME/.container-env.bash; source $HOME/.container-init.bash; exec "$0" "$@"' -- "$@"
            ;;
    esac
fi
