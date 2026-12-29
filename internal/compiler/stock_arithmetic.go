package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// These are source identities, not a blanket go:linkname implementation.
// The two runtime files establish the selected error values and concrete
// runtime.errorString type. Capture the three translated files before parsing,
// and use those same bytes for the ordinary per-source hash manifest.
var stockArithmeticSources = map[string]string{
	"math/bits/bits.go":        "694e0114bda396589e8c993a3d7880a0b461da23ee64c272929a3a5b69c2acf2",
	"math/bits/bits_errors.go": "1341283973609b16798176456337e3a0cbff9bfb32f79673a45197223471d7c6",
	"math/bits/bits_tables.go": "c4cb4a05dab6d395d9d51720893a42f0a9d1cdf8a0c2383d87268e49acb73f7f",
	"runtime/error.go":         "138957e6d2a126af0d6b2d032466fbe2bc3c95bb57b058a00987e814b2385e1f",
	"runtime/panic.go":         "4951c11983710ee957881d230290aa8cb130a873d83c55c86a0e4c7ecd35d190",
}

type stockArithmeticPlan struct {
	packageSource map[string][]byte
	runtimeSource map[string][]byte
	pkg           *Package
	aliasFile     *ast.File
	aliases       map[*types.Var]string
	declarations  map[*ast.ValueSpec]bool
}

func (s *stockSelection) arithmetic() *stockArithmeticPlan {
	if !s.want["math/bits"] {
		return nil
	}
	cmd := exec.Command("go", "env", "-json", "GOOS", "GOARCH", "GOAMD64", "GOFLAGS", "GOEXPERIMENT")
	cmd.Dir = s.root
	cmd.Env = append(os.Environ(), "GOWORK=off")
	raw, err := cmd.Output()
	profile := map[string]string{}
	if err != nil || json.Unmarshal(raw, &profile) != nil ||
		profile["GOOS"] != "linux" || profile["GOARCH"] != "amd64" || profile["GOAMD64"] != "v1" ||
		profile["GOFLAGS"] != "" || profile["GOEXPERIMENT"] != "" {
		fail("stock-arithmetic", "requires pinned Go 1.26.3 linux/amd64 v1 with empty GOFLAGS and GOEXPERIMENT")
	}
	p := &stockArithmeticPlan{
		packageSource: map[string][]byte{}, runtimeSource: map[string][]byte{},
		aliases: map[*types.Var]string{}, declarations: map[*ast.ValueSpec]bool{},
	}
	for _, rel := range []string{"math/bits/bits.go", "math/bits/bits_errors.go", "math/bits/bits_tables.go", "runtime/error.go", "runtime/panic.go"} {
		path := filepath.Join(s.root, filepath.FromSlash(rel))
		physical, err := filepath.EvalSymlinks(path)
		if err != nil || physical != path {
			fail("stock-arithmetic", "expected an original non-symlink source file: "+rel)
		}
		data, err := os.ReadFile(path)
		hash := sha256.Sum256(data)
		if err != nil || hex.EncodeToString(hash[:]) != stockArithmeticSources[rel] {
			fail("stock-arithmetic", "source identity mismatch: "+rel)
		}
		if filepath.Dir(path) == filepath.Join(s.root, "math", "bits") {
			p.packageSource[path] = data
		} else {
			// Runtime establishes the panic values and error type. These
			// files are evidence, never math/bits parser or manifest inputs.
			p.runtimeSource[path] = data
		}
	}
	return p
}

func (p *stockArithmeticPlan) checkProductionFiles(pkg GoPackage) {
	if p == nil || pkg.ImportPath != "math/bits" {
		return
	}
	files := slices.Clone(pkg.GoFiles)
	slices.Sort(files)
	if !slices.Equal(files, []string{"bits.go", "bits_errors.go", "bits_tables.go"}) {
		fail("stock-arithmetic", "requires the original three math/bits production files and excludes the bootstrap build")
	}
}

