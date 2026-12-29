// Copyright 2026
// license that can be found in the LICENSE file.

//go:build linux

package firewall

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type nftRunner struct {
	binPath   string
	tableName string
}

func newNFTRunner(opts *normalizedFirewallOpts) (*nftRunner, error) {
	resolved, err := exec.LookPath(opts.nftBin)
	if err != nil {
		return nil, fmt.Errorf("%w '%s': %w", ErrNFTNotFound, opts.nftBin, err)
	}

	return &nftRunner{
		binPath:   resolved,
		tableName: opts.tableName,
	}, nil
}

func (r *nftRunner) applyScript(ctx context.Context, script string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	cmd := exec.CommandContext(ctx, r.binPath, "-f", "-")
	cmd.Stdin = strings.NewReader(script)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg != "" {
			return fmt.Errorf("%w: %s: %w", ErrNFTCommandFailed, errMsg, err)
		}

		return fmt.Errorf("%w: %w", ErrNFTCommandFailed, err)
	}

	return nil
}

func (r *nftRunner) listTableWithHandles(ctx context.Context) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}

	cmd := exec.CommandContext(ctx, r.binPath, "-a", "list", "table", "inet", r.tableName)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if strings.Contains(errMsg, "No such file or directory") || strings.Contains(errMsg, "does not exist") {
			return "", false, nil
		}

		if errMsg != "" {
			return "", false, fmt.Errorf("%w: %s: %w", ErrNFTCommandFailed, errMsg, err)
		}

		return "", false, fmt.Errorf("%w: %w", ErrNFTCommandFailed, err)
	}

	return stdout.String(), true, nil
}

type ruleHandleRef struct {
	chain  string
	handle uint64
}

func parseRuleHandles(listing, targetComment string) []ruleHandleRef {
	var refs []ruleHandleRef
	var currentChain string

	needle := fmt.Sprintf("comment %q", targetComment)
	const handleMarker = "# handle "

	for _, rawLine := range strings.Split(listing, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "chain ") && strings.HasSuffix(line, "{") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				currentChain = fields[1]
			}
			continue
		}

		if line == "}" {
			currentChain = ""
			continue
		}

		if currentChain == "" || !strings.Contains(line, needle) {
			continue
		}

		idx := strings.LastIndex(line, handleMarker)
		if idx == -1 {
			continue
		}

		handleStr := strings.TrimSpace(line[idx+len(handleMarker):])
		h, err := strconv.ParseUint(handleStr, 10, 64)
		if err != nil {
			continue
		}

		refs = append(refs, ruleHandleRef{
			chain:  currentChain,
			handle: h,
		})
	}

	return refs
}

func (r *nftRunner) buildDeleteRuleCommands(ctx context.Context, ruleName string) (string, error) {
	listing, exists, err := r.listTableWithHandles(ctx)
	if err != nil {
		return "", err
	}

	if !exists {
		return "", nil
	}

	refs := parseRuleHandles(listing, ruleComment(ruleName))
	if len(refs) == 0 {
		return "", nil
	}

	var b strings.Builder
	for _, ref := range refs {
		fmt.Fprintf(&b, "delete rule inet %s %s handle %d\n", r.tableName, ref.chain, ref.handle)
	}

	return b.String(), nil
}

func (r *nftRunner) replaceRule(ctx context.Context, ruleName string, lines []renderedRuleLine) error {
	delCmds, err := r.buildDeleteRuleCommands(ctx, ruleName)
	if err != nil {
		return err
	}

	var b strings.Builder
	b.WriteString(renderBaseTableScaffold(r.tableName))
	b.WriteString(delCmds)

	for _, l := range lines {
		fmt.Fprintf(&b, "add rule inet %s %s %s\n", r.tableName, l.chain, l.expr)
	}

	return r.applyScript(ctx, b.String())
}

// runtimeFirewall manages nftables rules and sets directly in kernel memory.
type runtimeFirewall struct {
	mu     sync.Mutex
	runner *nftRunner
}

func newOSRuntimeFirewall(opts *normalizedFirewallOpts) (Firewall, error) {
	runner, err := newNFTRunner(opts)
	if err != nil {
		return nil, err
	}

	return &runtimeFirewall{
		runner: runner,
	}, nil
}

