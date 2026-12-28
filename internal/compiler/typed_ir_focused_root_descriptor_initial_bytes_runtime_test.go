package compiler

import (
    "fmt"
    "strings"
    "testing"
)

// The source/CFG qualification is independent. Only this new
// source-shaped neutral fixture executes the admitted descriptor
// method, recording both initial bytes and the subsequent alias mark.
func typedIRNeutralDescriptorInitialBytes(t *testing.T,workspace,source string,r *typedIRFocusedRootCutFragmentReceipt){
    t.Helper()
    q:=typedIRPrepareNeutralFragmentRuntime(t,workspace,"neutral-descriptor-initial-bytes")
    if q==nil{return}
    const goObserver=`package base
import "fmt"
func dump(s []byte)string{return fmt.Sprintf("%t/%d/%d/%x",s==nil,len(s),cap(s),s)}
func Observe(){
    c:=&Cursor{}
    probe:=func(label string,n int){
        out:=c.Probe(n)
        initialOut,initialCurrent:=dump(out),dump(c.data)
        alias:=len(out)>0&&len(c.data)>0&& &out[0]==&c.data[0]
        if len(out)>0{out[0]=0x7e}
        fmt.Printf("%s|%s|%s|%t|%s|%s\n",label,initialOut,initialCurrent,alias,dump(out),dump(c.data))
    }
    probe("nil-grow",3)
    c.data=[]byte{11,22,33,44,55}[:2]
    probe("reuse-grow",4)
}
`
    const expected="nil-grow|false/3/3/000000|false/3/3/000000|true|false/3/3/7e0000|false/3/3/7e0000\n"+
        "reuse-grow|false/4/5/0b16212c|false/4/5/0b16212c|true|false/4/5/7e16212c|false/4/5/7e16212c\n"
    q.prepareNative(t,map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "descriptor.go":[]byte(source),
        "observer.go":[]byte(goObserver),
        "cmd/neutral/main.go":[]byte("package main\nimport \"example.test/base\"\nfunc main(){base.Observe()}\n"),
    },nil,[]string{"initial-bytes"},map[string]string{"initial-bytes":expected})
    if r==nil||len(r.Records)!=1||r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||
        len(r.RuntimeAssets)!=1||r.RuntimeAssets[0].Path!="go_memory.rs"||r.RuntimeAssets[0].SHA256!=externalSHA([]byte(genericMemoryRuntime))||
        len(r.Cuts)!=0||len(r.Params)!=1||r.Params[0].RustType!="i64"||len(r.Results)!=1||r.Results[0].RustType!="crate::go_memory::Slice<u8>"{
        t.Fatal("different actual neutral descriptor private source/ABI")
    }
    record:=r.Records[0]
    if record.GoType!="example.test/base.Cursor"||record.RustName!=fmt.Sprintf("Record_%d",record.Type)||len(record.Fields)!=3||
        record.Fields[0].Ordinal!=0||record.Fields[0].GoName!="data"||record.Fields[0].RustType!="crate::go_memory::Slice<u8>"||
        record.Fields[2].Ordinal!=2||record.Fields[2].GoName!="fixed"||record.Fields[2].RustType!="bool"||
        record.Fields[1].Ordinal!=1||record.Fields[1].GoName!="other"||record.Fields[1].Disposition!="omitted_nonobserved"||
        r.Receiver.RustType!="crate::go_memory::Ptr<crate::go_memory_types::"+record.RustName+">"{
        t.Fatal("different exact neutral projected receiver fields")
    }
    if _,e:=typedIRFocusedRootDescriptorRecordProof(r.TypesRust,r.TypesRustSHA256,r.Records);e!=nil{t.Fatal(e)}
    const rust=`mod go_memory;
mod go_memory_types;
mod root;
use go_memory::{Ptr,Slice};
use go_memory_types::@RECORD@;
fn dump(s:&Slice<u8>)->String{
    let bytes=(0..s.len()).map(|i|format!("{:02x}",s.index_place(i).load())).collect::<Vec<_>>().join("");
    format!("{}/{}/{}/{}",s.is_nil(),s.len(),s.cap(),bytes)
}
fn main(){
    let c=Ptr::new(@RECORD@::default());
    let data=c.deref_place().field(0,|v| &v.@DATA@,|v| &mut v.@DATA@);
    let probe=|label:&str,n:i64|{
        let out=root::@METHOD@(c.clone(),n);
        let current=data.load();
        let initial_out=dump(&out);
        let initial_current=dump(&current);
        let aliases=out.len()>0&&current.len()>0&&out.index_place(0).address().same(&current.index_place(0).address());
        if out.len()>0{out.index_place(0).store(0x7e);}
        println!("{}|{}|{}|{}|{}|{}",label,initial_out,initial_current,aliases,dump(&out),dump(&data.load()));
    };
    probe("nil-grow",3);
    data.store(Slice::literal(vec![11,22,33,44,55]).view(None,Some(2),None));
    probe("reuse-grow",4);
}
`
    driver:=strings.NewReplacer("@RECORD@",record.RustName,"@DATA@",record.Fields[0].RustName,"@METHOD@",r.RustSymbol).Replace(rust)
    if strings.Contains(driver,"@"){t.Fatal("unresolved neutral descriptor ABI")}
    q.runFragment(t,"initial-bytes",map[string][]byte{"main.rs":[]byte(driver),"root.rs":[]byte(r.Rust),
        "go_memory_types.rs":[]byte(r.TypesRust),"go_memory.rs":[]byte(genericMemoryRuntime)})
}
