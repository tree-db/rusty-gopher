package compiler

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const liveFileErrnoGoSHA = "2d96a92f48c420b427f48090663c854672433142fe7c6f7d67638e1e7113a173"

// The opted-in Linux/amd64 descriptor translator uses Go's own stable
// errno spelling, not host/localized libc strings or hard-coded messages
// for only the few expected successful descriptors.
func exactLiveFileErrnoTable(goroot string) string {
	const rel = "syscall/zerrors_linux_amd64.go"
	path := filepath.Join(goroot, "src", filepath.FromSlash(rel))
	input, err := os.ReadFile(path)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(input)) != liveFileErrnoGoSHA {
		fail("stdlib-profile", "live descriptor errors require exact Go 1.26.3 "+rel)
	}
	m, err := parser.ParseFile(token.NewFileSet(), path, input, 0)
	if err != nil || m.Name.Name != "syscall" {
		fail("stdlib-profile", "cannot read exact Go errno table")
	}
	records := make(map[int64]string)
	found := false
	for _, decl := range m.Decls {
		d, _ := decl.(*ast.GenDecl)
		if d == nil || d.Tok != token.VAR {
			continue
		}
		for _, spec := range d.Specs {
			v, _ := spec.(*ast.ValueSpec)
			if v == nil || len(v.Names) != 1 || v.Names[0].Name != "errors" {
				continue
			}
			if found || len(v.Values) != 1 {
				fail("stdlib-profile", "ambiguous exact Go errno table")
			}
			s, _ := v.Values[0].(*ast.CompositeLit)
			if s == nil {
				fail("stdlib-profile", "malformed exact Go errno table")
			}
			for _, raw := range s.Elts {
				entry, _ := raw.(*ast.KeyValueExpr)
				if entry == nil {
					fail("stdlib-profile", "malformed exact Go errno entry")
				}
				a, _ := entry.Key.(*ast.BasicLit)
				b, _ := entry.Value.(*ast.BasicLit)
				if a == nil || b == nil || a.Kind != token.INT || b.Kind != token.STRING {
					fail("stdlib-profile", "wrong exact Go errno entry types")
				}
				number, ne := strconv.ParseInt(a.Value, 10, 32)
				msg, me := strconv.Unquote(b.Value)
				if _, dup := records[number]; dup || ne != nil || me != nil || number <= 0 || msg == "" ||
					bytes.IndexByte([]byte(msg), 0) != -1 {
					fail("stdlib-profile", "unsupported exact Go errno table entry")
				}
				records[number] = msg
			}
			found = true
		}
	}
	if !found || len(records) < 100 || records[29] != "illegal seek" {
		fail("stdlib-profile", "incomplete exact Go errno profile")
	}
	keys := make([]int64, 0, len(records))
	for n := range records {
		keys = append(keys, n)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	var out strings.Builder
	out.WriteString("const GO_AMD64_ERRNO_TABLE: &[(i32, &str)] = &[\n")
	for _, n := range keys {
		fmt.Fprintf(&out, "(%d,%s),\n", n, quote(records[n]))
	}
	out.WriteString("];\n")
	return out.String()
}
