package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	fixtureMaxFileBytes  = 1 << 20
	fixtureMaxTotalBytes = 4 << 20
	fixtureMaxFiles      = 256
	fixtureManifest      = "go2rust-test-fixtures.json"
)

type testFixture struct {
	Path   string `json:"path"`
	Output string `json:"output"`
	SHA256 string `json:"sha256"`
	Bytes  int    `json:"bytes"`
}

func fixtureDirectoryName(name string) bool {
	if name == "" || len(name) > 64 || name[0] == '.' {
		return false
	}
	for _, b := range []byte(name) {
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || b == '-' || b == '.') {
			return false
		}
	}
	return true
}

func (e Emitter) filepathCall(n *ast.CallExpr) (string, bool) {
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return "", false
	}
	info := e.p.Info
	p, ok := info.Uses[id].(*types.PkgName)
	if !ok || p.Imported().Path() != "path/filepath" || e.c.pkgs["path/filepath"] != nil {
		return "", false
	}
	f, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok || f.Pkg() != p.Imported() || (f.Name() != "Base" && f.Name() != "Glob") {
		return "", false
	}
	if n.Ellipsis.IsValid() || len(n.Args) != 1 {
		e.reject(n, "filepath adapter requires one ordinary argument")
	}
	if !e.c.usedPathBase && !e.c.usedFixtureGlob && e.c.heapClasses == "" {
		cmd := exec.Command("go", "env", "GOOS")
		cmd.Dir = e.c.root
		got, err := cmd.Output()
		if err != nil || strings.TrimSpace(string(got)) != "linux" {
			e.reject(n, "filepath adapter requires the Linux path profile")
		}
	}
	if f.Name() == "Base" {
		e.c.usedPathBase = true
		return "crate::go_fixtures::base(" + e.eval(n.Args[0], types.Typ[types.String]) + ")", true
	}
	if e.c.testFixtureDir == "" || e.c.heapClasses == "" {
		e.reject(n, "filepath.Glob requires --test-fixtures and the pinned append heap profile")
	}
	tv := info.Types[n.Args[0]].Value
	if tv == nil || tv.Kind() != constant.String {
		e.reject(n, "filepath.Glob requires a constant pattern for the fixture snapshot")
	}
	dir, leaf, ok := strings.Cut(constant.StringVal(tv), "/")
	if !ok || dir != e.c.testFixtureDir || leaf == "" || leaf == "." || leaf == ".." || strings.ContainsAny(leaf, "/\x00") {
		e.reject(n, "filepath.Glob requires one component under the declared fixture directory")
	}
	if _, err := filepath.Match(leaf, ""); err != nil {
		e.reject(n, "malformed filepath.Glob fixture pattern")
	}
	out := []string{}
	for _, f := range e.c.testFixtures {
		name := f.Path[len(dir)+1:]
		if match, _ := filepath.Match(leaf, name); match {
			out = append(out, "&"+fixturePathBytes(f.Path))
		}
	}
	e.c.usedFixtureGlob, e.c.usesSlice = true, true
	magic := strings.ContainsAny(leaf, "*?[\\")
	return fmt.Sprintf("crate::go_fixtures::glob(&[%s], %t)", strings.Join(out, ", "), magic), true
}

func fixturePathBytes(s string) string {
	body := make([]string, len(s))
	for i, b := range []byte(s) {
		body[i] = fmt.Sprintf("%d", b)
	}
	return "[" + strings.Join(body, ",") + "]"
}

func (c *Compiler) emitTestFixtures(top *strings.Builder) {
	if c.testFixtureDir == "" && !c.usedPathBase {
		return
	}
	top.WriteString("mod go_fixtures;\n")
	var body strings.Builder
	var features []string
	if c.testFixtureDir != "" {
		fmt.Fprintf(&body, "pub(crate) const ROOT: &[u8] = &%s;\n", fixturePathBytes(c.testFixtureDir))
		body.WriteString("static FILES: &[(&[u8], &[u8])] = &[\n")
		for _, f := range c.testFixtures {
			fmt.Fprintf(&body, "(&%s, include_bytes!(%s)),\n", fixturePathBytes(f.Path), quote("../"+f.Output))
		}
		body.WriteString("];\n")
		body.WriteString(fixtureLookupRuntime)
	}
	if c.usedPathBase {
		features = append(features, "path/filepath.Base (Linux byte paths)")
		body.WriteString(fixtureBaseRuntime)
	}
	if c.usedFixtureGlob {
		features = append(features, "path/filepath.Glob (constant flat fixture snapshot)")
		abi := "Option<std::rc::Rc<crate::go_string::Str>>"
		if c.usesErrorValues() {
			abi = "crate::go_error::GoError"
		}
		body.WriteString(strings.ReplaceAll(fixtureGlobRuntime, "FIXTURE_ERROR", abi))
	}
	c.files["src/go_fixtures.rs"] = []byte(body.String())

	if len(features) > 0 {
		const file = "go2rust-stdlib-adapters.json"
		var stamp struct {
			Provided []string `json:"provided"`
		}
		if old := c.files[file]; len(old) > 0 {
			if err := json.Unmarshal(old, &stamp); err != nil {
				fail("stdlib-manifest", err.Error())
			}
		}
		stamp.Provided = append(stamp.Provided, features...)
		result, err := json.Marshal(stamp)
		if err != nil {
			fail("stdlib-manifest", err.Error())
		}
		c.files[file] = append(result, '\n')
	}
}

const fixtureLookupRuntime = `
pub(crate) fn fixture(path: &[u8]) -> Option<&'static [u8]> {
    FILES.binary_search_by(|(name, _)| name.cmp(&path)).ok().map(|i| FILES[i].1)
}
`

const fixtureBaseRuntime = `
pub(crate) fn base(path: crate::go_string::Str) -> crate::go_string::Str {
    use crate::go_string::Str;
    let b = path.bytes();
    if b.is_empty() {
        return Str::new(b".");
    }
    let Some(last) = b.iter().rposition(|&c| c != b'/') else {
        return Str::new(b"/");
    };
    let b = &b[..=last];
    Str::new(&b[b.iter().rposition(|&c| c == b'/').map_or(0, |i| i+1)..])
}
`

const fixtureGlobRuntime = `
pub(crate) fn glob(paths: &[&[u8]], magic: bool) -> (crate::go_slice::Slice<crate::go_string::Str>, FIXTURE_ERROR) {
    use crate::go_slice::Slice;
    use crate::go_string::Str;
    if paths.is_empty() {
        return (Slice::default(), None);
    }
    if !magic {
        return (Slice::literal(vec![Str::new(paths[0])]), None);
    }
    // filepath.Glob with wildcards appends results one at a time. Keep the
    // corresponding capacity sequence, not a single make or bulk append.
    let mut out = Slice::default();
    for p in paths {
        out = out.append_values(vec![Str::new(p)], 16, true);
    }
    (out, None)
}
`
