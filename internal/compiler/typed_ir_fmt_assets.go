package compiler

import (
    _ "embed"
    "crypto/sha256"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "regexp"
    "runtime"
    "strconv"
    "strings"
)

//go:embed runtime/go_fmt_scalar.rs
var typedIRFmtScalarRust string

// Materialize one reusable pure Rust scalar fmt runtime. The existing
// authenticated Go shortest-float port is shared byte-for-byte; its
// Dragonbox table comes from the same pinned toolchain as the legacy
// provider. Go's actual strconv.IsPrint predicate generates a compact
// sorted Unicode table at translation, not at generated execution.
func typedIRFmtRuntimeAssets(c *Compiler)([]byte,error){
    // IsPrint comes from the actual compiler's Go standard library;
    // verifying only a separately selected GOROOT would not pin it.
    if runtime.Version()!="go1.26.3"{return nil,fmt.Errorf("typed fmt runtime requires compiler built by go1.26.3 (found %s)",runtime.Version())}
    root:=c.heapGoRoot
    if root==""{
        cmd:=exec.Command("go","env","GOROOT");cmd.Dir=c.root
        if c.workspaceOff{cmd.Env=append(os.Environ(),"GOWORK=off")}
        raw,err:=cmd.Output();if err!=nil{return nil,fmt.Errorf("typed fmt runtime: locate pinned Go root: %w",err)}
        root=strings.TrimSpace(string(raw))
    }
    // Stock library implementation version, not a restriction or
    // certificate on the user's Go source code.
    sources:=map[string]string{
        "fmt/format.go":"a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
        "fmt/print.go":"57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
        "internal/fmtsort/sort.go":"46d972102d8d6900ce8d1eb24be5c8ee92f6a0a8c78aed946292ecb50ff6a81b",
        "internal/strconv/ftoa.go":"2c12d1c3a17b9a978266a7c761862a4be8dd1f2fae14ad5bbdf6ff2dd8f3493d",
        "internal/strconv/ftoadbox.go":"131ede3bec4e39c5737c83fc074401bf22fa4e03b2038c972a039310f1f7dfb3",
        "internal/strconv/math.go":"88db7fb281cdfab21f657eab8b37af131f23d822977c7e71bc753ffc5aec0145",
        "internal/strconv/pow10tab.go":"1c4356efc589a293b12b6af86f0fca7a88d139d01876ba98306cc1aae2e19ab4",
    }
    const tab="internal/strconv/pow10tab.go"
    var tableSource []byte
    for rel,sum:=range sources{
        bytes,err:=os.ReadFile(filepath.Join(root,"src",rel))
        if err!=nil||fmt.Sprintf("%x",sha256.Sum256(bytes))!=sum{
            return nil,fmt.Errorf("typed fmt stock runtime toolchain source differs: %s",rel)
        }
        if rel==tab{tableSource=bytes}
    }
    re:=regexp.MustCompile(`(?m)^\s+\{(0x[0-9a-f]{16}), (0x[0-9a-f]{16})\}, // 1e-?[0-9]+ \* 2\*\*-?[0-9]+$`)
    rows:=re.FindAllSubmatch(tableSource,-1)
    if len(rows)!=696{return nil,fmt.Errorf("typed fmt stock Dragonbox table size differs")}
    var out strings.Builder
    out.WriteString(typedIRFmtScalarRust)
    out.WriteString("\n")
    out.WriteString(goShortestFloatRust)
    out.WriteString("\nconst GO_SHORTEST_FLOAT_DBOX_TABLE: [(u64,u64);696] = [\n")
    for _,r:=range rows{fmt.Fprintf(&out,"    (%s,%s),\n",r[1],r[2])}
    out.WriteString("];\n")
    out.WriteString("\nconst GO_FMT_PRINT_RANGES: &[(u32,u32)] = &[\n")
    begin:=rune(-1)
    for r:=rune(0);r<=0x110000;r++{
        yes:=r<=0x10ffff&&strconv.IsPrint(r)
        if yes&&begin<0{begin=r}
        if !yes&&begin>=0{fmt.Fprintf(&out,"    (0x%x,0x%x),\n",begin,r-1);begin=-1}
    }
    out.WriteString("];\n")
    return []byte(out.String()),nil
}
