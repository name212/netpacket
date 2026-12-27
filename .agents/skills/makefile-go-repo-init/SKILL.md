---
name: makefile-go-repo-init
description: Initialize and scaffold a Go repository with makefile-inc/go, build targets, .golangci.yaml, .gitignore rules, and GitHub Actions workflows for PR checks and releases. Use when setting up a new Go repository or adding makefile-inc/go to an existing project.
---

# Makefile-Go Repository Initialization

Use this skill when bootstrapping a new Go repository or integrating **[makefile-inc/go](https://github.com)** into an existing one.

## Step 1: Install `makefile-inc/go`

1. Fetch the latest installation instructions from `https://raw.githubusercontent.com/makefile-inc/go/refs/heads/main/README.md` (specifically the **`## Install` -> `### As submodule`** or **`### Manual`** section).
2. Prefer installing as a git submodule under `makefile-go/` (checking out the latest tag shown in `README.md` and running `git submodule update --recursive --init`), unless the user explicitly asks for a manual copy (`Install/Manual`).
3. Ensure `.gitignore` includes all required rules from both `makefile-go/.gitignore` and `makefile-go/makefile-common/.gitignore`, then verify with:
   ```bash
   make go/check/gitignore
   ```
4. If `.golangci.yaml` does not exist in the repository root, copy the starter configuration from `assets/.golangci.yaml` in this skill directory into the repository root so `make go/lint` works out of the box.

## Step 2: Scaffold Root `Makefile`

Create or update the root `Makefile` using `makefile-go/include.mk.inc`, configuring help output customization, build targets (with optional parameters commented out for easy discovery), and CI aggregation targets:

```makefile
include \$(CURDIR)/makefile-go/include.mk.inc

HELP_LIBRARIES_FIRST := true
export HELP_LIBRARIES_FIRST

HELP_LIBRARIES_OUT := \$(_INC_MK_GO_ROOT_DIR)
export HELP_LIBRARIES_OUT

# Optional build-time ldflags variables (//||-separated)
# define BUILD_VARIABLES_APP
# main.version=dev//||\
# main.commit=local
# endef

##@ <Project Name>

.PHONY: build/app ci/checks ci/build

# Build binary for current OS and architecture (use go/build/linux or go/build/all for cross-builds)
build/app: export PROJECT_NAME = <project-name>
build/app: export GO_TARGET = ./cmd/<app>
# build/app: export GO_TARGET_MODULE = <subdir>
# build/app: export GO_BUILD_TAGS = prod,minimal
# build/app: export GO_BUILD_VARIABLES = \${BUILD_VARIABLES_APP}
# build/app: export GO_BUILD_DYNAMIC = true
build/app: go/build/current ## Build <project-name> binary

# Note: If chaining multiple build targets, always invoke them via recursive \$(MAKE)
# so GNU Make does not cache go/build/current after the first target:
# build/all-apps:
# 	@\$(MAKE) build/app
# 	@\$(MAKE) build/worker

ci/checks: go/check/license go/check/gitignore go/check/no-tidy go/lint go/test/race ## Run all CI checks and race tests

ci/build: ci/checks build/app ## Run all CI checks and build application
```

Replace `<Project Name>`, `<project-name>`, and `./cmd/<app>` with the actual project values.

## Step 3: Scaffold GitHub Actions Workflows

Inspect `makefile-go/README.md` (sections **`### Test and lint`** and **`### Release`**) and create two workflow files using `name212/action-dynamic-uses` pointing to `dir:makefile-go/.github/actions/test` and `dir:makefile-go/.github/actions/release`:

1. **`.github/workflows/check_pull_request.yml`:**
   - Trigger on `pull_request` (`opened`, `synchronize`, `reopened`).
   - Run `dir:makefile-go/.github/actions/test` with `checkout_ref: ${{ github.event.pull_request.head.sha }}`.
   - Include commented-out optional inputs inside `with:` (`run_race_tests: "with_tests"`, `parallel_tests: "false"`, `tests_tags: ""`, `tests_envs: ""`).

2. **`.github/workflows/release.yml`:**
   - Trigger on `workflow_dispatch` with a required `tag` string input.
   - Grant `permissions: contents: write`.
   - Run `dir:makefile-go/.github/actions/release` with `checkout_ref: main`, `target_ref: "main"`, `project: "<project-name>"`, `build_target: "build/app"`, `run_tests: "yes"`, and `release_notes: "md_file::Changelogs/${{ inputs.tag }}.md"` (plus commented-out `prepare_artifacts`).
