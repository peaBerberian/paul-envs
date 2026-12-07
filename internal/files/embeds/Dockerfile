# Dockerfile - Version: 2.3.0
# ===========================
#
# This "Dockerfile" sets a basic Ubuntu LTS environment with a shell, the wanted
# node.js version and some CLI tools installed and configured depending on your
# environment variables.
#
# It sets most cache directories (e.g. `yarn`, `npm` caches) to a new
# `$HOME/.container-cache` directory and tools' user data (e.g. shell history
# neovim plugins, tools database etc.) to a `$HOME/.container-local` directory.
# It does both to simplify the possibility of persisting those two, but it
# doesn't persist them by itself (this is configured in each project's
# runtime configuration). Tools installed here stay outside of those two
# directories, so a rebuild updates them. Dotfiles and shell integration are
# also managed at container start from the runtime configuration.

FROM ubuntu:24.04 AS ubuntu-base

LABEL paulenv=true

# Configurable user settings
ARG HOST_UID=1000
ARG HOST_GID=1000
ARG USERNAME=dev
ARG USER_SHELL=bash

# Install base packages
RUN apt-get update && apt-get install -y \
  build-essential \
  git \
  curl \
  unzip \
  ripgrep \
  && rm -rf /var/lib/apt/lists/*

# Install optional shells
RUN if [ "$USER_SHELL" = "fish" ]; then \
    apt-get update && apt-get install -y fish && rm -rf /var/lib/apt/lists/* && \
    mkdir -p /home/${USERNAME}/.config/fish; \
  elif [ "$USER_SHELL" = "zsh" ]; then \
    apt-get update && apt-get install -y zsh && rm -rf /var/lib/apt/lists/*; \
  fi

# Create user
RUN if id -u ubuntu >/dev/null 2>&1; then userdel -r ubuntu; fi && \
  groupadd -g ${HOST_GID} ${USERNAME} && \
  useradd -u ${HOST_UID} -g ${HOST_GID} -m -s /usr/bin/${USER_SHELL} ${USERNAME} && \
  chown -R ${USERNAME}:${USERNAME} /home/${USERNAME}

USER ${USERNAME}

ENV USERNAME=${USERNAME}
ENV SHELL=/usr/bin/${USER_SHELL}

# Set-up persisted directories
RUN mkdir -p /home/${USERNAME}/.container-cache && \
    mkdir -p /home/${USERNAME}/.container-local

# Set various persistent caches locations through env
ENV XDG_CACHE_HOME=/home/${USERNAME}/.container-cache/cache \
    XDG_STATE_HOME=/home/${USERNAME}/.container-local/state \
    XDG_DATA_HOME=/home/${USERNAME}/.container-local/data

#############################################
FROM ubuntu-base AS ubuntu-tools

ARG HOST_UID=1000
ARG HOST_GID=1000
ARG USERNAME=dev
ARG USER_SHELL=bash

# Configurable tool installation
ARG INSTALL_NEOVIM=false
ARG INSTALL_STARSHIP=false
ARG INSTALL_OH_MY_POSH=false
ARG INSTALL_ATUIN=false
ARG INSTALL_MISE=false
ARG INSTALL_ZELLIJ=false
ARG INSTALL_JUJUTSU=false
ARG INSTALL_DELTA=false
ARG INSTALL_OPEN_CODE=false
ARG INSTALL_CLAUDE_CODE=false
ARG INSTALL_CODEX=false
ARG INSTALL_PI=false
ARG INSTALL_FIREFOX=false
ARG INSTALL_NODE=none
ARG INSTALL_RUST=none
ARG INSTALL_PYTHON=none
ARG INSTALL_GO=none
ARG ENABLE_WASM=false
ARG ENABLE_SUDO=false

# Tool-specific envs are exported by the RUN installing the tool, then by the
# entrypoint's shell overrides at run-time.
# TODO: zoxide is not installed by this Dockerfile, decide where its env belongs.
ENV _ZO_DATA_DIR=/home/${USERNAME}/.container-local/zoxide

USER root

# Install sudo and configure it (optional)
RUN if [ "$ENABLE_SUDO" = "true" ]; then \
    apt-get update && apt-get install -y sudo && rm -rf /var/lib/apt/lists/* && \
    usermod -aG sudo ${USERNAME} && \
    echo "${USERNAME}:dev" | chpasswd; \
  fi

# Install Firefox (optional, headless for testing)
RUN if [ "$INSTALL_FIREFOX" = "true" ]; then \
    retry_apt_update() { \
      for i in 1 2 3 4 5; do \
        apt-get update && return 0; \
        rm -rf /var/lib/apt/lists/*; \
        sleep 15; \
      done; \
      return 1; \
    }; \
    retry_apt_update && apt-get install -y \
      software-properties-common \
    && add-apt-repository -y ppa:mozillateam/ppa \
    && echo 'Package: *' > /etc/apt/preferences.d/mozilla-firefox \
    && echo 'Pin: release o=LP-PPA-mozillateam' >> /etc/apt/preferences.d/mozilla-firefox \
    && echo 'Pin-Priority: 1001' >> /etc/apt/preferences.d/mozilla-firefox \
    && retry_apt_update \
    && apt-get install -y firefox \
    && rm -rf /var/lib/apt/lists/*; \
  fi

# Install Neovim (optional)
RUN if [ "$INSTALL_NEOVIM" = "true" ]; then \
    ARCH=$(uname -m) && \
    if [ "$ARCH" = "x86_64" ]; then \
        NVIM_ARCH="linux-x86_64"; \
    elif [ "$ARCH" = "aarch64" ]; then \
        NVIM_ARCH="linux-arm64"; \
    else \
        echo "Unsupported architecture: $ARCH" && exit 1; \
    fi; \
    curl -LO https://github.com/neovim/neovim/releases/latest/download/nvim-${NVIM_ARCH}.tar.gz; \
    tar -C /opt -xzf nvim-${NVIM_ARCH}.tar.gz; \
    rm nvim-${NVIM_ARCH}.tar.gz; \
    ln -s /opt/nvim-${NVIM_ARCH}/bin/nvim /usr/local/bin/nvim; \
  fi

# Install Zellij (optional)
RUN if [ "$INSTALL_ZELLIJ" = "true" ]; then \
    ARCH=$(uname -m) && \
    if [ "$ARCH" = "x86_64" ]; then \
        ZELLIJ_ARCH="x86_64-unknown-linux-musl"; \
    elif [ "$ARCH" = "aarch64" ]; then \
        ZELLIJ_ARCH="aarch64-unknown-linux-musl"; \
    else \
        echo "Unsupported architecture: $ARCH" && exit 1; \
    fi && \
    curl -LO https://github.com/zellij-org/zellij/releases/latest/download/zellij-${ZELLIJ_ARCH}.tar.gz && \
    tar -C /opt -xzf zellij-${ZELLIJ_ARCH}.tar.gz && \
    rm zellij-${ZELLIJ_ARCH}.tar.gz && \
    ln -s /opt/zellij /usr/local/bin/zellij; \
  fi

# Install Starship (optional)
RUN if [ "$INSTALL_STARSHIP" = "true" ]; then \
    export STARSHIP_CACHE=/home/${USERNAME}/.container-local/starship && \
    curl -sS https://starship.rs/install.sh | sh -s -- -y; \
  fi

# Install Oh My Posh (optional)
RUN if [ "$INSTALL_OH_MY_POSH" = "true" ]; then \
    curl -s https://ohmyposh.dev/install.sh | bash -s -- -d /usr/local/bin; \
  fi

# Install Jujutsu (optional)
RUN if [ "$INSTALL_JUJUTSU" = "true" ]; then \
    ARCH=$(uname -m) && \
    if [ "$ARCH" = "x86_64" ]; then \
        JJ_ARCH="x86_64-unknown-linux-musl"; \
    elif [ "$ARCH" = "aarch64" ]; then \
        JJ_ARCH="aarch64-unknown-linux-musl"; \
    else \
        echo "Unsupported architecture: $ARCH" && exit 1; \
    fi && \
    JJ_VERSION=$(curl -s https://api.github.com/repos/jj-vcs/jj/releases/latest | grep -o '"tag_name": *"[^"]*"' | sed 's/"tag_name": *"//;s/"//') && \
    curl -L "https://github.com/jj-vcs/jj/releases/download/${JJ_VERSION}/jj-${JJ_VERSION}-${JJ_ARCH}.tar.gz" -o jj.tar.gz && \
    tar -xzf jj.tar.gz && \
    mv jj /usr/local/bin/ && \
    chmod +x /usr/local/bin/jj && \
    rm jj.tar.gz; \
  fi

# Install Delta (optional)
RUN if [ "$INSTALL_DELTA" = "true" ]; then \
    ARCH=$(uname -m) && \
    if [ "$ARCH" = "x86_64" ]; then \
        DELTA_ARCH="x86_64-unknown-linux-musl"; \
    elif [ "$ARCH" = "aarch64" ]; then \
        DELTA_ARCH="aarch64-unknown-linux-gnu"; \
    else \
        echo "Unsupported architecture: $ARCH" && exit 1; \
    fi && \
    DELTA_VERSION=$(curl -s https://api.github.com/repos/dandavison/delta/releases/latest | grep -o '"tag_name": *"[^"]*"' | sed 's/"tag_name": *"//;s/"//') && \
    curl -L "https://github.com/dandavison/delta/releases/download/${DELTA_VERSION}/delta-${DELTA_VERSION}-${DELTA_ARCH}.tar.gz" -o delta.tar.gz && \
    tar -xzf delta.tar.gz && \
    mv delta-${DELTA_VERSION}-${DELTA_ARCH}/delta /usr/local/bin/ && \
    chmod +x /usr/local/bin/delta && \
    rm -rf delta.tar.gz delta-${DELTA_VERSION}-${DELTA_ARCH}; \
  fi

# Install Binaryen (optional)
RUN if [ "$ENABLE_WASM" = "true" ]; then \
    ARCH=$(uname -m) && \
    if [ "$ARCH" = "x86_64" ]; then \
        BINARYEN_ARCH="x86_64-linux"; \
    elif [ "$ARCH" = "aarch64" ]; then \
        BINARYEN_ARCH="aarch64-linux"; \
    else \
        echo "Unsupported architecture: $ARCH" && exit 1; \
    fi && \
    BINARYEN_VERSION=$(curl -s https://api.github.com/repos/WebAssembly/binaryen/releases/latest | grep -o '"tag_name": *"[^"]*"' | sed 's/"tag_name": *"//;s/"//') && \
    curl -L "https://github.com/WebAssembly/binaryen/releases/download/${BINARYEN_VERSION}/binaryen-${BINARYEN_VERSION}-${BINARYEN_ARCH}.tar.gz" -o binaryen.tar.gz && \
    tar -xzf binaryen.tar.gz && \
    mv binaryen-${BINARYEN_VERSION} /opt/binaryen && \
    ln -s /opt/binaryen/bin/* /usr/local/bin/ && \
    rm binaryen.tar.gz; \
  fi

USER ${USERNAME}

# Install opencode (optional)
RUN if [ "$INSTALL_OPEN_CODE" = "true" ]; then \
    curl -fsSL https://opencode.ai/install | bash; \
    true; \
  fi

# Install Claude Code (optional)
RUN if [ "$INSTALL_CLAUDE_CODE" = "true" ]; then \
    mkdir -p $XDG_STATE_HOME/claude && \
    ln -sfn $XDG_STATE_HOME/claude ~/.claude && \
    curl -fsSL https://claude.ai/install.sh | XDG_DATA_HOME=/home/${USERNAME}/.local/share bash; \
  fi

# Install OpenAI Codex (optional)
RUN if [ "$INSTALL_CODEX" = "true" ]; then \
    mkdir -p $XDG_STATE_HOME/codex && \
    ln -sfn $XDG_STATE_HOME/codex ~/.codex && \
    export CODEX_HOME=/home/${USERNAME}/.local/share/codex-cli && \
    curl -fsSL https://chatgpt.com/codex/install.sh | sh; \
  fi

RUN if [ "$INSTALL_ATUIN" = "true" ]; then \
    export ATUIN_DB_PATH=/home/${USERNAME}/.container-local/atuin/history.db && \
    curl --proto '=https' --tlsv1.2 -LsSf https://setup.atuin.sh | sh -s -- --non-interactive; \
  fi

# Install `mise` + languages (optional)
# Its installs stay in the image so a rebuild updates them.
RUN if [ "$INSTALL_MISE" = "true" ]; then \
    export MISE_DATA_DIR=/home/${USERNAME}/.local/share/mise && \
    curl -fsSL https://mise.run | sh && \
    export PATH="/home/${USERNAME}/.local/bin:$PATH"; \
    if [ -n "$INSTALL_NODE" ] && [ "$INSTALL_NODE" != "none" ]; then \
      mise install node@${INSTALL_NODE} && mise use -g node@${INSTALL_NODE}; \
    fi; \
    if [ -n "$INSTALL_RUST" ] && [ "$INSTALL_RUST" != "none" ]; then \
      mise install rust@${INSTALL_RUST} && mise use -g rust@${INSTALL_RUST}; \
    fi; \
    if [ -n "$INSTALL_PYTHON" ] && [ "$INSTALL_PYTHON" != "none" ]; then \
      mise install python@${INSTALL_PYTHON} && mise use -g python@${INSTALL_PYTHON}; \
    fi; \
    if [ -n "$INSTALL_GO" ] && [ "$INSTALL_GO" != "none" ]; then \
      mise install go@${INSTALL_GO} && mise use -g go@${INSTALL_GO}; \
    fi; \
  fi

USER root

# Claude Code is updated by rebuilding the image, not by itself
RUN if [ "$INSTALL_CLAUDE_CODE" = "true" ]; then \
    mkdir -p /etc/claude-code && \
    printf '{\n  "env": { "DISABLE_AUTOUPDATER": "1" }\n}\n' > /etc/claude-code/managed-settings.json; \
  fi

# If `mise` is not installed, install languages through Ubuntu's repositories
RUN if [ "$INSTALL_MISE" != "true" ]; then \
    # Just install nodejs and npm from Ubuntu's repositories
    if [ -n "$INSTALL_NODE" ] && [ "$INSTALL_NODE" != "none" ]; then \
      if [ "$INSTALL_NODE" != "latest" ]; then \
        echo "\033[1;33mWarning: Using Ubuntu's nodejs as \"INSTALL_MISE\" is not set to \"true\". NODE_VERSION=${INSTALL_NODE} ignored.\033[0m" >&2; \
      fi; \
      apt-get update && apt-get install -y \
        nodejs \
        npm \
        && rm -rf /var/lib/apt/lists/*; \
    fi; \
    if [ -n "$INSTALL_RUST" ] && [ "$INSTALL_RUST" != "none" ]; then \
      if [ "$INSTALL_RUST" != "latest" ]; then \
        echo "\033[1;33mWarning: Using Ubuntu's rust as \"INSTALL_MISE\" is not set to \"true\". RUST_VERSION=${INSTALL_RUST} ignored.\033[0m" >&2; \
      fi; \
      su - ${USERNAME} -c "curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y && \
        . /home/${USERNAME}/.cargo/env && \
        rustup default stable"; \
    fi; \
    if [ -n "$INSTALL_PYTHON" ] && [ "$INSTALL_PYTHON" != "none" ]; then \
      if [ "$INSTALL_PYTHON" != "latest" ]; then \
        echo "\033[1;33mWarning: Using Ubuntu's python as \"INSTALL_MISE\" is not set to \"true\". PYTHON_VERSION=${INSTALL_PYTHON} ignored.\033[0m" >&2; \
      fi; \
      apt-get update && apt-get install -y \
        python3 \
        python3-pip \
        python3-venv \
        && rm -rf /var/lib/apt/lists/*; \
      # Set up python3 as default python
      update-alternatives --install /usr/bin/python python /usr/bin/python3 1; \
    fi; \
    if [ -n "$INSTALL_GO" ] && [ "$INSTALL_GO" != "none" ]; then \
      if [ "$INSTALL_GO" != "latest" ]; then \
        echo "\033[1;33mWarning: Using Ubuntu's go as \"INSTALL_MISE\" is not set to \"true\". GO_VERSION=${INSTALL_GO} ignored.\033[0m" >&2; \
      fi; \
      apt-get update && apt-get install -y \
        golang-go \
        && rm -rf /var/lib/apt/lists/*; \
    fi; \
  fi

USER ${USERNAME}

# Set-up language envs
RUN export MISE_DATA_DIR=/home/${USERNAME}/.local/share/mise \
      COREPACK_HOME=/home/${USERNAME}/.container-cache/corepack; \
    if [ -n "$INSTALL_NODE" ] && [ "$INSTALL_NODE" != "none" ]; then \
      export PATH="/home/${USERNAME}/.local/bin:$PATH"; \
      if [ "$INSTALL_MISE" = "true" ]; then \
        NODE_BIN_DIR="$(dirname "$(mise which node)")" && \
        export PATH="${NODE_BIN_DIR}:$PATH"; \
      fi; \
      npm config set prefix "/home/${USERNAME}/.local" && \
      npm config set cache /home/${USERNAME}/.container-cache/.npm && \
      NODE_MAJOR="$(node -p 'process.versions.node.split(".")[0]')" && \
      if ! command -v corepack >/dev/null 2>&1; then \
        if [ "$NODE_MAJOR" -lt 18 ]; then \
          npm install -g yarn; \
        elif [ "$NODE_MAJOR" -eq 18 ]; then \
          npm install -g corepack@0.33.0; \
        elif [ "$NODE_MAJOR" -eq 25 ]; then \
          npm install -g corepack@0.34.7; \
        else \
          npm install -g corepack@latest; \
        fi; \
      fi; \
      if command -v corepack >/dev/null 2>&1; then \
        corepack enable --install-directory "/home/${USERNAME}/.local/bin" yarn; \
      fi; \
    fi; \
    if [ -n "$INSTALL_RUST" ] && [ "$INSTALL_RUST" != "none" ]; then \
      if [ "$ENABLE_WASM" = "true" ]; then \
        if [ "$INSTALL_MISE" != "true" ]; then \
          rustup target add wasm32-unknown-unknown; \
        else \
          export PATH="/home/${USERNAME}/.local/bin:$PATH" && \
          mise exec -- rustup target add wasm32-unknown-unknown; \
        fi; \
      fi; \
    fi; \
    if [ -n "$INSTALL_PYTHON" ] && [ "$INSTALL_PYTHON" != "none" ]; then \
      mkdir -p /home/${USERNAME}/.container-cache/pip; \
    fi; \
    if [ -n "$INSTALL_GO" ] && [ "$INSTALL_GO" != "none" ]; then \
      # Set up Go paths for persistence
      mkdir -p /home/${USERNAME}/.container-local/gopath /home/${USERNAME}/.container-cache/go/mod; \
    fi

# Install pi (optional). Its state (`~/.pi/agent`) goes to the persisted local
# volume.
RUN if [ "$INSTALL_PI" = "true" ]; then \
    export PATH="/home/${USERNAME}/.local/bin:$PATH" && \
    if [ "$INSTALL_MISE" = "true" ]; then \
      export MISE_DATA_DIR=/home/${USERNAME}/.local/share/mise && \
      NODE_BIN_DIR="$(dirname "$(mise which node)")" && \
      export PATH="${NODE_BIN_DIR}:$PATH"; \
    fi && \
    mkdir -p $XDG_STATE_HOME/pi /home/${USERNAME}/.pi && \
    ln -sfn $XDG_STATE_HOME/pi /home/${USERNAME}/.pi/agent && \
    npm install -g --engine-strict --ignore-scripts @earendil-works/pi-coding-agent@latest; \
  fi


#############################################
FROM ubuntu-tools AS ubuntu-projects

# Additional packages outside the core base, separated by a space.
# Have to be in Ubuntu's default repository
ARG SUPPLEMENTARY_PACKAGES=""

ARG USERNAME=dev
ARG USER_SHELL=bash
ARG ENABLE_SSH=false

USER ${USERNAME}

# Set-up projects directory
RUN mkdir -p /home/${USERNAME}/projects

WORKDIR /home/${USERNAME}/projects

USER root

# Install openssh if ssh is wanted and set it up
RUN if [ "$ENABLE_SSH" = "true" ]; then \
    apt-get update && \
    apt-get install -y openssh-server && \
    mkdir -p /var/run/sshd && \
    rm -rf /var/lib/apt/lists/* && \
    ssh-keygen -A && \
    echo "PasswordAuthentication no" >> /etc/ssh/sshd_config && \
    echo "PubkeyAuthentication yes" >> /etc/ssh/sshd_config && \
    echo "ChallengeResponseAuthentication no" >> /etc/ssh/sshd_config && \
    echo "AuthorizedKeysFile /etc/ssh/authorized_keys/%u" >> /etc/ssh/sshd_config && \
    echo "ListenAddress 0.0.0.0" >> /etc/ssh/sshd_config && \
    echo "Port 22" >> /etc/ssh/sshd_config && \
    mkdir -p /home/${USERNAME}/.ssh && \
    chmod 700 /home/${USERNAME}/.ssh && \
    chown ${USERNAME}:${USERNAME} /home/${USERNAME}/.ssh; \
  fi

# Install packages the user listed as "supplementary"
RUN if [ -n "$SUPPLEMENTARY_PACKAGES" ]; then \
    apt-get update && apt-get install -y $SUPPLEMENTARY_PACKAGES && rm -rf /var/lib/apt/lists/*; \
  fi

# Copy initial cache to another known place so it's not replaced by our volume
RUN cp -a /home/${USERNAME}/.container-cache/. /home/${USERNAME}/.initial-cache/

# ENV needed by the entrypoint
ENV INITIAL_CACHE_DIR=/home/${USERNAME}/.initial-cache
ENV CONTAINER_USERNAME=${USERNAME}
ENV USER_SHELL=${SHELL}
ENV CONTAINER_CACHE_DIR=/home/${USERNAME}/.container-cache/
ENV CONTAINER_LOCAL_DIR=/home/${USERNAME}/.container-local/

# Add entrypoint script (conditionally starts SSH, init cache etc.)
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
