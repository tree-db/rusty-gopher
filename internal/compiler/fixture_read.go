package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const fileReadSource = "os/file.go"
const fileReadSHA = "85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"

func (e Emitter) fixtureReadFile(n *ast.CallExpr, s *ast.SelectorExpr, p *types.Package) string {
	f, ok := e.p.Info.ObjectOf(s.Sel).(*types.Func)
	if !ok || p != f.Pkg() || p.Path() != "os" || f.Name() != "ReadFile" ||
		len(n.Args) != 1 || e.c.testFixtureDir == "" || e.c.heapClasses == "" {
		e.reject(n, "os.ReadFile requires an explicit captured test fixture directory and pinned Go append profile")
	}
	e.c.usesSlice = true
	e.c.usesFixtureRead = true
	path := e.eval(n.Args[0], types.Typ[types.String])
	missing := e.newTextError("crate::go_string::Str::new(&_g_fixture_err)")
	scope := e.newTextError("crate::go_string::Str::new(b\"path is outside the captured regular fixture directory\")")
	return "{ let _g_fixture_path = " + path + "; if !crate::go_slice::is_regular_fixture_path(_g_fixture_path.bytes(), crate::go_fixtures::ROOT) { " +
		"(crate::go_slice::Slice::<u8>::default(), " + scope + ") " +
		"} else { match crate::go_fixtures::fixture(_g_fixture_path.bytes()) { " +
		"Some(v) => (crate::go_slice::Slice::regular_fixture(v), <" + e.errorType() + ">::default()), " +
		"None => { let mut _g_fixture_err = b\"open \".to_vec(); _g_fixture_err.extend_from_slice(_g_fixture_path.bytes()); " +
		"_g_fixture_err.extend_from_slice(b\": no such file or directory\"); " +
		"(crate::go_slice::Slice::<u8>::default(), " + missing + ") } } } }"
}

func (c *Compiler) stampFixtureRead() {
	env := exec.Command("go", "env", "GOROOT")
	env.Dir = c.root
	root, err := env.Output()
	if err != nil {
		fail("fixture-file-profile", err.Error())
	}
	src, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "src", fileReadSource))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(src)) != fileReadSHA {
		fail("fixture-file-profile", "Go source differs: "+fileReadSource)
	}
	c.files["go2rust-fixture-read.json"] = []byte(fmt.Sprintf(`{"profile":%q,"source":%q,"sha256":%q,"namespace":"captured regular fixture files only","ambient_os_access":false}`+"\n", heapMode, fileReadSource, fileReadSHA))
}

const fixtureReadRuntime = `
pub(crate) fn is_regular_fixture_path(path: &[u8], root: &[u8]) -> bool {
    path.strip_prefix(root).and_then(|p| p.strip_prefix(b"/")).is_some_and(|leaf| {
        !leaf.is_empty() && leaf != b"." && leaf != b".." && !leaf.contains(&b'/') && !leaf.contains(&0)
    })
}

// The file is a captured regular fixture: stat size equals the byte count,
// and its first read fits in max(size+1,512). The next read reaches EOF.
// Go returns a non-nil writable data slice even when the file is empty.
impl Slice<u8> {
    pub(crate) fn regular_fixture(src: &[u8]) -> Self {
        let len = src.len();
        let cap = len.checked_add(1).expect("fixture too large").max(512);
        let mut bytes = vec![0; cap];
        bytes[..len].copy_from_slice(src);
        Self { store: Some(Rc::new(RefCell::new(bytes))), off: 0, len, cap }
    }
}
`
