package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const hexDecodeStringPath = "encoding/hex"

type hexDecodeStringPlan struct {
	imports map[*ast.ImportSpec]bool
	calls   map[*ast.CallExpr]bool
	invalid *types.Named
}

func (c *Compiler) exactHexDecodeString(p *Package, n *ast.CallExpr) *types.Named {
	if n == nil || len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return nil
	}
	f := c.standardImportedFunc(p, n)
	if f == nil || f.Pkg().Path() != hexDecodeStringPath || f != f.Pkg().Scope().Lookup("DecodeString") {
		return nil
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 || s.Params().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) || s.Results().Len() != 2 ||
		!types.Identical(s.Results().At(0).Type(), types.NewSlice(types.Typ[types.Byte])) ||
		!goError(s.Results().At(1).Type()) {
		return nil
	}
	o, _ := f.Pkg().Scope().Lookup("InvalidByteError").(*types.TypeName)
	if o == nil || o.IsAlias() {
		return nil
	}
	t, _ := o.Type().(*types.Named)
	if t == nil || !types.Identical(t.Underlying(), types.Typ[types.Byte]) ||
		!types.Implements(t, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		return nil
	}
	return t
}

func (c *Compiler) collectHexDecodeStrings() {
	if c.pkgs[hexDecodeStringPath] != nil {
		return // Keep standalone/pinned-source hex on its existing path.
	}
	plan := &hexDecodeStringPlan{imports: map[*ast.ImportSpec]bool{}, calls: map[*ast.CallExpr]bool{}}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			for _, im := range f.Imports {
				if im.Path.Value != `"encoding/hex"` || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
					continue
				}
				obj := p.Info.Implicits[im]
				if im.Name != nil {
					obj = p.Info.Defs[im.Name]
				}
				pn, ok := obj.(*types.PkgName)
				if !ok || pn.Imported().Path() != hexDecodeStringPath {
					continue
				}
				up := parentNodes(f)
				valid := true
				calls := map[*ast.CallExpr]bool{}
				var invalid *types.Named
				ast.Inspect(f, func(n ast.Node) bool {
					if !valid {
						return false
					}
					id, ok := n.(*ast.Ident)
					if !ok || p.Info.Uses[id] != pn {
						return true
					}
					s, _ := up[id].(*ast.SelectorExpr)
					if s == nil || s.X != id {
						valid = false
						return false
					}
					host := fixtureOuter(s, up)
					call, _ := up[host].(*ast.CallExpr)
					t := c.exactHexDecodeString(p, call)
					if call == nil || call.Fun != host || t == nil || invalid != nil && invalid != t {
						valid = false
						return false
					}
					invalid, calls[call] = t, true
					return true
				})
				if valid && invalid != nil && (plan.invalid == nil || plan.invalid == invalid) {
					plan.invalid, plan.imports[im] = invalid, true
					for call := range calls {
						plan.calls[call] = true
					}
				}
			}
		}
	}
	if plan.invalid != nil {
		c.hexDecodeString = plan
	}
}

// Keep the package row from the same dependency graph that provided
// the imported objects. A physical hash alone cannot certify that cmd/go
// did not compile a supplementary in-package source file.
func isHexDecodeListRow(p GoPackage) bool {
	return p.ImportPath == hexDecodeStringPath ||
		strings.HasPrefix(p.ImportPath, hexDecodeStringPath+" [") ||
		p.ForTest == hexDecodeStringPath
}

func canonicalHexDecodePackage(root string, rows []GoPackage) bool {
	if !filepath.IsAbs(root) || len(rows) != 1 {
		return false
	}
	p := rows[0]
	if p.ImportPath != hexDecodeStringPath || p.Name != "hex" || p.ForTest != "" ||
		!p.Standard || !p.Goroot || p.Module != nil ||
		filepath.Clean(p.Dir) != filepath.Join(root, "src", "encoding", "hex") ||
		len(p.GoFiles) != 1 || p.GoFiles[0] != "hex.go" {
		return false
	}
	// Tests and their imports are known but are not compiled into this
	// dependency; exclude source alternatives from the selected build.
	return len(p.CgoFiles)+len(p.SFiles)+len(p.CFiles)+len(p.CXXFiles)+
		len(p.MFiles)+len(p.HFiles)+len(p.FFiles)+len(p.SwigFiles)+
		len(p.SwigCXXFiles)+len(p.SysoFiles)+len(p.EmbedFiles)+
		len(p.EmbedPatterns)+len(p.IgnoredGoFiles)+len(p.IgnoredOtherFiles) == 0
}

