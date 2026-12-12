# vscode-updater

[![Go Version](https://img.shields.io/github/go-mod/go-version/mzeahmed/vscode-updater)](go.mod)
[![License](https://img.shields.io/github/license/mzeahmed/vscode-updater)](LICENSE)
[![Last commit](https://img.shields.io/github/last-commit/mzeahmed/vscode-updater)](https://github.com/mzeahmed/vscode-updater/commits/main)
[![Go Report Card](https://goreportcard.com/badge/github.com/mzeahmed/vscode-updater)](https://goreportcard.com/report/github.com/mzeahmed/vscode-updater)
![Platform](https://img.shields.io/badge/platform-linux-informational)

Installe ou met à jour Visual Studio Code sur Linux depuis les paquets officiels de Microsoft. Binaire Go unique ; seul le gestionnaire de paquets du système (`apt-get` ou `rpm`) est utilisé. `make` n'est utile que pour compiler.

## Installation

### Avec curl (recommandé)

```bash
curl -fsSL https://raw.githubusercontent.com/mzeahmed/vscode-updater/main/install.sh | sh
```

Télécharge la dernière release pour votre architecture, vérifie son checksum et installe le binaire dans `/usr/local/bin` (sudo si nécessaire). Pour une version précise ou un autre dossier :

```bash
curl -fsSL https://raw.githubusercontent.com/mzeahmed/vscode-updater/main/install.sh | VERSION=v1.0.0 BINDIR=~/.local/bin sh
```

### Depuis les sources

```bash
git clone https://github.com/mzeahmed/vscode-updater.git
cd vscode-updater
make install
```

Le binaire est compilé puis copié dans `/usr/local/bin` (sudo requis).

### Avec `go install`

```bash
go install github.com/mzeahmed/vscode-updater@latest
```

Le binaire est placé dans `$(go env GOPATH)/bin` (pensez à l'ajouter au `PATH`).

## Utilisation

```bash
vscode-updater            # installe la dernière version stable
vscode-updater 1.147.0    # installe une version précise
vscode-updater --check    # vérifie si une mise à jour est disponible
vscode-updater --force    # réinstalle même si la version est déjà présente
vscode-updater --version  # version de l'outil
```

Si l'outil n'est pas lancé en root, il se relance automatiquement avec `sudo`.

## Ce que fait l'outil

- Détecte le format de paquet (deb ou rpm), l'architecture (x64, arm64, armhf) et la dernière version stable si aucune n'est donnée
- Télécharge le paquet et vérifie son SHA-256, fourni par l'API de mise à jour de VS Code
- L'installe avec `apt-get` (deb) ou `rpm` ; une version antérieure peut être demandée explicitement
- Nettoie les fichiers temporaires

Les installations snap, flatpak et les archives `tar.gz` ne sont pas gérées : l'outil ne regarde que le paquet `code`, et installerait une seconde copie à côté. VS Code Insiders n'est pas géré non plus.

## Release

Pousser un tag `vX.Y.Z` déclenche le workflow GitHub Actions `Release` : GoReleaser compile les binaires Linux (amd64, arm64, armv7), génère `checksums.txt` et le changelog, puis publie la GitHub Release.

```bash
git tag v1.0.0
git push origin v1.0.0
```

Un workflow `CI` (format, vet, tests, build) tourne sur chaque push vers `main` et sur chaque pull request.

## Développement

Un `Makefile` regroupe les commandes utiles (`make help` pour la liste) :

| Commande | Action |
|---|---|
| `make build` | Compile le binaire `./vscode-updater` |
| `make install` | Compile, installe dans `/usr/local/bin` (sudo, `BINDIR=` pour changer) puis retire le binaire local |
| `make uninstall` | Supprime le binaire de `/usr/local/bin` |
| `make run ARGS="--check"` | Compile puis lance avec des arguments |
| `make check` | Vérifie si une mise à jour de VS Code existe |
| `make fmt` / `make vet` / `make test` | Format, analyse statique, tests |
| `make clean` | Supprime le binaire compilé |

La version embarquée vient de `git describe` (surchargeable : `make build VERSION=1.0.0`).
