# Changelog

Toutes les modifications notables de ce projet sont documentées ici.
Le format suit [Keep a Changelog](https://keepachangelog.com/fr/1.1.0/) et le projet adhère au [versionnement sémantique](https://semver.org/lang/fr/).

## [Unreleased]

### Supprimé
- Script `install.sh` et l'installation avec `curl`. Installer depuis les sources (`make install`) ou avec `go install`.

## [1.0.0] - 2026-12-12

### Ajouté
- Installation et mise à jour de Visual Studio Code (stable) sur Linux via les paquets officiels deb et rpm.
- Vérification du SHA-256 du paquet.
- Relance automatique avec `sudo` si l'outil n'est pas lancé en root.
- Options `--check`, `--force` et `--version`, installation d'une version précise.
- `Makefile` avec messages en couleur, script `install.sh`, workflows GitHub Actions (CI et Release avec GoReleaser).

[Unreleased]: https://github.com/mzeahmed/vscode-updater/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/mzeahmed/vscode-updater/releases/tag/v1.0.0
