#!/bin/bash

# allow specifying different destination directory
# default: /usr/local/bin for root (so it is on PATH), $HOME/.local/bin otherwise
if [ -z "${DIR:-}" ]; then
    if [ "$(id -u)" -eq 0 ]; then
        DIR=/usr/local/bin
    else
        DIR="$HOME/.local/bin"
    fi
fi

# only use sudo when the destination is not writable and sudo is available
SUDO=""
if [ "$(id -u)" -ne 0 ]; then
    TARGET="$DIR"
    while [ ! -e "$TARGET" ] && [ "$TARGET" != "/" ] && [ "$TARGET" != "." ]; do
        TARGET=$(dirname "$TARGET")
    done
    if [ ! -w "$TARGET" ]; then
        if command -v sudo >/dev/null 2>&1; then
            SUDO=sudo
        else
            echo "Cannot write to $DIR and sudo is not available. Set DIR to a writable directory." >&2
            exit 1
        fi
    fi
fi

# map different architecture variations to the available binaries
ARCH=$(uname -m)
case $ARCH in
    i386|i686) ARCH=x86 ;;
    armv6*) ARCH=armv6 ;;
    armv7*) ARCH=armv7 ;;
    aarch64*) ARCH=arm64 ;;
esac

# prepare the download URL
GITHUB_LATEST_VERSION=$(curl -L -s -H 'Accept: application/json' https://github.com/jesseduffield/lazydocker/releases/latest | sed -e 's/.*"tag_name":"\([^"]*\)".*/\1/')
GITHUB_FILE="lazydocker_${GITHUB_LATEST_VERSION//v/}_$(uname -s)_${ARCH}.tar.gz"
GITHUB_URL="https://github.com/jesseduffield/lazydocker/releases/download/${GITHUB_LATEST_VERSION}/${GITHUB_FILE}"

# install/update the local binary
curl -L -o lazydocker.tar.gz "$GITHUB_URL"
tar xzvf lazydocker.tar.gz lazydocker
$SUDO install -Dm 755 lazydocker -t "$DIR" || exit 1
rm lazydocker lazydocker.tar.gz

# tell the user if the destination is not in PATH
case ":$PATH:" in
    *":$DIR:"*) ;;
    *) echo "lazydocker was installed to $DIR, which is not in your PATH. Add it with: export PATH=\"$DIR:\$PATH\"" ;;
esac
