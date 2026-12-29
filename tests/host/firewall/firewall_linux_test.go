// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package firewall_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/name212/netpacket/host/firewall"
)

type mockNFTEnv struct {
	binPath    string
	scriptsLog string
	listFile   string
	failFlag   string
}

func setupMockNFT(t *testing.T) *mockNFTEnv {
	t.Helper()

	dir := t.TempDir()
	binPath := filepath.Join(dir, "nft")
	scriptsLog := filepath.Join(dir, "applied.nft")
	listFile := filepath.Join(dir, "list_output.txt")
	failFlag := filepath.Join(dir, "fail_next")

	require.NoError(t, os.WriteFile(listFile, []byte(""), 0o600))

	// Mock nft binary:
	// - When invoked with "-a list table inet <table>", outputs contents of listFile (or returns error if empty).
	// - When invoked with "-f -", fails if failFlag exists; otherwise appends stdin script to scriptsLog.
	script := `#!/bin/sh
set -eu
if [ "${1:-}" = "-a" ]; then
	if [ ! -s "` + listFile + `" ]; then
		echo "Error: No such file or directory" >&2
		exit 1
	fi
	cat "` + listFile + `"
	exit 0
fi

if [ -f "` + failFlag + `" ]; then
	echo "Error: mocked nft execution failure" >&2
	exit 1
fi

if [ "${1:-}" = "-f" ] && [ "${2:-}" = "-" ]; then
	{
		echo "=== SCRIPT ==="
		cat
	} >> "` + scriptsLog + `"
	exit 0
fi

echo "unexpected args: $*" >&2
exit 2
`
	require.NoError(t, os.WriteFile(binPath, []byte(script), 0o755))

	return &mockNFTEnv{
		binPath:    binPath,
		scriptsLog: scriptsLog,
		listFile:   listFile,
		failFlag:   failFlag,
	}
}

func (m *mockNFTEnv) readAppliedScripts(t *testing.T) string {
	t.Helper()

	b, err := os.ReadFile(m.scriptsLog)
	if os.IsNotExist(err) {
		return ""
	}
	require.NoError(t, err)

	return string(b)
}

func (m *mockNFTEnv) setTableListing(t *testing.T, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(m.listFile, []byte(content), 0o600))
}

func (m *mockNFTEnv) setFailNext(t *testing.T, fail bool) {
	t.Helper()
	if fail {
		require.NoError(t, os.WriteFile(m.failFlag, []byte("1"), 0o600))
	} else {
		_ = os.Remove(m.failFlag)
	}
}

func TestRuntimeFirewallIPSetUpsertAndDelete(t *testing.T) {
	mock := setupMockNFT(t)
	ctx := context.Background()

	fw, err := firewall.NewRuntimeFirewall(
		firewall.WithNFTBin(mock.binPath),
		firewall.WithTableName("custom_tbl"),
	)
	require.NoError(t, err)

	v4Input := `
# ipv4 set for country AA
elements = {
	1.1.1.1/32,
	1.2.3.0/24, # inline comment
	1.1.1.1,    # duplicate normalized to 1.1.1.1/32
	8.8.8.8
}
`
	require.NoError(t, fw.UpsertIPSet(ctx, "country_aa_v4", firewall.IPFamilyV4, strings.NewReader(v4Input)))

	applied := mock.readAppliedScripts(t)
	require.Contains(t, applied, "table inet custom_tbl {")
	require.Contains(t, applied, "set country_aa_v4 {")
	require.Contains(t, applied, "type ipv4_addr")
	require.Contains(t, applied, "flags interval")
	require.Contains(t, applied, "flush set inet custom_tbl country_aa_v4")
	require.Contains(t, applied, "add element inet custom_tbl country_aa_v4 {")
	require.Contains(t, applied, "1.1.1.1/32,")
	require.Contains(t, applied, "1.2.3.0/24,")
	require.Contains(t, applied, "8.8.8.8/32")
	require.Equal(t, 1, strings.Count(applied, "1.1.1.1/32"))

	// IPv6 set
	v6Input := `
# ipv6 set
elements = {
	2001:db8::/32,
	2606:4700:4700::1111
}
`
	require.NoError(t, fw.UpsertIPSet(ctx, "country_aa_v6", firewall.IPFamilyV6, strings.NewReader(v6Input)))
	applied = mock.readAppliedScripts(t)
	require.Contains(t, applied, "type ipv6_addr")
	require.Contains(t, applied, "2001:db8::/32,")
	require.Contains(t, applied, "2606:4700:4700::1111/128")

	// Delete set
	require.NoError(t, fw.DeleteIPSet(ctx, "country_aa_v4"))
	applied = mock.readAppliedScripts(t)
	require.Contains(t, applied, "delete set inet custom_tbl country_aa_v4")
}

