#!/usr/bin/env sh
set -eu

REPO="kavishshahh/grace-git"
BIN_NAME="grace"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

need() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "Missing required command: $1" >&2
    exit 1
  }
}

need curl
need tar

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"

case "$os" in
  darwin) os="darwin" ;;
  linux) os="linux" ;;
  *)
    echo "Unsupported OS: $os" >&2
    exit 1
    ;;
esac

case "$arch" in
  x86_64|amd64) arch="amd64" ;;
  arm64|aarch64) arch="arm64" ;;
  *)
    echo "Unsupported architecture: $arch" >&2
    exit 1
    ;;
esac

if [ "${1:-}" ]; then
  tag="$1"
else
  tag="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n 1)"
fi

if [ -z "$tag" ]; then
  echo "Could not determine latest Grace release." >&2
  exit 1
fi

version="${tag#v}"
asset="${BIN_NAME}_${version}_${os}_${arch}.tar.gz"
url="https://github.com/$REPO/releases/download/$tag/$asset"
tmpdir="$(mktemp -d)"

cleanup() {
  rm -rf "$tmpdir"
}
trap cleanup EXIT INT TERM

echo "Downloading $asset..."
curl -fsSL "$url" -o "$tmpdir/$asset"
tar -xzf "$tmpdir/$asset" -C "$tmpdir"

if [ ! -w "$INSTALL_DIR" ]; then
  if [ "$INSTALL_DIR" = "/usr/local/bin" ]; then
    INSTALL_DIR="$HOME/.local/bin"
    mkdir -p "$INSTALL_DIR"
  else
    echo "Install directory is not writable: $INSTALL_DIR" >&2
    exit 1
  fi
fi

install -m 0755 "$tmpdir/$BIN_NAME" "$INSTALL_DIR/$BIN_NAME"

case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *)
    profile="$HOME/.profile"
    touch "$profile"
    if ! grep -qs "$INSTALL_DIR" "$profile"; then
      printf '\nexport PATH="$PATH:%s"\n' "$INSTALL_DIR" >> "$profile"
      echo "Added $INSTALL_DIR to PATH in $profile. Open a new terminal to use it."
    fi
    ;;
esac

echo "Grace installed at $INSTALL_DIR/$BIN_NAME"
