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

export GO_TARGET_MODULE = $(CURDIR)/examples

example/tun: export PROJECT_NAME=tun
example/tun: export GO_TARGET=./tun
example/tun: go/build/current

example/client/bind: export PROJECT_NAME=cl-bind
example/client/bind: export GO_TARGET=./request_bind
example/client/bind: go/build/current

example/ifaces: export PROJECT_NAME=ifaces
example/ifaces: export GO_TARGET=./ifaces
example/ifaces: go/build/current

example/server: export PROJECT_NAME=server
example/server: export GO_TARGET=./server
example/server: go/build/current

example/firewall-tun: export PROJECT_NAME=firewall-tun
example/firewall-tun: export GO_TARGET=./firewall_tun
example/firewall-tun: go/build/current

example/net-pkg: export PROJECT_NAME=net-pkg
example/net-pkg: export GO_TARGET=./net_pkg
example/net-pkg: go/build/current

example/ranges: export PROJECT_NAME=net-pkg
example/ranges: export GO_TARGET=./net_pkg
example/ranges: go/build/current

.PHONY: repo/upgrade/makefile-go \
	lint \
	lint/fix \
	test \
	example/tun \
	example/client/bind \
	example/ifaces \
	example/server \
	example/firewall-tun \
	license