func (c *Compiler) qualifyHexDecodeString() {
	if c.hexDecodeString == nil {
		return
	}
	// Check the same effective cmd/go configuration that provided the
	// imported type. A physical GOROOT hash alone would not reject an
	// overlay or alternate build mode changing the implementation.
	cmd := exec.Command("go", "env", "-json", "GOROOT", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOFLAGS", "GOEXPERIMENT")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	env := map[string]string{}
	if err != nil || json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" ||
		runtime.Version() != "go1.26.3" || env["GOOS"] != "linux" || env["GOARCH"] != "amd64" ||
		env["GOAMD64"] != "v1" || env["GOFLAGS"] != "" || env["GOEXPERIMENT"] != "" ||
		os.Getenv("GOCOMPILEDEBUG") != "" {
		fail("hex-profile", "requires stock Go 1.26.3 linux/amd64 v1 with empty effective GOFLAGS and GOEXPERIMENT and no GOCOMPILEDEBUG")
	}
	if !canonicalHexDecodePackage(env["GOROOT"], c.hexDecodeListedPackages) {
		fail("hex-profile", "requires the canonical standard encoding/hex dependency with only hex.go and no alternate source files")
	}
	// An explicit named --append-profile is carried by the existing
	// loader as a command-line compiler flag, not as ambient GOFLAGS.
	const digest = "b3344957ddc5d4090972f94b552a5a7a5bdfb8174a189df033adb0ede97002ba"
	src, err := os.ReadFile(filepath.Join(env["GOROOT"], "src", "encoding", "hex", "hex.go"))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(src)) != digest {
		fail("hex-profile", "encoding/hex source differs from pinned Go 1.26.3")
	}
	receipt, err := json.MarshalIndent(map[string]string{
		"adapter":                "encoding/hex.DecodeString",
		"go_version":             env["GOVERSION"],
		"go_os":                  env["GOOS"],
		"go_arch":                env["GOARCH"],
		"go_amd64":               env["GOAMD64"],
		"effective_goflags":      env["GOFLAGS"],
		"effective_goexperiment": env["GOEXPERIMENT"],
		"source_sha256":          digest,
		"append_profile":         c.heapProfileName,
	}, "", "  ")
	if err != nil {
		fail("hex-profile", err.Error())
	}
	c.files["go2rust-hex-decode-string-profile.json"] = append(receipt, '\n')
}

func (c *Compiler) emitHexDecodeString(top *strings.Builder) {
	if c.hexDecodeString == nil {
		return
	}
	c.usesSlice, c.usesSharpUnicode = true, true
	top.WriteString("mod go_hex_decode;\n")
	id := c.taggedErrors[c.hexDecodeString.invalid].id
	c.files["src/go_hex_decode.rs"] = []byte(strings.ReplaceAll(hexDecodeStringRuntime, "#TAG#", fmt.Sprint(id)))
}

const hexDecodeStringRuntime = `
use crate::go_error::{self, GoError};
use crate::go_slice::Slice;
use crate::go_string::Str;

std::thread_local! {
    static ERR_LENGTH: GoError = go_error::new_text(Str::new(b"encoding/hex: odd length hex string"));
}

pub(crate) fn invalid_byte_text(b: u8) -> Str {
    let mut text = b"encoding/hex: invalid byte: ".to_vec();
    crate::go_string::append_sharp_unicode(&mut text, u64::from(b));
    Str::new(&text)
}

fn digit(b: u8) -> Option<u8> {
    match b {
        b'0'..=b'9' => Some(b - b'0'),
        b'a'..=b'f' => Some(b - b'a' + 10),
        b'A'..=b'F' => Some(b - b'A' + 10),
        _ => None,
    }
}

pub(crate) fn decode_string(s: Str) -> (Slice<u8>, GoError) {
    let src = s.bytes();
    let dst = Slice::make(src.len() / 2, None);
    let mut written = 0;
    let mut pairs = src.chunks_exact(2);
    for pair in &mut pairs {
        let Some(hi) = digit(pair[0]) else {
            return (dst.view(None, Some(written), None), go_error::new_byte(#TAG#, pair[0]));
        };
        let Some(lo) = digit(pair[1]) else {
            return (dst.view(None, Some(written), None), go_error::new_byte(#TAG#, pair[1]));
        };
        dst.set(written, (hi << 4) | lo);
        written += 1;
    }
    let err = match pairs.remainder() {
        [] => None,
        [b] if digit(*b).is_none() => go_error::new_byte(#TAG#, *b),
        [_] => ERR_LENGTH.with(Clone::clone),
        _ => unreachable!(),
    };
    (dst.view(None, Some(written), None), err)
}
`
