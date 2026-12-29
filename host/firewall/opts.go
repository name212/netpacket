// Copyright 2026
// license that can be found in the LICENSE file.

package firewall

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// Default file permissions used when creating persistent nftables directories and files.
const (
	DefaultPersistDirMode  = os.FileMode(0o750)
	DefaultPersistFileMode = os.FileMode(0o640)
)

// Structured log attribute keys emitted by the firewall package when a logger is configured.
const (
	LogAttrNetpacket         = "netpacket"
	LogAttrNetpacketFirewall = "netpacket_firewall"
)

// FirewallOpts configures runtime and persistent nftables [Firewall] instances.
type FirewallOpts struct {
	// TableName overrides the nftables inet table name (defaults to [DefaultTableName] = "netpacket").
	TableName string
	// NFTBin overrides the path or binary name of the nftables CLI tool (defaults to [DefaultNFTBin] = "nft").
	NFTBin string
	// AutoIncludeConfPath specifies an optional main nftables config file (such as "/etc/nftables.conf")
	// into which an `include` directive for the persistent directory will be inserted if absent.
	// Disabled by default (empty string).
	AutoIncludeConfPath string
	// DirMode overrides the directory permission mode used by persistent firewall storage (defaults to 0750).
	DirMode os.FileMode
	// FileMode overrides the file permission mode used for generated .nft files (defaults to 0640).
	FileMode os.FileMode
	// Logger sets an optional structured logger; when non-nil, a derived logger with
	// `netpacket=true` and `netpacket_firewall=true` attributes is attached.
	Logger *slog.Logger
}

// FirewallOpt mutates [FirewallOpts].
type FirewallOpt func(*FirewallOpts)

// NewFirewallOpts builds [FirewallOpts] with functional options applied.
func NewFirewallOpts(opts ...FirewallOpt) *FirewallOpts {
	o := &FirewallOpts{}
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}

	return o
}

// WithTableName overrides the nftables inet table name (default "netpacket").
func WithTableName(name string) FirewallOpt {
	return func(o *FirewallOpts) {
		o.TableName = name
	}
}

// WithNFTBin overrides the nft binary path or executable name (default "nft").
func WithNFTBin(bin string) FirewallOpt {
	return func(o *FirewallOpts) {
		o.NFTBin = bin
	}
}

// WithAutoIncludeInConf enables automatic insertion of an `include` directive for the persistent
// rules directory into confPath (for example, "/etc/nftables.conf") when using [NewPersistentFirewall].
// Disabled by default.
func WithAutoIncludeInConf(confPath string) FirewallOpt {
	return func(o *FirewallOpts) {
		o.AutoIncludeConfPath = confPath
	}
}

// WithPersistModes overrides the filesystem permission modes for persistent directories and .nft files.
func WithPersistModes(dirMode, fileMode os.FileMode) FirewallOpt {
	return func(o *FirewallOpts) {
		o.DirMode = dirMode
		o.FileMode = fileMode
	}
}

// WithLogger attaches an optional [*slog.Logger] to the firewall instance.
// When logger is non-nil, a derived logger enriched with `netpacket=true` and `netpacket_firewall=true` is used.
func WithLogger(logger *slog.Logger) FirewallOpt {
	return func(o *FirewallOpts) {
		if logger != nil {
			o.Logger = logger
		}
	}
}

type normalizedFirewallOpts struct {
	tableName           string
	nftBin              string
	persistDir          string
	autoIncludeConfPath string
	dirMode             os.FileMode
	fileMode            os.FileMode
	logger              *slog.Logger
}

func normalizeOpts(persistDir string, opts []FirewallOpt) (*normalizedFirewallOpts, error) {
	raw := NewFirewallOpts(opts...)

	tableName := raw.TableName
	if tableName == "" {
		tableName = DefaultTableName
	}

	if err := validateIdentifier("table name", tableName); err != nil {
		return nil, err
	}

	nftBin := raw.NFTBin
	if nftBin == "" {
		nftBin = DefaultNFTBin
	}

	if strings.ContainsAny(nftBin, "\x00\r\n") {
		return nil, fmt.Errorf("%w: invalid nft binary path '%s'", ErrInvalidConfig, nftBin)
	}

	dirMode := raw.DirMode
	if dirMode == 0 {
		dirMode = DefaultPersistDirMode
	}

	fileMode := raw.FileMode
	if fileMode == 0 {
		fileMode = DefaultPersistFileMode
	}

	var cleanedPersistDir string
	if persistDir != "" {
		cleanedPersistDir = filepath.Clean(persistDir)
		if cleanedPersistDir == "." || cleanedPersistDir == "/" {
			return nil, fmt.Errorf("%w: unsafe persist directory '%s'", ErrInvalidConfig, persistDir)
		}
		if strings.ContainsAny(cleanedPersistDir, "\"\n\r\x00") {
			return nil, fmt.Errorf("%w: persist directory '%s' contains invalid characters", ErrInvalidConfig, persistDir)
		}
	}

	var cleanedIncludePath string
	if raw.AutoIncludeConfPath != "" {
		cleanedIncludePath = filepath.Clean(raw.AutoIncludeConfPath)
		if cleanedIncludePath == "." || cleanedIncludePath == "/" {
			return nil, fmt.Errorf("%w: invalid auto-include config path '%s'", ErrInvalidConfig, raw.AutoIncludeConfPath)
		}
	}

	var derivedLogger *slog.Logger
	if raw.Logger != nil {
		derivedLogger = slog.New(raw.Logger.Handler()).With(
			slog.Bool(LogAttrNetpacket, true),
			slog.Bool(LogAttrNetpacketFirewall, true),
		)
	}

	return &normalizedFirewallOpts{
		tableName:           tableName,
		nftBin:              nftBin,
		persistDir:          cleanedPersistDir,
		autoIncludeConfPath: cleanedIncludePath,
		dirMode:             dirMode,
		fileMode:            fileMode,
		logger:              derivedLogger,
	}, nil
}
