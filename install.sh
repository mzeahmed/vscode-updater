#!/bin/sh
# Installe la dernière release de vscode-updater dans /usr/local/bin.
#   curl -fsSL https://raw.githubusercontent.com/mzeahmed/vscode-updater/main/install.sh | sh
# Variables : BINDIR (défaut /usr/local/bin), VERSION (défaut : dernière release, ex. v1.0.0)
set -eu

REPO="mzeahmed/vscode-updater"
BINDIR="${BINDIR:-/usr/local/bin}"

[ "$(uname -s)" = "Linux" ] || { echo "Erreur : seul Linux est supporté." >&2; exit 1; }

case "$(uname -m)" in
  x86_64 | amd64) ARCH="x86_64" ;;
  aarch64 | arm64) ARCH="arm64" ;;
  armv7l | armv7) ARCH="armv7" ;;
  *) echo "Erreur : architecture non supportée : $(uname -m)" >&2; exit 1 ;;
esac

ARCHIVE="vscode-updater_Linux_${ARCH}.tar.gz"
if [ -n "${VERSION:-}" ]; then
  BASE="https://github.com/${REPO}/releases/download/${VERSION}"
else
  BASE="https://github.com/${REPO}/releases/latest/download"
fi

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

echo "Téléchargement de ${ARCHIVE}..."
curl -fsSL "${BASE}/${ARCHIVE}" -o "${TMP}/${ARCHIVE}"
curl -fsSL "${BASE}/checksums.txt" -o "${TMP}/checksums.txt"

echo "Vérification du checksum..."
(cd "$TMP" && grep " ${ARCHIVE}\$" checksums.txt | sha256sum -c -)

tar -xzf "${TMP}/${ARCHIVE}" -C "$TMP" vscode-updater

SUDO=""
[ -w "$BINDIR" ] || SUDO="sudo"
$SUDO install -m 755 "${TMP}/vscode-updater" "${BINDIR}/vscode-updater"

echo "vscode-updater installé dans ${BINDIR}/vscode-updater"
"${BINDIR}/vscode-updater" --version