func (f *runtimeFirewall) UpsertIPSet(ctx context.Context, name string, family IPFamily, r io.Reader) error {
	ctx = normalizeCtx(ctx)
	if err := validateIdentifier("set name", name); err != nil {
		return err
	}

	elements, err := parseElementsSet(r, family)
	if err != nil {
		return err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	script := renderSetFile(f.runner.tableName, name, family, elements)
	return f.runner.applyScript(ctx, script)
}

func (f *runtimeFirewall) DeleteIPSet(ctx context.Context, name string) error {
	ctx = normalizeCtx(ctx)
	if err := validateIdentifier("set name", name); err != nil {
		return err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	script := renderDeleteSetScript(f.runner.tableName, name)
	return f.runner.applyScript(ctx, script)
}

func (f *runtimeFirewall) SetDestRule(ctx context.Context, rule DestRule) error {
	ctx = normalizeCtx(ctx)
	if err := rule.Validate(); err != nil {
		return err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	return f.runner.replaceRule(ctx, rule.Name, buildDestRuleLines(rule))
}

func (f *runtimeFirewall) SetSrcRule(ctx context.Context, rule SrcRule) error {
	ctx = normalizeCtx(ctx)
	if err := rule.Validate(); err != nil {
		return err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	return f.runner.replaceRule(ctx, rule.Name, buildSrcRuleLines(rule))
}

func (f *runtimeFirewall) DeleteRule(ctx context.Context, name string) error {
	ctx = normalizeCtx(ctx)
	if err := validateIdentifier("rule name", name); err != nil {
		return err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	delCmds, err := f.runner.buildDeleteRuleCommands(ctx, name)
	if err != nil {
		return err
	}

	if delCmds == "" {
		return nil
	}

	return f.runner.applyScript(ctx, delCmds)
}

// persistentFirewall writes declarative nftables files under persistDir and applies changes to the kernel.
type persistentFirewall struct {
	mu       sync.Mutex
	opts     *normalizedFirewallOpts
	runner   *nftRunner
	setsDir  string
	rulesDir string
	rootFile string
}

func newOSPersistentFirewall(opts *normalizedFirewallOpts) (Firewall, error) {
	runner, err := newNFTRunner(opts)
	if err != nil {
		return nil, err
	}

	setsDir := filepath.Join(opts.persistDir, "sets")
	rulesDir := filepath.Join(opts.persistDir, "rules")
	rootFile := filepath.Join(opts.persistDir, opts.tableName+".nft")

	fw := &persistentFirewall{
		opts:     opts,
		runner:   runner,
		setsDir:  setsDir,
		rulesDir: rulesDir,
		rootFile: rootFile,
	}

	if err := fw.ensureLayout(); err != nil {
		return nil, err
	}

	return fw, nil
}

func (f *persistentFirewall) ensureLayout() error {
	for _, dir := range []string{f.opts.persistDir, f.setsDir, f.rulesDir} {
		if err := os.MkdirAll(dir, f.opts.dirMode); err != nil {
			return fmt.Errorf("create nftables persist directory '%s': %w", dir, err)
		}
	}

	rootContent := renderPersistentRootFile(f.opts.tableName, f.opts.persistDir)
	if err := atomicWriteFile(f.rootFile, []byte(rootContent), f.opts.fileMode); err != nil {
		return fmt.Errorf("write root nftables file '%s': %w", f.rootFile, err)
	}

	if f.opts.autoIncludeConfPath != "" {
		if err := f.ensureMainConfInclude(); err != nil {
			return err
		}
	}

	return nil
}

func (f *persistentFirewall) ensureMainConfInclude() error {
	includeLine := fmt.Sprintf("include %q", f.rootFile)

	existing, err := os.ReadFile(f.opts.autoIncludeConfPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read nftables config '%s': %w", f.opts.autoIncludeConfPath, err)
	}

	content := string(existing)
	if strings.Contains(content, includeLine) {
		return nil
	}

	var b strings.Builder
	if content == "" {
		b.WriteString("#!/usr/sbin/nft -f\n\n")
	} else {
		b.WriteString(content)
		if !strings.HasSuffix(content, "\n") {
			b.WriteByte('\n')
		}
	}
	b.WriteString(includeLine)
	b.WriteByte('\n')

	if err := atomicWriteFile(f.opts.autoIncludeConfPath, []byte(b.String()), f.opts.fileMode); err != nil {
		return fmt.Errorf("update nftables config '%s': %w", f.opts.autoIncludeConfPath, err)
	}

	return nil
}

func (f *persistentFirewall) setFilePath(name string) string {
	return filepath.Join(f.setsDir, name+".nft")
}

func (f *persistentFirewall) ruleFilePath(name string) string {
	return filepath.Join(f.rulesDir, name+".nft")
}

func (f *persistentFirewall) UpsertIPSet(ctx context.Context, name string, family IPFamily, r io.Reader) error {
	ctx = normalizeCtx(ctx)
	if err := validateIdentifier("set name", name); err != nil {
		return err
	}

	elements, err := parseElementsSet(r, family)
	if err != nil {
		return err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if err := f.ensureLayout(); err != nil {
		return err
	}

	script := renderSetFile(f.runner.tableName, name, family, elements)
	target := f.setFilePath(name)

	prev, prevErr := os.ReadFile(target)

	if err := atomicWriteFile(target, []byte(script), f.opts.fileMode); err != nil {
		return fmt.Errorf("write persistent ipset '%s': %w", target, err)
	}

	if err := f.runner.applyScript(ctx, script); err != nil {
		f.rollbackFile(target, prev, prevErr == nil)
		return err
	}

	return nil
}

func (f *persistentFirewall) DeleteIPSet(ctx context.Context, name string) error {
	ctx = normalizeCtx(ctx)
	if err := validateIdentifier("set name", name); err != nil {
		return err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	target := f.setFilePath(name)
	prev, prevErr := os.ReadFile(target)

	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove persistent ipset '%s': %w", target, err)
	}

	script := renderDeleteSetScript(f.runner.tableName, name)
	if err := f.runner.applyScript(ctx, script); err != nil {
		f.rollbackFile(target, prev, prevErr == nil)
		return err
	}

	return nil
}

func (f *persistentFirewall) SetDestRule(ctx context.Context, rule DestRule) error {
	ctx = normalizeCtx(ctx)
	if err := rule.Validate(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.upsertRuleFile(ctx, rule.Name, buildDestRuleLines(rule))
}

func (f *persistentFirewall) SetSrcRule(ctx context.Context, rule SrcRule) error {
	ctx = normalizeCtx(ctx)
	if err := rule.Validate(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.upsertRuleFile(ctx, rule.Name, buildSrcRuleLines(rule))
}

func (f *persistentFirewall) upsertRuleFile(ctx context.Context, ruleName string, lines []renderedRuleLine) error {
	if err := f.ensureLayout(); err != nil {
		return err
	}
	target := f.ruleFilePath(ruleName)
	prev, prevErr := os.ReadFile(target)
	fileContent := renderRuleFile(f.runner.tableName, ruleName, lines)
	if err := atomicWriteFile(target, []byte(fileContent), f.opts.fileMode); err != nil {
		return fmt.Errorf("write persistent rule '%s': %w", target, err)
	}
	if err := f.runner.replaceRule(ctx, ruleName, lines); err != nil {
		f.rollbackFile(target, prev, prevErr == nil)
		return err
	}
	return nil
}

func (f *persistentFirewall) DeleteRule(ctx context.Context, name string) error {
	ctx = normalizeCtx(ctx)
	if err := validateIdentifier("rule name", name); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	target := f.ruleFilePath(name)
	prev, prevErr := os.ReadFile(target)
	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove persistent rule '%s': %w", target, err)
	}
	delCmds, err := f.runner.buildDeleteRuleCommands(ctx, name)
	if err != nil {
		f.rollbackFile(target, prev, prevErr == nil)
		return err
	}
	if delCmds == "" {
		return nil
	}
	if err := f.runner.applyScript(ctx, delCmds); err != nil {
		f.rollbackFile(target, prev, prevErr == nil)
		return err
	}
	return nil
}

func (f *persistentFirewall) rollbackFile(path string, prev []byte, existed bool) {
	if existed {
		_ = atomicWriteFile(path, prev, f.opts.fileMode)
	} else {
		_ = os.Remove(path)
	}
}

func atomicWriteFile(targetPath string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(targetPath)
	tmp, err := os.CreateTemp(dir, ".nft-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file in '%s': %w", dir, err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file '%s': %w", tmpName, err)
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp file '%s': %w", tmpName, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file '%s': %w", tmpName, err)
	}
	if err := os.Rename(tmpName, targetPath); err != nil {
		return fmt.Errorf("rename '%s' -> '%s': %w", tmpName, targetPath, err)
	}
	cleanup = false
	return nil
}
