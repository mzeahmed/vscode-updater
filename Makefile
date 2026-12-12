# Configuration des couleurs
GREEN    := \033[0;32m
YELLOW   := \033[0;33m
NO_COLOR := \033[0m

BINARY  := vscode-updater
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
GO      ?= $(shell command -v go 2>/dev/null || echo /usr/local/go/bin/go)
BINDIR  ?= /usr/local/bin

.DEFAULT_GOAL := help
.PHONY: help build install uninstall run check fmt vet test clean

help: ## Affiche cette aide
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

build: ## Compile le binaire dans ./vscode-updater
	@printf "$(YELLOW)Compilation de $(BINARY) $(VERSION)...$(NO_COLOR)\n"
	@$(GO) build -ldflags "$(LDFLAGS)" -o $(BINARY) .
	@printf "$(GREEN)Binaire compilé : ./$(BINARY)$(NO_COLOR)\n"

install: build ## Compile, installe dans /usr/local/bin (sudo) et retire le binaire local
	@printf "$(YELLOW)Installation dans $(BINDIR) (sudo)...$(NO_COLOR)\n"
	@sudo install -m 755 $(BINARY) $(BINDIR)/$(BINARY)
	@rm -f $(BINARY)
	@printf "$(GREEN)$(BINARY) installé dans $(BINDIR)$(NO_COLOR)\n"

uninstall: ## Supprime le binaire de /usr/local/bin (sudo)
	@printf "$(YELLOW)Suppression de $(BINDIR)/$(BINARY) (sudo)...$(NO_COLOR)\n"
	@sudo rm -f $(BINDIR)/$(BINARY)
	@printf "$(GREEN)$(BINARY) désinstallé$(NO_COLOR)\n"

run: build ## Compile puis lance (ex: make run ARGS="--check")
	@printf "$(YELLOW)Lancement de $(BINARY) %s...$(NO_COLOR)\n" '$(ARGS)'
	@./$(BINARY) $(ARGS)

check: build ## Vérifie si une mise à jour de VS Code existe
	@printf "$(YELLOW)Recherche d'une mise à jour de VS Code...$(NO_COLOR)\n"
	@./$(BINARY) --check

fmt: ## Formate le code
	@printf "$(YELLOW)Formatage du code...$(NO_COLOR)\n"
	@$(GO) fmt ./...
	@printf "$(GREEN)Code formaté$(NO_COLOR)\n"

vet: ## Analyse statique
	@printf "$(YELLOW)Analyse statique...$(NO_COLOR)\n"
	@$(GO) vet ./...
	@printf "$(GREEN)Analyse terminée$(NO_COLOR)\n"

test: ## Lance les tests
	@printf "$(YELLOW)Lancement des tests...$(NO_COLOR)\n"
	@$(GO) test ./...
	@printf "$(GREEN)Tests réussis$(NO_COLOR)\n"

clean: ## Supprime le binaire compilé
	@printf "$(YELLOW)Suppression du binaire compilé...$(NO_COLOR)\n"
	@rm -f $(BINARY)
	@printf "$(GREEN)Nettoyage terminé$(NO_COLOR)\n"
