#!/usr/bin/env bash
# Install awtrix CLI — downloads from GitHub releases, falls back to source build.
set -euo pipefail

DEST="$HOME/bin/awtrix"
REPO="Blueforcer/awtrix3"

mkdir -p "$HOME/bin"

# --- Try GitHub release download first ---
if command -v curl &>/dev/null || command -v wget &>/dev/null; then
  echo "Fetching latest release from github.com/$REPO ..."

  # Get latest tag from GitHub API
  LATEST=$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" 2>/dev/null \
    | grep '"tag_name"' | head -1 | sed 's/.*"tag_name": *"//;s/".*//')

  if [ -n "$LATEST" ]; then
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    ARCH=$(uname -m)
    case "$ARCH" in
      x86_64)  ARCH="amd64" ;;
      aarch64|arm64) ARCH="arm64" ;;
    esac

    TAR="awtrix_${LATEST#v}_${OS}_${ARCH}.tar.gz"
    URL="https://github.com/$REPO/releases/download/$LATEST/$TAR"

    echo "Downloading $TAR ..."
    if curl -fsSL "$URL" 2>/dev/null | tar xz -C "$HOME/bin" awtrix 2>/dev/null; then
      chmod +x "$DEST"
      echo "Installed: $DEST ($LATEST)"
      exit 0
    fi
    echo "Download failed, falling back to source build..."
  fi
fi

# --- Fallback: build from source ---
echo "Building from source..."
if ! command -v go &>/dev/null; then
  echo "Go not found. Install: https://go.dev/dl/"
  exit 1
fi

# Find the repo — check common locations
for DIR in \
  "$(dirname "$0")/../../awtrix3-cli/cli" \
  "/opt/CodeWorkspace/awtrix3-cli/cli" \
  "$HOME/src/awtrix3/cli"; do
  if [ -f "$DIR/go.mod" ]; then
    go build -o "$DEST" "$DIR"
    echo "Installed: $DEST (built from $DIR)"
    exit 0
  fi
done

echo "Could not find awtrix source. Clone https://github.com/$REPO and run:"
echo "  cd awtrix3/cli && go build -o $DEST ."
exit 1
