package compiler

import (
    "bytes"
    "os"
    "path/filepath"
    "reflect"
    "strings"
    "testing"
)

// Ordinary repeated direct calls each obtain their own zero local Buffer.
// No backing-slice alias, capacity, escaped receiver, or new method.
const typedIRNonEntryLocalBytesBufferProgram = `package main
import "bytes"
func build(s string) string {
    var b bytes.Buffer
    b.WriteString(s)
    return b.String()
}
func main(){println(build("alpha"),build("β"))}
`

func TestTypedIROrdinaryNonEntryLocalBytesBufferSource(t *testing.T) {
    typedIRFlagOrdinaryRequireProfile(t)
    for _,readable:=range []bool{false,true}{
        layout:="default";if readable{layout="readable"}
        t.Run(layout,func(t *testing.T){
            dir:=t.TempDir()
            for n,raw:=range map[string]string{"go.mod":"module example.test/non_entry_zero_buffer\n\ngo 1.26.3\n","main.go":typedIRNonEntryLocalBytesBufferProgram}{
                if e:=os.WriteFile(filepath.Join(dir,n),[]byte(raw),0600);e!=nil{t.Fatal(e)}
            }
            before:=typedIRFlagOrdinaryTree(t,dir)
            p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
            p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
            q,s,e:=typedIRErrorsJoinPrepareOrdinary(p)
            if e!=nil||q==nil||s==nil||s.bytesProvider==nil||s.bytesProvider.buffer==nil{t.Fatal("actual canonical non-entry Buffer source owner",e)}
            r:=s.bytesProvider.buffer
            if r.frame==p.Function(p.Entry)||r.frame.Decl==nil||r.frame.Decl.Name.Name!="build"||
                len(r.slots)!=1||len(r.sites)!=2||!r.revalidate()||
                !s.bytesProvider.ownsStandardImport(r.source.Type,r.owner.stock)||!q.standardUses[r.source.Type][r.owner.stock]{
                t.Fatal("different exact non-entry local Buffer source/ownership proof")
            }
            methods:=map[string]int{}
            for _,site:=range r.sites{methods[site.method.Name()]++}
            if methods["WriteString"]!=1||methods["String"]!=1{t.Fatal("different exact non-entry method roster",methods)}
            // Tamper only with a copied observed physical direct call receipt;
            // do not execute the target or create a dormant error branch.
            entry:=p.Function(p.Entry);var direct *IRInstr
            for bi:=1;bi<len(entry.Blocks);bi++{for i:=range entry.Blocks[bi].Instrs{
                op:=&entry.Blocks[bi].Instrs[i]
                if op.Op==IRCall&&op.Instance==r.frame.Instance&&op.Symbol==r.frame.Symbol{if direct==nil{direct=op}}
            }}
            if direct==nil{t.Fatal("missing exact direct entry call")}
            old:=direct.Instance;direct.Instance=0
            refused:=!r.revalidate();direct.Instance=old
            if !refused||!r.revalidate(){t.Fatal("different copied direct instance refusal/restoration")}
            if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary non-entry Buffer source emission",e)}
            actual:=p.Compiler.files["src/go/main.rs"]
            if len(p.Compiler.manifest)!=1||p.Compiler.manifest[0].Go!="main.go"||
                bytes.Count(actual,[]byte("buf.load().view(Some(off.load()), None, None).to_vec()"))!=1||
                bytes.Count(actual,[]byte("last.store(0i8);"))!=1||
                bytes.Count(actual,[]byte("data.extend_from_slice(&arguments.0)"))!=1||
                !reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){
                t.Fatal("different actual ordinary non-entry Buffer output or original source")
            }
            t.Logf("ACTUAL_NONENTRY_LOCAL_BUFFER_SOURCE layout=%s unique_frame=1 bound=2 direct_control=1 no_runtime",layout)
        })
    }
}

func TestTypedIROrdinaryNonEntryLocalBytesBufferRefusesUnownedSource(t *testing.T){
    typedIRFlagOrdinaryRequireProfile(t)
    const prefix="package main\nimport \"bytes\"\n"
    for _,tc:=range []struct{name,body string}{
        {"two-owning-frames","func helper(s string)string{var b bytes.Buffer;b.WriteString(s);return b.String()};func main(){var b bytes.Buffer;b.WriteString(\"main\");println(b.String(),helper(\"other\"))}"},
        {"retained-owner-function","func build(s string)string{var b bytes.Buffer;b.WriteString(s);return b.String()};func main(){f:=build;println(f(\"ok\"))}"},
        {"returned-byte-alias","func build()[]byte{var b bytes.Buffer;b.WriteString(\"ok\");return b.Bytes()};func main(){println(len(build()))}"},
    }{
        t.Run(tc.name,func(t *testing.T){
            dir:=t.TempDir()
            for n,raw:=range map[string]string{"go.mod":"module example.test/non_entry_buffer_refusal\n\ngo 1.26.3\n","main.go":prefix+tc.body+"\n"}{
                if e:=os.WriteFile(filepath.Join(dir,n),[]byte(raw),0600);e!=nil{t.Fatal(e)}
            }
            before:=typedIRFlagOrdinaryTree(t,dir)
            p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
            _,_,e=typedIRErrorsJoinPrepareOrdinary(p)
            if e==nil||!strings.Contains(e.Error(),"native bytes comparison does not own stock named storage type")||
                len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0||!reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){
                t.Fatal("different exact non-entry Buffer unowned source disposition",e)
            }
            t.Logf("ACTUAL_NONENTRY_LOCAL_BUFFER_REFUSAL case=%s source_only=true",tc.name)
        })
    }
}
