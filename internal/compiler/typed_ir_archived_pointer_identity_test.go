package compiler

import (
	"bytes"
	"go/token"
	"go/types"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const archivePointerTestBase = `package base
import u "unsafe"
type Probe int
func Equal(a,b *Probe) bool {return u.Pointer(a)==u.Pointer(b)}
func Different(a,b *Probe) bool {return (u.Pointer(a))!=(u.Pointer(b))}
func Observe() {
	a,b:=Probe(19),Probe(19)
	p,q:=&a,&b
	var n,m *Probe
	println(Equal(p,p),Equal(p,q),Equal(n,m),Equal(n,p),Different(p,q),Different(n,m))
}
`
const archivePointerTestMiddle = `package middle
import "example.test/base"
func Observe(){base.Observe()}
`
const archivePointerTestMain = `package main
import "example.test/middle"
func main(){middle.Observe()}
`

func TestTypedIRArchivedPointerIdentity(t *testing.T) {
	if runtime.Version() != "go1.26.3" || (runtime.GOOS != "linux" && runtime.GOOS != "darwin") {
		t.Skip("ordinary archived source uses pinned Go1.26.3 Unix SDK")
	}
	archiveTestProfile(t)
	rows := []struct{ name, base, want string }{
		{"ordinary_pair", archivePointerTestBase, ""},
		{"non_direct_conversion", strings.Replace(archivePointerTestBase, "u.Pointer(a)==u.Pointer(b)", "u.Pointer(a)==u.Pointer((*int)(b))", 1), "unproved selected source import"},
		{"distinct_named_pointee", strings.Replace(archivePointerTestBase, "func Equal(a,b *Probe) bool {return u.Pointer(a)==u.Pointer(b)}", "type Other int\nfunc Equal(a,b *Probe) bool {q:=(*Other)(b);return u.Pointer(a)==u.Pointer(q)}", 1), "pointer operands require identical ordinary pointers"},
		{"single_projection", strings.Replace(archivePointerTestBase, "u.Pointer(a)==u.Pointer(b)", "u.Pointer(a)==nil", 1), "other checked unsafe use"},
		{"nonimmediate", strings.Replace(archivePointerTestBase, "return u.Pointer(a)==u.Pointer(b)", "x:=u.Pointer(a);return x==u.Pointer(b)", 1), "other checked unsafe use"},
		{"other_member", archivePointerTestBase + "\nfunc Layout(a *Probe) uintptr {return u.Sizeof(a)}\n", "other checked unsafe use"},
		{"stored_type", archivePointerTestBase + "\nvar stored u.Pointer\n", "other checked unsafe use"},
		{"foreign_use", archivePointerTestBase + "\nfunc Other(a *Probe) uintptr {return uintptr(u.Pointer(a))}\n", "other checked unsafe use"},
		{"blank", strings.ReplaceAll(strings.Replace(archivePointerTestBase, `u "unsafe"`, `_ "unsafe"`, 1), "u.Pointer(", "("), "unproved selected source import"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			app := archiveTestMakeFixture(t, archiveTestVariation{base: row.base, middle: archivePointerTestMiddle, main: archivePointerTestMain})
			goexe := filepath.Join(t.TempDir(), "stock")
			if out, err := typedIRGoCommand(app, "build", "-p=2", "-mod=readonly", "-buildvcs=false", "-o", goexe, ".").CombinedOutput(); err != nil {
				t.Fatalf("not an independently Go-valid application: %v\n%s", err, out)
			}
			native := exec.Command(goexe)
			native.Dir = t.TempDir()
			native.Env = []string{"PATH=", "LANG=C"}
			var stdout, stderr bytes.Buffer
			native.Stdout, native.Stderr = &stdout, &stderr
			if err := native.Run(); err != nil || stdout.Len() != 0 {
				t.Fatalf("different actual stock status/stdout: %v %q", err, stdout.Bytes())
			}
			p, err := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
			if row.want != "" {
				if p != nil || err == nil || !strings.Contains(err.Error(), row.want) {
					t.Fatalf("unexpected source refusal: p=%t %v", p != nil, err)
				}
				return
			}
			if err != nil || p == nil || stderr.String() != "true false true false true false\n" {
				t.Fatalf("different actual oracle/archive admission: %v %q", err, stderr.Bytes())
			}
			plan := p.archiveSource.archivedPointerIdentity()
			donor := p.Compiler.pkgs["example.test/base"]
			if plan == nil || len(plan.pairs) != 2 || len(plan.sourceSites()) != 2 || !p.archiveSource.ownsArchivedPointerImport(donor, types.Unsafe) ||
				p.archiveSource.ownsArchivedPointerImport(p.Compiler.pkgs["example.test/middle"], types.Unsafe) {
				t.Fatal("different exact checked pointer ownership")
			}
			for expr, pair := range plan.pairs {
				original := expr.X
				expr.X = expr.Y // same checked pointer type, different actual use
				_, _, hit, stale := plan.operands(donor, expr)
				expr.X = original
				if !hit || stale == nil {
					t.Fatal("accepted stale same-type source retarget")
				}
				prior := donor.Info.Uses[pair.a.value]
				donor.Info.Uses[pair.a.value] = pair.y
				_, _, hit, stale = plan.operands(donor, expr)
				donor.Info.Uses[pair.a.value] = prior
				if !hit || stale == nil {
					t.Fatal("accepted a stale same-type checked source object")
				}
				if _, _, hit, stale = plan.operands(donor, expr); !hit || stale != nil {
					t.Fatalf("unchanged checked comparison failed after restoring witness: %v", stale)
				}
			}

			if err = p.checkSourceSnapshot(); err != nil {
				t.Fatal(err)
			}
			interfaces, _, err := typedIRErrorsJoinPrepareOrdinary(p)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, fn := range p.Functions {
				if p.Packages[fn.Package].Source != donor {
					continue
				}
				for _, block := range fn.Blocks[1:] {
					for _, ins := range block.Instrs {
						if ins.Op != IRBinary || ins.Token != token.EQL && ins.Token != token.NEQ {
							continue
						}
						for _, v := range ins.Inputs {
							if typ, e := irInterfaceValueType(p, fn, v); e != nil || !typedIRArchivedPointerPointee(donor.Type, typ) {
								t.Fatalf("nonordinary pointer input: %v %v", typ, e)
							}
						}
						count++
					}
				}
			}
			if count != 2 {
				t.Fatalf("different ordinary equality census: %d", count)
			}
			if err = emitTypedIRWithDiagnostics(p, interfaces, nil); err != nil {
				t.Fatal(err)
			}
			var body []byte
			for path, raw := range p.Compiler.files {
				if strings.HasSuffix(path, "/@modules/example.test/base@v1.0.0/same.rs") {
					body = raw
					break
				}
			}
			if bytes.Count(body, []byte(".same(")) != 2 || bytes.Contains(body, []byte("unsafe")) {
				t.Fatal("missing existing ordinary identity lowering or unsafe Rust admitted")
			}
		})
	}
}
