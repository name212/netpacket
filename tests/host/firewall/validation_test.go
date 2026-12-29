// Copyright 2026
// license that can be found in the LICENSE file.

package firewall_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/name212/netpacket/host/firewall"
)

func TestIPFamily(t *testing.T) {
	require.False(t, firewall.IPFamilyUnknown.IsValid())
	require.True(t, firewall.IPFamilyV4.IsValid())
	require.True(t, firewall.IPFamilyV6.IsValid())
	require.False(t, firewall.IPFamily(99).IsValid())

	require.Equal(t, "ipv4_addr", firewall.IPFamilyV4.String())
	require.Equal(t, "ipv6_addr", firewall.IPFamilyV6.String())
	require.Equal(t, "unknown", firewall.IPFamilyUnknown.String())
}

func TestDestRuleValidate(t *testing.T) {
	valid := firewall.DestRule{
		Name:      "bypass_v4",
		SetName:   "country_aa_v4",
		Family:    firewall.IPFamilyV4,
		FWMark:    0x10,
		Direction: firewall.DirectionEgress,
	}
	require.NoError(t, valid.Validate())
	require.Equal(t, firewall.DirectionEgress, valid.EffectiveDirection())

	defaultDir := valid
	defaultDir.Direction = firewall.DirectionDefault
	require.NoError(t, defaultDir.Validate())
	require.Equal(t, firewall.DirectionEgress, defaultDir.EffectiveDirection())

	cases := []struct {
		name   string
		mutate func(*firewall.DestRule)
	}{
		{
			name:   "empty rule name",
			mutate: func(r *firewall.DestRule) { r.Name = "" },
		},
		{
			name:   "injection in rule name",
			mutate: func(r *firewall.DestRule) { r.Name = "rule; flush ruleset" },
		},
		{
			name:   "rule name starts with digit",
			mutate: func(r *firewall.DestRule) { r.Name = "1rule" },
		},
		{
			name:   "empty set name",
			mutate: func(r *firewall.DestRule) { r.SetName = "" },
		},
		{
			name:   "injection in set name",
			mutate: func(r *firewall.DestRule) { r.SetName = "set\n}" },
		},
		{
			name:   "invalid family",
			mutate: func(r *firewall.DestRule) { r.Family = firewall.IPFamilyUnknown },
		},
		{
			name:   "zero fwmark",
			mutate: func(r *firewall.DestRule) { r.FWMark = 0 },
		},
		{
			name:   "invalid direction",
			mutate: func(r *firewall.DestRule) { r.Direction = firewall.Direction(99) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := valid
			tc.mutate(&r)
			err := r.Validate()
			require.Error(t, err)
			require.ErrorIs(t, err, firewall.ErrInvalidConfig)
		})
	}
}

func TestSrcRuleValidate(t *testing.T) {
	validDrop := firewall.SrcRule{
		Name:    "block_bad_src",
		SetName: "bad_ips_v4",
		Family:  firewall.IPFamilyV4,
		Action:  firewall.ActionDrop,
	}
	require.NoError(t, validDrop.Validate())
	require.Equal(t, firewall.DirectionIngress, validDrop.EffectiveDirection())

	validMark := firewall.SrcRule{
		Name:      "route_src_v6",
		SetName:   "client_v6",
		Family:    firewall.IPFamilyV6,
		Action:    firewall.ActionMark,
		FWMark:    0x20,
		Direction: firewall.DirectionBoth,
	}
	require.NoError(t, validMark.Validate())
	require.Equal(t, firewall.DirectionBoth, validMark.EffectiveDirection())

	cases := []struct {
		name   string
		mutate func(*firewall.SrcRule)
	}{
		{
			name:   "empty rule name",
			mutate: func(r *firewall.SrcRule) { r.Name = "" },
		},
		{
			name:   "invalid set name",
			mutate: func(r *firewall.SrcRule) { r.SetName = "bad set" },
		},
		{
			name:   "invalid family",
			mutate: func(r *firewall.SrcRule) { r.Family = firewall.IPFamilyUnknown },
		},
		{
			name:   "unknown action",
			mutate: func(r *firewall.SrcRule) { r.Action = firewall.ActionUnknown },
		},
		{
			name: "mark action with zero fwmark",
			mutate: func(r *firewall.SrcRule) {
				r.Action = firewall.ActionMark
				r.FWMark = 0
			},
		},
		{
			name:   "invalid direction",
			mutate: func(r *firewall.SrcRule) { r.Direction = firewall.Direction(42) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := validDrop
			tc.mutate(&r)
			err := r.Validate()
			require.Error(t, err)
			require.ErrorIs(t, err, firewall.ErrInvalidConfig)
		})
	}
}

func TestConstructorsConfigValidation(t *testing.T) {
	_, err := firewall.NewRuntimeFirewall(firewall.WithTableName("bad table!"))
	require.ErrorIs(t, err, firewall.ErrInvalidConfig)

	_, err = firewall.NewPersistentFirewall("")
	require.ErrorIs(t, err, firewall.ErrInvalidConfig)

	_, err = firewall.NewPersistentFirewall("/")
	require.ErrorIs(t, err, firewall.ErrInvalidConfig)

	_, err = firewall.NewPersistentFirewall("/tmp/fw", firewall.WithAutoIncludeInConf("/"))
	require.ErrorIs(t, err, firewall.ErrInvalidConfig)

	_, err = firewall.NewRuntimeFirewall(firewall.WithNFTBin("/nonexistent/path/to/nft-binary-xyz"))
	require.Error(t, err)
}