func (c *Compiler) bindStockArithmetic() {
	p := c.stockArithmetic
	if p == nil {
		return
	}
	p.pkg = c.pkgs["math/bits"]
	if p.pkg == nil || !p.pkg.Standard || !p.pkg.Goroot || p.pkg.Type == nil {
		fail("stock-arithmetic", "the pinned math/bits package was not type checked")
	}
	for _, f := range p.pkg.Files {
		if filepath.Base(c.fs.File(f.Pos()).Name()) == "bits_errors.go" {
			p.aliasFile = f
			break
		}
	}
	if p.aliasFile == nil || len(p.aliasFile.Imports) != 1 || !p.aliasImport(p.aliasFile, p.aliasFile.Imports[0]) {
		fail("stock-arithmetic", "missing the pinned runtime alias file")
	}
	for _, decl := range p.aliasFile.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok {
			c.bad(decl.Pos(), "stock-arithmetic", "expected only original alias declarations")
		}
		if g.Tok == token.IMPORT {
			continue
		}
		if g.Tok != token.VAR || len(g.Specs) != 1 {
			c.bad(decl.Pos(), "stock-arithmetic", "expected one original runtime error alias")
		}
		spec := g.Specs[0].(*ast.ValueSpec)
		if len(spec.Names) != 1 || len(spec.Values) != 0 {
			c.bad(spec.Pos(), "stock-arithmetic", "runtime error alias cannot have an initializer")
		}
		v, ok := p.pkg.Info.Defs[spec.Names[0]].(*types.Var)
		if !ok || v.Pkg() != p.pkg.Type || v.Parent() != p.pkg.Type.Scope() || !types.Identical(v.Type(), types.Universe.Lookup("error").Type()) {
			c.bad(spec.Pos(), "stock-arithmetic", "expected a typed original error variable")
		}
		kind := ""
		switch v.Name() {
		case "overflowError":
			kind = "Overflow"
		case "divideError":
			kind = "DivideByZero"
		default:
			c.bad(spec.Pos(), "stock-arithmetic", "unknown runtime arithmetic error alias")
		}
		p.aliases[v], p.declarations[spec] = kind, true
	}
	if len(p.aliases) != 2 {
		fail("stock-arithmetic", "expected exactly two runtime arithmetic error aliases")
	}
	// If the same types.Var is used for comparison, reassignment, storage,
	// or by any operation other than typed builtin panic, don't elide it.
	allowed := map[*ast.Ident]bool{}
	for _, file := range p.pkg.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
				return true
			}
			fn, ok := ast.Unparen(call.Fun).(*ast.Ident)
			if !ok || p.pkg.Info.ObjectOf(fn) != types.Universe.Lookup("panic") {
				return true
			}
			if arg, ok := ast.Unparen(call.Args[0]).(*ast.Ident); ok {
				if v, ok := p.pkg.Info.ObjectOf(arg).(*types.Var); ok && p.aliases[v] != "" {
					allowed[arg] = true
				}
			}
			return true
		})
	}
	for id, obj := range p.pkg.Info.Uses {
		if v, ok := obj.(*types.Var); ok && p.aliases[v] != "" && !allowed[id] {
			c.bad(id.Pos(), "stock-arithmetic", "linked runtime error value only supports the builtin panic operand")
		}
	}
}

func (p *stockArithmeticPlan) aliasImport(f *ast.File, im *ast.ImportSpec) bool {
	return p != nil && f == p.aliasFile && im.Name != nil && im.Name.Name == "_" && im.Path.Value == `"unsafe"`
}
func (e Emitter) runtimeArithmeticArgument(x ast.Expr) string {
	p := e.c.stockArithmetic
	if p == nil || e.p != p.pkg {
		return ""
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return ""
	}
	v, _ := e.p.Info.ObjectOf(id).(*types.Var)
	return p.aliases[v]
}

func (e Emitter) runtimeArithmeticBinary(n *ast.BinaryExpr, a, b, method string) string {
	p := e.c.stockArithmetic
	if p == nil || e.p != p.pkg || (n.Op != token.QUO && n.Op != token.REM) || e.p.Info.Types[n.Y].Value != nil {
		return ""
	}
	// Stage both operands first. The Go zero check is the operation, not
	// evaluation of an operand; if either operand traps, it wins instead.
	return fmt.Sprintf("{ let _g_runtime_lhs = %s; let _g_runtime_rhs = %s; if _g_runtime_rhs == 0 { crate::go_arithmetic::raise(crate::go_arithmetic::ArithmeticPanic::DivideByZero); } _g_runtime_lhs.%s(_g_runtime_rhs) }", a, b, method)
}

func (c *Compiler) emitStockArithmetic(top *strings.Builder) {
	if c.stockArithmetic == nil {
		return
	}
	top.WriteString("pub mod go_arithmetic;\n")
	c.files["src/go_arithmetic.rs"] = []byte(stockArithmeticRuntime)
	receipt := struct {
		Schema   string            `json:"schema"`
		Profile  string            `json:"profile"`
		Sources  map[string]string `json:"go_source_sha256"`
		Bindings map[string]string `json:"verified_runtime_aliases"`
	}{
		"go2rust-stock-arithmetic/v1", "go1.26.3-linux-amd64-v1", stockArithmeticSources,
		map[string]string{"math/bits.overflowError": "runtime.overflowError", "math/bits.divideError": "runtime.divideError"},
	}
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		fail("stock-arithmetic", err.Error())
	}
	c.files["go2rust-stock-arithmetic.json"] = append(data, '\n')
}

const stockArithmeticRuntime = `#[cfg(not(all(target_arch = "x86_64", target_os = "linux")))]
compile_error!("The stock Go arithmetic panic profile requires x86_64 Linux");
#[cfg(not(panic = "unwind"))]
compile_error!("Stock Go arithmetic panic classification requires Rust panic=unwind");

/// The two runtime.errorString arithmetic payloads in the pinned Go profile.
#[derive(Clone, Copy, Debug, Eq, PartialEq)]
#[non_exhaustive]
pub enum ArithmeticPanic {
    DivideByZero,
    Overflow,
}

impl ArithmeticPanic {
    pub const fn go_type_name(self) -> &'static str { "runtime.errorString" }
    pub const fn go_message(self) -> &'static str {
        match self {
            Self::DivideByZero => "runtime error: integer divide by zero",
            Self::Overflow => "runtime error: integer overflow",
        }
    }
}
impl std::fmt::Display for ArithmeticPanic {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(self.go_message())
    }
}
impl std::error::Error for ArithmeticPanic {}

pub(crate) fn raise(value: ArithmeticPanic) -> ! {
    // A recovered Go panic does not invoke a Rust panic hook or print before
    // its caller decides what to do. Keep the structured payload on unwind.
    std::panic::resume_unwind(Box::new(value))
}
`
