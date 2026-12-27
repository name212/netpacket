# Copyright 2026
# license that can be found in the LICENSE file.

include $(CURDIR)/makefile-go/include.mk.inc
include $(CURDIR)/makefile-agents/include.mk.inc

export HELP_LIBRARIES_FIRST = true

export HELP_LIBRARIES_OUT = $(CURDIR)/makefile-go

repo/upgrade/makefile-go: go/upgrade/module ## Upgrade makefile-go module to latest
repo/upgrade/ai: ai/sync ## Upgrade makefile module module to latest

lint: go/lint ## Lint

lint/fix: go/lint/fix ## Fix lint

license: go/check/license ## Check license comment added

test: go/test ## Run tests

.PHONY: repo/upgrade/makefile-go lint lint/fix test license