func TestIPSetParseErrors(t *testing.T) {
	mock := setupMockNFT(t)
	ctx := context.Background()

	fw, err := firewall.NewRuntimeFirewall(firewall.WithNFTBin(mock.binPath))
	require.NoError(t, err)

	cases := []struct {
		name   string
		family firewall.IPFamily
		input  string
	}{
		{
			name:   "missing elements header",
			family: firewall.IPFamilyV4,
			input:  "1.1.1.1/32\n",
		},
		{
			name:   "missing closing brace",
			family: firewall.IPFamilyV4,
			input:  "elements = {\n\t1.1.1.1/32,\n",
		},
		{
			name:   "family mismatch v6 in v4",
			family: firewall.IPFamilyV4,
			input:  "elements = { 2001:db8::/32 }",
		},
		{
			name:   "family mismatch v4 in v6",
			family: firewall.IPFamilyV6,
			input:  "elements = { 1.1.1.1/32 }",
		},
		{
			name:   "dsl injection attempt inside elements",
			family: firewall.IPFamilyV4,
			input:  "elements = { 1.1.1.1/32 }; flush ruleset; {",
		},
		{
			name:   "trailing tokens after closing brace",
			family: firewall.IPFamilyV4,
			input:  "elements = { 1.1.1.1/32 }\nflush ruleset\n",
		},
		{
			name:   "ipv4-mapped ipv6 rejected",
			family: firewall.IPFamilyV6,
			input:  "elements = { ::ffff:192.0.2.128 }",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := fw.UpsertIPSet(ctx, "test_set", tc.family, strings.NewReader(tc.input))
			require.Error(t, err)
			require.ErrorIs(t, err, firewall.ErrInvalidIPSet)
		})
	}
}

func TestRuntimeFirewallRulesLifecycle(t *testing.T) {
	mock := setupMockNFT(t)
	ctx := context.Background()

	fw, err := firewall.NewRuntimeFirewall(firewall.WithNFTBin(mock.binPath))
	require.NoError(t, err)

	// 1. Set destination mark rule (default egress -> netpacket_route_output)
	err = fw.SetDestRule(ctx, firewall.DestRule{
		Name:    "bypass_aa_v4",
		SetName: "country_aa_v4",
		Family:  firewall.IPFamilyV4,
		FWMark:  0x100,
	})
	require.NoError(t, err)

	applied := mock.readAppliedScripts(t)
	require.Contains(t, applied, `add rule inet netpacket netpacket_route_output ip daddr @country_aa_v4 meta mark set 0x100 comment "netpacket:rule:bypass_aa_v4"`)

	// 2. Simulate existing handles in kernel when updating/replacing the rule
	mock.setTableListing(t, `table inet netpacket { # handle 1
	chain netpacket_route_output { # handle 2
		type route hook output priority mangle; policy accept;
		ip daddr @country_aa_v4 meta mark set 0x100 comment "netpacket:rule:bypass_aa_v4" # handle 17
	}
}
`)

	err = fw.SetDestRule(ctx, firewall.DestRule{
		Name:      "bypass_aa_v4",
		SetName:   "country_aa_v4",
		Family:    firewall.IPFamilyV4,
		FWMark:    0x200,
		Direction: firewall.DirectionBoth,
	})
	require.NoError(t, err)

	applied = mock.readAppliedScripts(t)
	require.Contains(t, applied, "delete rule inet netpacket netpacket_route_output handle 17")
	require.Contains(t, applied, `add rule inet netpacket netpacket_route_output ip daddr @country_aa_v4 meta mark set 0x200 comment "netpacket:rule:bypass_aa_v4"`)
	require.Contains(t, applied, `add rule inet netpacket netpacket_route_prerouting ip daddr @country_aa_v4 meta mark set 0x200 comment "netpacket:rule:bypass_aa_v4"`)

	// 3. Source drop rule (default ingress -> input + prerouting)
	err = fw.SetSrcRule(ctx, firewall.SrcRule{
		Name:    "drop_src_v6",
		SetName: "bad_v6",
		Family:  firewall.IPFamilyV6,
		Action:  firewall.ActionDrop,
	})
	require.NoError(t, err)

	applied = mock.readAppliedScripts(t)
	require.Contains(t, applied, `add rule inet netpacket netpacket_filter_input ip6 saddr @bad_v6 drop comment "netpacket:rule:drop_src_v6"`)
	require.Contains(t, applied, `add rule inet netpacket netpacket_filter_prerouting ip6 saddr @bad_v6 drop comment "netpacket:rule:drop_src_v6"`)

	// 4. Delete rule by handle
	mock.setTableListing(t, `table inet netpacket {
	chain netpacket_filter_input {
		ip6 saddr @bad_v6 drop comment "netpacket:rule:drop_src_v6" # handle 31
	}
	chain netpacket_filter_prerouting {
		ip6 saddr @bad_v6 drop comment "netpacket:rule:drop_src_v6" # handle 32
	}
}
`)
	require.NoError(t, fw.DeleteRule(ctx, "drop_src_v6"))
	applied = mock.readAppliedScripts(t)
	require.Contains(t, applied, "delete rule inet netpacket netpacket_filter_input handle 31")
	require.Contains(t, applied, "delete rule inet netpacket netpacket_filter_prerouting handle 32")
}

