package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Lint struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// Follow the actual locked, offline Cargo command and its configured
// target. A separate unfiltered metadata run can demand off-target crates
// even when this compilation's exact graph is already available.
func sha256OfflineDependencyFailure(detail string) bool {
	return (strings.Contains(detail, "no matching package named") && strings.Contains(detail, "offline mode")) ||
		(strings.Contains(detail, "failed to download") && strings.Contains(detail, "--offline was specified"))
}

func (c *Compiler) postprocess(stage, mode string) error {
	// Keep build products and discovery of project-local Cargo config away
	// from both the original Go checkout and the published Rust tree.
	toolDir, err := os.MkdirTemp("", "go2rust-tools-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(toolDir)
	manifest := filepath.Join(stage, "Cargo.toml")
	run := func(step, bin string, args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.WaitDelay = 2 * time.Second
		cmd.Dir = toolDir
		env := []string{}
		for _, kv := range os.Environ() {
			k, _, _ := strings.Cut(kv, "=")
			switch k {
			case "RUSTFLAGS", "CARGO_ENCODED_RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER", "RUSTC", "RUSTFMT", "CARGO_BUILD_TARGET", "CARGO_TARGET_DIR", "CARGO_NET_OFFLINE", "CARGO_TERM_COLOR":
				continue
			}
			env = append(env, kv)
		}
		cmd.Env = append(env, "CARGO_TARGET_DIR="+filepath.Join(toolDir, "target"), "CARGO_NET_OFFLINE=true", "CARGO_TERM_COLOR=never")
		var output bytes.Buffer
		cmd.Stderr = &output
		stdout, e := cmd.Output()
		if e != nil {
			if ctx.Err() != nil {
				return nil, fmt.Errorf("postprocess %s: %w", step, ctx.Err())
			}
			detail := strings.TrimSpace(output.String() + "\n" + string(stdout))
			if len(detail) > 4800 {
				detail = detail[len(detail)-4800:]
			}
			detail = strings.ReplaceAll(detail, stage+"/", "")
			cause := fmt.Errorf("postprocess %s: %w\n%s", step, e, detail)
			if bin == "cargo" && c.usesNativeSHA256 && sha256OfflineDependencyFailure(detail) {
				return nil, fmt.Errorf("%w\nnative SHA-256 uses sha2 0.10.9 and its locked dependencies; "+
					"use a prefilled Cargo cache or vendor configuration, or emit with --postprocess none and "+
					"provision the generated Cargo.toml separately with cargo fetch --locked or cargo vendor --locked", cause)
			}
			return nil, cause
		}
		return stdout, nil
	}
	if (c.usesStockBigInt || c.usesNativeBigInt) && (mode == "check" || mode == "fix") {
		// Resolve the exact lock offline before compiling or formatting. Do
		// not fetch from behind the CLI user's back or publish a half-fixed
		// crate. A configured Cargo cache or vendored source works as usual.
		args := []string{"metadata", "--format-version=1", "--locked", "--offline", "--manifest-path", manifest}
		if _, err := run("resolve locked BigInt dependencies", "cargo", args...); err != nil {
			consumer := "stock math/big examples use"
			if c.usesNativeBigInt {
				consumer = "native production math/big uses"
			}
			return fmt.Errorf("%w\n%s num-bigint 0.4.6 and its locked dependencies; "+
				"use a prefilled Cargo cache or vendor configuration, or emit with --postprocess none and "+
				"provision the generated Cargo.toml separately with cargo fetch --locked or cargo vendor --locked", err, consumer)
		}
	}
	receipt := struct {
		Schema          string   `json:"schema"`
		Mode            string   `json:"mode"`
		FormatVersion   string   `json:"rustfmt"`
		CompilerVersion string   `json:"rustc,omitempty"`
		CargoVersion    string   `json:"cargo"`
		FixedFiles      []string `json:"fixed_files"`
		Warnings        []Lint   `json:"warnings"`
	}{Schema: "go2rust-postprocess/v1", Mode: mode, FixedFiles: []string{}, Warnings: []Lint{}}
	formatVersion, e := run("rustfmt version", "rustfmt", "--version")
	if e != nil {
		return e
	}
	receipt.FormatVersion = strings.TrimSpace(string(formatVersion))
	cargoVersion, e := run("cargo version", "cargo", "--version")
	if e != nil {
		return e
	}
	receipt.CargoVersion = strings.TrimSpace(string(cargoVersion))
	config := []byte("edition = \"2021\"\nstyle_edition = \"2021\"\n")
	if e = os.WriteFile(filepath.Join(stage, "rustfmt.toml"), config, 0644); e != nil {
		return e
	}
	c.files["rustfmt.toml"] = config
	fmtArgs := []string{"fmt", "--all", "--manifest-path", manifest}
	if _, e = run("format", "cargo", fmtArgs...); e != nil {
		return e
	}
	if mode == "check" || mode == "fix" {
		version, e := run("rustc version", "rustc", "--version")
		if e != nil {
			return e
		}
		receipt.CompilerVersion = strings.TrimSpace(string(version))
		args := []string{"--all-targets", "--locked", "--offline", "--manifest-path", manifest}
		if mode == "fix" {
			before := map[string][]byte{}
			for p := range c.files {
				if !strings.HasSuffix(p, ".rs") {
					continue
				}
				b, e := os.ReadFile(filepath.Join(stage, p))
				if e != nil {
					return e
				}
				before[p] = b
			}
			if _, e = run("fix", "cargo", append([]string{"fix", "--allow-no-vcs"}, args...)...); e != nil {
				return e
			}
			for p, b := range before {
				a, e := os.ReadFile(filepath.Join(stage, p))
				if e != nil {
					return e
				}
				if !bytes.Equal(a, b) {
					receipt.FixedFiles = append(receipt.FixedFiles, p)
				}
			}
			sort.Strings(receipt.FixedFiles)
			if _, e = run("reformat", "cargo", fmtArgs...); e != nil {
				return e
			}
		}
		raw, e := c.readOnlyRust(stage, func() ([]byte, error) {
			return run("lint and type-check", "cargo", append([]string{"check", "--message-format=json"}, args...)...)
		})
		if e != nil {
			return e
		}
		warnings, e := readLints(raw, stage)
		if e != nil {
			return e
		}
		receipt.Warnings = warnings
	}
	if _, e = c.readOnlyRust(stage, func() ([]byte, error) {
		return run("format verification", "cargo", append(fmtArgs, "--", "--check")...)
	}); e != nil {
		return e
	}
	// Only generated Rust is mutable. Reject extra files, redirected files,
	// or changes to the source inventory, Cargo inputs, or tool config.
	seen := 0
	dirs := map[string]bool{".": true}
	for p := range c.files {
		for dir := filepath.Dir(p); dir != "."; dir = filepath.Dir(dir) {
			dirs[filepath.ToSlash(dir)] = true
		}
	}
	e = filepath.WalkDir(stage, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, er := filepath.Rel(stage, path)
		if er != nil {
			return er
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if !dirs[rel] {
				return fmt.Errorf("postprocess: unexpected output directory %s", rel)
			}
			return nil
		}
		original, ok := c.files[rel]
		if !ok || !d.Type().IsRegular() {
			return fmt.Errorf("postprocess: unexpected output %s", rel)
		}
		seen++
		if !strings.HasSuffix(rel, ".rs") {
			b, er := os.ReadFile(path)
			if er != nil {
				return er
			}
			if !bytes.Equal(b, original) {
				return fmt.Errorf("postprocess: modified protected file %s", rel)
			}
		}
		return nil
	})
	if e != nil {
		return e
	}
	if seen != len(c.files) {
		return fmt.Errorf("postprocess: generated output missing")
	}
	// The prepared regexp receipt contains a digest of the actual
	// published runtime. Only refresh after all tool output and protected
	// file checks have succeeded, from the regular staged Rust member;
	// tool-controlled metadata cannot supply the starting receipt.
	_, hasRegexpReceipt := c.files["go2rust-stock-regexp.json"]
	_, hasRegexpRuntime := c.files["src/go_regexp.rs"]
	if hasRegexpReceipt || hasRegexpRuntime {
		if !hasRegexpReceipt || !hasRegexpRuntime {
			return fmt.Errorf("postprocess: missing paired regexp publication asset")
		}
		finalRuntime, err := os.ReadFile(filepath.Join(stage, "src/go_regexp.rs"))
		if err != nil {
			return err
		}
		updated, err := typedIRRegexpPublishedReceipt(c.files, finalRuntime)
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(stage, "go2rust-stock-regexp.json"), updated, 0644); err != nil {
			return err
		}
	}
	data, e := json.MarshalIndent(receipt, "", "  ")
	if e != nil {
		return e
	}
	return os.WriteFile(filepath.Join(stage, "go2rust-postprocess.json"), append(data, '\n'), 0644)
}

