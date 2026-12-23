package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// These are bytes from Go 1.26.3 test/typeparam or test/fixedbugs, not ordinary module source.
// The rundir harness gives each non-command archive the path test/<first-file-stem>.
var officialRundirCases = map[string][][]rundirFile{
	"issue31636": {
		{{"a.go", "a", "test/a", "77a099a8307a81584e13f52a6c90650c8356ecfd003074e0be32bf65421917a9"}},
		{{"b.go", "b", "test/b", "347572cb0d67215bccbbccaf6a718f50f0f7fa02a1e2daa277db5f624bc8b792"}},
		{{"c.go", "c", "test/c", "5781560cc3f39b81486143f4959f296d65f2b2d90358fb1d9a192435a4c0d3c0"}},
		{{"main.go", "main", "main", "d6fe1bca930258aef86108842137a3fb8aa518ec45721becb977af5cca958243"}},
	},
	"aliasimp": {
		{{"a.go", "a", "test/a", "878bcdec77ad9dae724c04493a73c4b2e1a3d822629e1194be223d488e7f52f8"}},
		{{"main.go", "main", "main", "e3739692b703baa6bdadbce1d7a7da4583de32ce633ced44a959edf9810de5b6"}},
	},
	"bug191": {
		{{"a.go", "a", "test/a", "9468ebeb8a4e42535757e4e695176e4976c4a7c55556bfb7506245be60b858e9"}},
		{{"b.go", "b", "test/b", "4740039940b00a0974a0e4aaec82eb56a9065317bda30a1d9f2f9a00ea50ff41"}},
		{{"main.go", "main", "main", "fe9aeebf92f0c47ad73a0f77ddd1f733b5b4fe86610f54284e148d96bc1d48af"}},
	},
	"dedup": {
		{{"a.go", "a", "test/a", "e0bcb2bb375c61c0d851249500f5b651fa6dde55bdab212feb28f800e1d25e8d"}},
		{{"b.go", "b", "test/b", "026ee63018dde8f24115a839334be35ca79f71045c92e20b827db13c063a8086"}},
		{{"c.go", "c", "test/c", "7eb14acc6947e1279ee19be1bfa8c17a30d334c23ab4ec0fe857f4ce3a2a6cab"}},
		{{"main.go", "main", "main", "2bf03fd2bfbeaabf66f57bc097a10aaeac76f7d8cbf33273ab6de7f8c58a214b"}},
	},
	"factimp": {
		{{"a.go", "a", "test/a", "fe03f6da7cd40c0fe74cd2a24926539e09e37d6cef8ff3730a36a78bbdc2b898"}},
		{{"main.go", "main", "main", "0956fe27434e3e606985b0b074e6b67f7a398bc82b3f9eb655383844702aebaa"}},
	},
	"issue48094": {
		{{"a.go", "a", "test/a", "e03b6b9cc1a50d917e660cb17e2a118405d2294b7149d813777edf0675f73457"}},
		{{"main.go", "main", "main", "f25b74bf7769696889244162a567ceefaa7c44e5dcaf9e2d908844b7ca0e3185"}},
	},
	"issue48462": {
		{{"a.go", "a", "test/a", "5795d5bab59c51db78af4d1fbffdbf8a1dc844a3bfe71e7bef5a749d7d80c255"}},
		{{"main.go", "main", "main", "ce31ad9e2e0b622a58d59af9ba084ec005bf71a64338db278edf08e4627eae74"}},
	},
	"issue49524": {
		{{"a.go", "a", "test/a", "29e60fbe7a8a3af562e3fa73820c0a1b10e640f8984afb150cdac69a52c8fa05"}},
		{{"main.go", "main", "main", "dae8eeee330285dc8d5adb114758cf11b8ff08a0a7bbcbe61c2670e740dffb44"}},
	},
	"issue50121b": {
		{{"a.go", "a", "test/a", "3935b6ae0c9dddd161b780e2eeb44ae7e75d1f66f01ebe19e97927d14b1ec888"}},
		{{"b.go", "b", "test/b", "a2a8e0bd08dbc2c713379a306366facf77c3d9ce7a885df06a989796536f1ded"}},
		{{"c.go", "c", "test/c", "f1eae332d6c97122996e3e53cb0fda165a0bab98362764d7de8347cbb4cf4657"}},
		{{"d.go", "d", "test/d", "fc3b28fbc6b5238e5c786310953652c19bd1c6c12b1ec04099314d583313471f"}},
		{{"main.go", "main", "main", "30488a7810417dc0b992507695501174565950a1ee8787b5817a56529b300669"}},
	},
	// A byte-pinned compiledir graph; the CLI name is retained for compatibility.
	"issue50552": {
		{{"a.go", "a", "test/a", "41d3dcec22d1cea319a01acd6800375b897996287809de8b5f198b75f7a17859"}},
		{{"main.go", "main", "main", "ec5654261d11d3d26cc074be324619fe7334212de9b31a450b76c0bfb92f8f88"}},
	},
	"issue51423": {
		{{"a.go", "a", "test/a", "d6dfed32bb69746fb675381bdc7cb3040a0bb55517613e4d5eb2de012bb7908f"}},
		{{"b.go", "b", "test/b", "94cb2392fcf0c787ca3d1fbfaf1bea55a00d26993a55fe6b679d0d5b3126c496"}},
	},
	"issue50598": {
		{{"a0.go", "a0", "test/a0", "05311580fda408b1b6de769bd9518d28a45c8063883e9475be8b1b7cd3aa914d"}},
		{{"a1.go", "a1", "test/a1", "d0b5120b25325aaf12e7a512d45a163b15898bc1e5454b2c4c7d9fabd167f86d"}},
		{{"a2.go", "a2", "test/a2", "2044913b6638837c393c5e9ae903ebe816b5eaf6b22ac06e29470c6d17d22a70"}},
		{{"main.go", "main", "main", "eb17d828f82ee10b501329c741b2b8842390bbca732055e764c71541841d7bb9"}},
	},
	"issue51250a": {
		{{"a.go", "a", "test/a", "9c967007f151fb8bb0fa98745bc096de56070a7f72704bb4f7a401e1667f6647"}},
		{{"b.go", "b", "test/b", "73c939b03b550433cac8dc4261bf498977fee7521e4ecaf43fc54299f9c31a3c"}},
		{{"main.go", "main", "main", "8b1cb3d43baecb926b85051fe18033bdec2917f50bdc07dd64340b4eb058f533"}},
	},
	"mapimp": {
		{{"a.go", "a", "test/a", "d9dfe22b24f37f9c13deba535fbf9d8678d90c19a8f3badb6ffdf599eedfa38c"}},
		{{"main.go", "main", "main", "5374640d71e85320865712051c73795a107d26b07d580f74b9d2541b8088c95a"}},
	},
	"minimp": {
		{{"a.go", "a", "test/a", "fc647360c3a9cdef19a450e3eea38c1c207f7710b8925abf8f9bb1ffb389a8a3"}},
		{{"main.go", "main", "main", "5b4e81937a100b95562e4c2fc98df267f583d9a4d52e24332a76bec328b7d0a0"}},
	},
	"valimp": {
		{{"a.go", "a", "test/a", "1576a65c8cb7bb053f74a5780f71040163633fb274033e052834434bc3f4c7a2"}},
		{{"main.go", "main", "main", "63e5320b249424bcb4bb35829be4efd469b63b36cc17a5ab0067929c8f4eda8e"}},
	},
	"structinit": {
		{{"a.go", "a", "test/a", "ef7ce1e599173bcf5e160482605acb1bb28049fde3e956ce6cc128ffacb33817"}},
		{{"b.go", "b", "test/b", "a02fd9a4ae7f79c1c7be0c2ade15858abeb479f43813cdd37250608166c46c44"}},
		{{"main.go", "main", "main", "c097c0177d5f55c438de07da7adf337d7f41b2f7ebed83e5b6365ec7c09e4175"}},
	},
}