func TestPersistentFirewallFilesAutoIncludeAndRollback(t *testing.T) {
	mock := setupMockNFT(t)
	ctx := context.Background()

	baseDir := t.TempDir()
	persistDir := filepath.Join(baseDir, "nftables.d", "netpacket")
	mainConf := filepath.Join(baseDir, "nftables.conf")
	require.NoError(t, os.WriteFile(mainConf, []byte("#!/usr/sbin/nft -f\nflush ruleset\n"), 0o640))

	fw, err := firewall.NewPersistentFirewall(
		persistDir,
		firewall.WithNFTBin(mock.binPath),
		firewall.WithAutoIncludeInConf(mainConf),
	)
	require.NoError(t, err)

	// Verify root file and auto-include in mainConf
	rootFile := filepath.Join(persistDir, "netpacket.nft")
	rootBytes, err := os.ReadFile(rootFile)
	require.NoError(t, err)
	require.Contains(t, string(rootBytes), `include "`+persistDir+`/sets/*.nft"`)
	require.Contains(t, string(rootBytes), `include "`+persistDir+`/rules/*.nft"`)

	confBytes, err := os.ReadFile(mainConf)
	require.NoError(t, err)
	require.Contains(t, string(confBytes), `include "`+rootFile+`"`)

	// Upsert persistent IPSet
	setInput := "elements = {\n\t10.10.0.0/16,\n\t192.168.1.1/32\n}\n"
	require.NoError(t, fw.UpsertIPSet(ctx, "corp_v4", firewall.IPFamilyV4, strings.NewReader(setInput)))

	setFile := filepath.Join(persistDir, "sets", "corp_v4.nft")
	setContent, err := os.ReadFile(setFile)
	require.NoError(t, err)
	require.Contains(t, string(setContent), "10.10.0.0/16,")
	require.Contains(t, string(setContent), "192.168.1.1/32")

	// Rollback check: when nft fails on update, previous file content must be restored
	mock.setFailNext(t, true)
	err = fw.UpsertIPSet(ctx, "corp_v4", firewall.IPFamilyV4, strings.NewReader("elements = { 8.8.4.4/32 }"))
	require.ErrorIs(t, err, firewall.ErrNFTCommandFailed)

	rolledBackContent, err := os.ReadFile(setFile)
	require.NoError(t, err)
	require.Equal(t, string(setContent), string(rolledBackContent))
	// Rollback check for newly created rule file when nft fails
	err = fw.SetSrcRule(ctx, firewall.SrcRule{
		Name:      "src_mark_v4",
		SetName:   "corp_v4",
		Family:    firewall.IPFamilyV4,
		Action:    firewall.ActionMark,
		FWMark:    0x55,
		Direction: firewall.DirectionEgress,
	})
	require.ErrorIs(t, err, firewall.ErrNFTCommandFailed)
	_, statErr := os.Stat(filepath.Join(persistDir, "rules", "src_mark_v4.nft"))
	require.ErrorIs(t, statErr, os.ErrNotExist)
	// Re-enable mock nft and verify persistent rule creation + deletion
	mock.setFailNext(t, false)
	require.NoError(t, fw.SetSrcRule(ctx, firewall.SrcRule{
		Name:      "src_mark_v4",
		SetName:   "corp_v4",
		Family:    firewall.IPFamilyV4,
		Action:    firewall.ActionMark,
		FWMark:    0x55,
		Direction: firewall.DirectionEgress,
	}))
	ruleFile := filepath.Join(persistDir, "rules", "src_mark_v4.nft")
	ruleContent, err := os.ReadFile(ruleFile)
	require.NoError(t, err)
	require.Contains(t, string(ruleContent), "add rule inet netpacket netpacket_route_output ip saddr @corp_v4 meta mark set 0x55 comment \"netpacket:rule:src_mark_v4\"")
	require.NoError(t, fw.DeleteRule(ctx, "src_mark_v4"))
	_, statErr = os.Stat(ruleFile)
	require.ErrorIs(t, statErr, os.ErrNotExist)
	require.NoError(t, fw.DeleteIPSet(ctx, "corp_v4"))
	_, statErr = os.Stat(setFile)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}
func TestFirewallLoggerAttributes(t *testing.T) {
	mock := setupMockNFT(t)
	ctx := context.Background()
	var logBuf bytes.Buffer
	baseLogger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	fw, err := firewall.NewRuntimeFirewall(
		firewall.WithNFTBin(mock.binPath),
		firewall.WithLogger(baseLogger),
	)
	require.NoError(t, err)
	require.NoError(t, fw.UpsertIPSet(ctx, "logged_set", firewall.IPFamilyV4, strings.NewReader("elements = { 1.1.1.1/32 }")))
	lines := strings.Split(strings.TrimSpace(logBuf.String()), "\n")
	require.NotEmpty(t, lines)
	for _, line := range lines {
		var record map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &record))
		require.Equal(t, true, record[firewall.LogAttrNetpacket])
		require.Equal(t, true, record[firewall.LogAttrNetpacketFirewall])
	}
}