func (c *Compiler) readOnlyRust(stage string, f func() ([]byte, error)) ([]byte, error) {
	before := map[string][]byte{}
	for p := range c.files {
		if !strings.HasSuffix(p, ".rs") {
			continue
		}
		b, e := os.ReadFile(filepath.Join(stage, p))
		if e != nil {
			return nil, e
		}
		before[p] = b
	}
	result, e := f()
	if e != nil {
		return nil, e
	}
	for p, expected := range before {
		b, e := os.ReadFile(filepath.Join(stage, p))
		if e != nil {
			return nil, e
		}
		if !bytes.Equal(b, expected) {
			return nil, fmt.Errorf("postprocess: read-only check modified %s", p)
		}
	}
	return result, nil
}

func readLints(raw []byte, root string) ([]Lint, error) {
	out := []Lint{}
	seen := map[Lint]bool{}
	completed := false
	for _, line := range bytes.Split(raw, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var event struct {
			Reason  string
			Success bool
			Message struct {
				Level, Message string
				Code           *struct{ Code string }
				Spans          []struct {
					File      string `json:"file_name"`
					Line      int    `json:"line_start"`
					IsPrimary bool   `json:"is_primary"`
				}
			}
		}
		if e := json.Unmarshal(line, &event); e != nil {
			return nil, fmt.Errorf("postprocess: invalid Cargo lint output: %w", e)
		}
		if event.Reason == "build-finished" && event.Success {
			completed = true
		}
		if event.Reason != "compiler-message" || event.Message.Level != "warning" {
			continue
		}
		l := Lint{Message: strings.ReplaceAll(event.Message.Message, root+"/", "")}
		if event.Message.Code != nil {
			l.Code = event.Message.Code.Code
		}
		for _, sp := range event.Message.Spans {
			if sp.IsPrimary {
				l.Path = strings.TrimPrefix(filepath.ToSlash(filepath.Clean(sp.File)), filepath.ToSlash(root)+"/")
				l.Line = sp.Line
				break
			}
		}
		if !seen[l] {
			out = append(out, l)
			seen[l] = true
		}
	}
	if !completed {
		return nil, fmt.Errorf("postprocess: Cargo did not confirm a successful check")
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Message < b.Message
	})
	return out, nil
}