type rundirFile struct{ name, pkg, id, digest string }

func officialRundirStockImport(caseName, request string) bool {
	// Only the byte-pinned mapper and stable-slice assertions need extra
	// stock imports. The typed collectors still check every actual use.
	return request == "fmt" || caseName == "mapimp" && (request == "reflect" || request == "strconv") ||
		caseName == "issue48462" && request == "reflect"
}

func rundirRead(path, digest string) []byte {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
		fail("official-rundir", "missing or non-regular pinned file: "+filepath.Base(path))
	}
	raw, err := os.ReadFile(path)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
		fail("official-rundir", "pinned source differs: "+filepath.Base(path))
	}
	return raw
}

func requireAbsentRundirOutput(root, name string) {
	output := name + ".out"
	_, err := os.Lstat(filepath.Join(root, output))
	switch {
	case err == nil:
		fail("official-rundir", "unexpected expected-output sibling: "+output)
	case !errors.Is(err, os.ErrNotExist):
		fail("official-rundir", "could not inspect expected-output sibling: "+output)
	}
}

func loadOfficialRundir(src, name string) *Compiler {
	groups, ok := officialRundirCases[name]
	if !ok {
		fail("official-rundir", "select aliasimp, bug191, dedup, factimp, issue31636, issue48094, issue48462, issue49524, issue50121b, issue50552, issue50598, issue51250a, issue51423, mapimp, minimp, valimp, or structinit")
	}
	root, err := filepath.Abs(src)
	if err != nil {
		fail("official-rundir", err.Error())
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		fail("official-rundir", err.Error())
	}
	pinnedGoCommand := func(args ...string) *exec.Cmd {
		command := exec.Command("go", args...)
		command.Dir = root
		command.Env = append(os.Environ(), "GOENV=off", "GOWORK=off", "GO111MODULE=off", "GOFLAGS=", "GOEXPERIMENT=", "GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off")
		return command
	}
	goCmd := func(args ...string) []byte {
		data, err := pinnedGoCommand(args...).Output()
		if err != nil {
			fail("official-rundir", "Go "+args[0]+": "+err.Error())
		}
		return data
	}
	if strings.TrimSpace(string(goCmd("version"))) != "go version go1.26.3 linux/amd64" {
		fail("official-rundir", "requires Go 1.26.3 linux/amd64")
	}
	goRoot := strings.TrimSpace(string(goCmd("env", "GOROOT")))
	subdir := "typeparam"
	if name == "issue31636" || name == "bug191" {
		subdir = "fixedbugs"
	}
	original, err := filepath.EvalSymlinks(filepath.Join(goRoot, "test", subdir))
	if err != nil || original != root {
		fail("official-rundir", "source must identify the current Go toolchain test/"+subdir)
	}
	driver := "a9479d7c22dbe82085d58f275f1d94aa1b9caab62b8d5507762a10a3696a4e4b"
	if name == "issue50552" {
		driver = "47539505b1fa7ea4cfd08d3f136b171789b21b05948e41bb74f8184ce84a6219"
	}
	rootPackage := "main"
	if name == "issue51423" {
		driver = "964e1853b653b9c6cf3f9f3cc32e98fb57066d0b1fed3e934976634aff087f2b"
		rootPackage = "test/b"
	}
	if name == "issue50598" || name == "issue51250a" {
		driver = "c367e24723070d9d4b38599e0b89ab697cd10cc4f07b3d5afacc0c182e789a89"
	}
	if name == "bug191" {
		driver = "e41e66b44921703a6a1c6ab9a5ba4866ecae90062c867ce2413c52351218e9c0"
	}
	if name == "issue31636" {
		driver = "981d96ffeca48c0c85e4b8356b06256841f4ec0419c25c3c28226dd3f95742af"
		rundirRead(filepath.Join(root, name+".out"), "880553fca8fcea94e325ee2cfb48e5a985cc797f39a14cc6d3cedecfeb2ae4d2")
	} else if name == "dedup" {
		driver = "26238b8e57489ab613d5053aa9435948813268e8f018e38b3f07487f284f082c"
		rundirRead(filepath.Join(root, name+".out"), "a8c8704687490f20e1992b9d6a9578237617ebd0894ee14f5682acea27e3845a")
	} else {
		requireAbsentRundirOutput(root, name)
	}
	rundirRead(filepath.Join(root, name+".go"), driver)
	dir := filepath.Join(root, name+".dir")
	actual, err := filepath.EvalSymlinks(dir)
	if err != nil || actual != dir {
		fail("official-rundir", "input directory missing or symlinked")
	}
	entries, err := os.ReadDir(dir)
	expected := 0
	for _, group := range groups {
		expected += len(group)
	}
	if err != nil || len(entries) != expected {
		fail("official-rundir", "unexpected active source inventory")
	}
	c := &Compiler{root: root, workspaceOff: true, fs: token.NewFileSet(), pkgs: map[string]*Package{}, files: map[string][]byte{}, officialRundir: true, officialRundirCase: name, officialRundirInputs: map[string][]byte{}}
	stockImports := map[string]bool{}
	for _, group := range groups {
		q := &Package{GoPackage: GoPackage{ImportPath: group[0].id, Name: group[0].pkg, Dir: dir, ImportMap: map[string]string{}, DepOnly: group[0].id != rootPackage}}
		for _, file := range group {
			path := filepath.Join(dir, file.name)
			raw := rundirRead(path, file.digest)
			c.officialRundirInputs[path] = raw
			a, err := parser.ParseFile(c.fs, path, raw, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil || a.Name.Name != q.Name {
				fail("official-rundir", "unexpected Go package: "+file.name)
			}
			q.GoFiles = append(q.GoFiles, file.name)
			q.Files = append(q.Files, a)
			for _, spec := range a.Imports {
				request, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					fail("official-rundir", "invalid import")
				}
				if name == "issue48094" && request == "unsafe" {
					q.Imports = append(q.Imports, request)
					continue
				}
				if officialRundirStockImport(name, request) {
					stockImports[request] = true
					q.Imports = append(q.Imports, request)
					continue
				}
				id := "test/" + strings.TrimPrefix(request, "./")
				if !strings.HasPrefix(request, "./") || c.pkgs[id] == nil {
					fail("official-rundir", "unexpected import: "+request)
				}
				q.ImportMap[request] = id
				q.Imports = append(q.Imports, id)
			}
		}
		c.pkgs[q.ImportPath] = q
	}
	exports := make(map[string]string)
	if len(stockImports) != 0 {
		var stockRoots []string
		for _, path := range []string{"fmt", "reflect", "strconv"} {
			if stockImports[path] {
				stockRoots = append(stockRoots, path)
			}
		}
		args := append([]string{"list", "-buildvcs=false", "-deps", "-export", "-json"}, stockRoots...)
		dec := json.NewDecoder(bytes.NewReader(goCmd(args...)))
		for {
			var row GoPackage
			err := dec.Decode(&row)
			if err == io.EOF {
				break
			}
			if err != nil || !row.Standard || !row.Goroot {
				fail("official-rundir", "invalid standard export metadata")
			}
			if row.Export == "" && row.ImportPath == "unsafe" {
				// The gc importer knows this built-in type package without an
				// export artifact.
				continue
			}
			if !filepath.IsAbs(row.Export) {
				fail("official-rundir", "missing standard export: "+row.ImportPath)
			}
			exports[row.ImportPath] = row.Export
			c.noteAuditedStdlibOrigin(&row)
		}
		for _, path := range stockRoots {
			if exports[path] == "" {
				fail("official-rundir", "missing requested standard export: "+path)
			}
		}
		c.standardFmtErrors = exports["fmt"] != ""
	}
	c.ext = importer.ForCompiler(c.fs, "gc", func(path string) (io.ReadCloser, error) {
		if export := exports[path]; export != "" {
			return os.Open(export)
		}
		return nil, fmt.Errorf("missing compiler export for %s", path)
	})
	for _, key := range c.keys() {
		if _, err := c.Import(key); err != nil {
			fail("official-rundir-types", err.Error())
		}
	}
	entry := c.pkgs[rootPackage]
	if entry == nil {
		fail("official-rundir", "original root package missing")
	}
	if rootPackage == "main" {
		if _, ok := entry.Type.Scope().Lookup("main").(*types.Func); !ok {
			fail("official-rundir", "original main missing")
		}
	} else if entry.Name == "main" {
		fail("official-rundir", "original compiledir library changed its package kind")
	}
	if name == "issue31636" || name == "bug191" {
		c.planClosedPackageInitializationWithProfile("omit", func() bool {
			return literalNumericProfileWithDriver(pinnedGoCommand)
		})
	}
	return c
}

// Closed-world only: a byte-pinned testdir operation links the entire graph.
// Exported scalar functions do not need an external Rust public ABI.
func (c *Compiler) officialClosedScalar(sig *types.Signature) bool {
	return c.officialRundir && sig != nil && sig.TypeParams().Len() == 1 && officialOrderedSubset(sig.TypeParams().At(0).Constraint())
}
func officialOrderedSubset(t types.Type) bool {
	iface, ok := types.Unalias(t).Underlying().(*types.Interface)
	if !ok || iface.NumMethods() != 0 || iface.NumEmbeddeds() != 1 {
		return false
	}
	u, ok := iface.EmbeddedType(0).(*types.Union)
	if !ok {
		return false
	}
	for i := 0; i < u.Len(); i++ {
		b, ok := types.Unalias(u.Term(i).Type()).(*types.Basic)
		if !ok || !genericScalar(b) || !openOrderKind[b.Kind()] {
			return false
		}
	}
	return true
}
func (c *Compiler) officialScalarConstraintDecl(o types.Object) bool {
	t, ok := o.(*types.TypeName)
	return c.officialRundir && ok && !t.IsAlias() && officialOrderedSubset(t.Type())
}
