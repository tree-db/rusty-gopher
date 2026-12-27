package compiler

import (
    "fmt"
    "regexp"
    "strings"
    "testing"
)

// The existing source fixture is compiled natively once; each Rust
// run uses the unchanged generated body/type module of one fixture.
const typedIRNeutralResetNativeDriver=`package main
import ("example.test/base";"fmt")
func need(v bool){if !v{panic("different neutral reset observation")}}
func main(){
    var nilPlain *base.ResetOwner;nilPlain.Reset();fmt.Println("plain/nil-receiver ok")
    a:=base.ResetOwner{Keep:99,Code:7}
    a.Reset();need(a.Keep==99&&a.Code==0&&a.IDs==nil&&a.Entries==nil&&a.Arena==nil&&a.OtherIDs==nil)
    fmt.Println("plain/nil-fields ok")
    a=base.ResetOwner{Keep:88,Code:8,IDs:make([]uint32,0),Entries:make([]base.ResetEntry,0,2),Arena:make([]base.ResetValue,0,3),OtherIDs:[]uint32{81,82}}
    a.Reset();need(a.Keep==88&&a.Code==0&&a.IDs!=nil&&len(a.IDs)==0&&cap(a.IDs)==0&&a.Entries!=nil&&len(a.Entries)==0&&cap(a.Entries)==2&&a.Arena!=nil&&len(a.Arena)==0&&cap(a.Arena)==3&&len(a.OtherIDs)==2&&a.OtherIDs[0]==81&&a.OtherIDs[1]==82)
    fmt.Println("plain/allocated-empty ok")
    ids:=[]uint32{10,20,30,40};arena:=[]base.ResetValue{{Offset:100,Parts:[2]uint8{1,2}},{Offset:200,Parts:[2]uint8{3,4}},{Offset:300,Parts:[2]uint8{5,6}},{Offset:400,Parts:[2]uint8{7,8}}}
    entries:=[]base.ResetEntry{{Tag:1},{Tag:2,Values:arena[1:3:3]},{Tag:3}}
    a=base.ResetOwner{Keep:77,Code:9,IDs:ids[1:3:4],Entries:entries[1:2:3],Arena:arena[1:3:4],OtherIDs:[]uint32{71,72}}
    oldEntries:=a.Entries;oldIDs:=a.IDs;oldArena:=a.Arena
    a.Reset()
    need(a.Keep==77&&a.Code==0&&a.IDs!=nil&&len(a.IDs)==0&&cap(a.IDs)==3&&a.Entries!=nil&&len(a.Entries)==0&&cap(a.Entries)==2&&a.Arena!=nil&&len(a.Arena)==0&&cap(a.Arena)==3&&len(a.OtherIDs)==2&&a.OtherIDs[0]==71&&a.OtherIDs[1]==72)
    nested:=oldEntries[0].Values
    need(oldEntries[0].Tag==2&&nested!=nil&&len(nested)==2&&cap(nested)==2&&nested[0].Offset==200&&nested[0].Parts==[2]uint8{3,4}&&nested[1].Offset==300&&nested[1].Parts==[2]uint8{5,6})
    need(oldIDs[0]==20&&oldIDs[1]==30&&oldArena[0].Offset==200&&oldArena[1].Offset==300)
    fmt.Println("plain/offset-nested-before-write ok")
    a.IDs[:1][0]=91;a.Arena[:1][0].Offset=909;a.Entries[:1][0].Tag=9
    need(ids[0]==10&&ids[1]==91&&ids[2]==30&&ids[3]==40&&arena[0].Offset==100&&arena[1].Offset==909&&arena[2].Offset==300&&arena[3].Offset==400&&entries[0].Tag==1&&entries[1].Tag==9&&entries[2].Tag==3)
    need(oldIDs[0]==91&&oldArena[0].Offset==909&&oldEntries[0].Tag==9&&oldEntries[0].Values[0].Offset==909&&oldEntries[0].Values[0].Parts==[2]uint8{3,4})
    ids2:=[]uint32{50,60,70,80};arena2:=[]base.ResetValue{{Offset:500,Parts:[2]uint8{1,2}},{Offset:600,Parts:[2]uint8{3,4}},{Offset:700,Parts:[2]uint8{5,6}},{Offset:800,Parts:[2]uint8{7,8}}}
    entries2:=[]base.ResetEntry{{Tag:4},{Tag:5,Values:arena2[1:3:3]},{Tag:6}}
    a.Code=17;a.IDs=ids2[1:3:4];a.Arena=arena2[1:3:4];a.Entries=entries2[1:2:3]
    saved2:=a.Entries[0].Values
    a.Reset();need(a.Code==0&&len(a.IDs)==0&&cap(a.IDs)==3&&len(a.Arena)==0&&cap(a.Arena)==3&&len(a.Entries)==0&&cap(a.Entries)==2&&a.OtherIDs[0]==71&&a.Keep==77)
    need(oldIDs[0]==91&&oldIDs[1]==30&&oldArena[0].Offset==909&&oldArena[1].Offset==300&&oldEntries[0].Tag==9&&oldEntries[0].Values!=nil&&len(oldEntries[0].Values)==2&&cap(oldEntries[0].Values)==2&&oldEntries[0].Values[0].Offset==909&&oldEntries[0].Values[1].Offset==300)
    need(ids2[1]==60&&arena2[1].Offset==600&&entries2[1].Tag==5&&saved2!=nil&&len(saved2)==2&&cap(saved2)==2&&saved2[0].Offset==600&&saved2[1].Offset==700)
    a.IDs[:2][1]=92;a.Arena[:2][1].Offset=919;a.Entries[:1][0].Tag=19
    need(ids2[0]==50&&ids2[1]==60&&ids2[2]==92&&ids2[3]==80&&arena2[0].Offset==500&&arena2[1].Offset==600&&arena2[2].Offset==919&&arena2[3].Offset==800&&entries2[0].Tag==4&&entries2[1].Tag==19&&entries2[2].Tag==6&&saved2[1].Offset==919&&entries2[1].Values[1].Offset==919&&saved2[1].Parts==[2]uint8{5,6})
    need(ids[0]==10&&ids[1]==91&&ids[2]==30&&ids[3]==40&&nested[1].Offset==300&&oldEntries[0].Tag==9)
    fmt.Println("plain/offset-write-alias-repeat ok")
    var nilNamed *base.NamedResetOwner;nilNamed.Reset();fmt.Println("named/nil-receiver ok")
    n:=base.NamedResetOwner{Code:65535,Keep:true};n.Reset();need(n.Code==0&&n.Keep&&n.Values==nil);fmt.Println("named/nil-fields ok")
    n=base.NamedResetOwner{Code:60001,Keep:true,Values:make(base.NamedSlice,0)}
    n.Reset();need(n.Code==0&&n.Keep&&n.Values!=nil&&len(n.Values)==0&&cap(n.Values)==0);fmt.Println("named/allocated-empty ok")
    values:=base.NamedSlice{11,22,33,44};n=base.NamedResetOwner{Code:50001,Keep:true,Values:values[1:3:4]};old:=n.Values;n.Reset()
    need(n.Code==0&&n.Keep&&n.Values!=nil&&len(n.Values)==0&&cap(n.Values)==3&&len(old)==2&&old[0]==22&&old[1]==33)
    n.Values[:1][0]=99;need(values[0]==11&&values[1]==99&&values[2]==33&&values[3]==44&&old[0]==99)
    values2:=base.NamedSlice{55,66,77,88};n.Code=12345;n.Values=values2[1:3:4];saved2Named:=n.Values
    n.Reset();need(n.Code==0&&n.Keep&&len(n.Values)==0&&cap(n.Values)==3&&old[0]==99&&old[1]==33&&values[0]==11&&values[1]==99&&values[2]==33&&values[3]==44&&saved2Named[0]==66&&saved2Named[1]==77)
    n.Values[:2][1]=89;need(values2[0]==55&&values2[1]==66&&values2[2]==89&&values2[3]==88&&saved2Named[1]==89&&old[1]==33)
    fmt.Println("named/offset-write-alias-repeat ok")
}
`

var typedIRNeutralResetExpected=map[string]string{
    "plain":"plain/nil-receiver ok\nplain/nil-fields ok\nplain/allocated-empty ok\nplain/offset-nested-before-write ok\nplain/offset-write-alias-repeat ok\n",
    "named":"named/nil-receiver ok\nnamed/nil-fields ok\nnamed/allocated-empty ok\nnamed/offset-write-alias-repeat ok\n",
}

const typedIRNeutralResetRustPreamble=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
@EXTRA_RUNTIME@
mod method;
use go_memory::{Ptr,Slice,Array};
fn header<T:Clone+'static>(s:&Slice<T>,nil:bool,len:i64,cap:i64)->bool{s.is_nil()==nil&&s.len()==len&&s.cap()==cap}
`
const typedIRNeutralResetRustPlain=`use go_memory_types::{@OWNER@ as Owner,@ENTRY@ as Entry,@VALUE@ as Value};
fn val(o:u64,a:u8,b:u8)->Value{Value{@OFFSET@:o,@PARTS@:Array([a,b])}}
fn checkval(v:Value,o:u64,a:u8,b:u8)->bool{v.@OFFSET@==o&&v.@PARTS@.0==[a,b]}
fn main(){
 method::@SYMBOL@(Ptr::<Owner>::default());println!("plain/nil-receiver ok");
 let p=Ptr::new(Owner{@KEEP@:99,@CODE@:7,@IDS@:Slice::default(),@ENTRIES@:Slice::default(),@ARENA@:Slice::default(),@OTHER@:Slice::default()});
 method::@SYMBOL@(p.clone());let a=p.deref_place().load();
 assert!(a.@KEEP@==99&&a.@CODE@==0&&header(&a.@IDS@,true,0,0)&&header(&a.@ENTRIES@,true,0,0)&&header(&a.@ARENA@,true,0,0)&&header(&a.@OTHER@,true,0,0));
 println!("plain/nil-fields ok");
 let p=Ptr::new(Owner{@KEEP@:88,@CODE@:8,@IDS@:Slice::literal(vec![]),
 @ENTRIES@:Slice::literal(vec![Entry::default(),Entry::default()]).view(None,Some(0),None),
 @ARENA@:Slice::literal(vec![Value::default(),Value::default(),Value::default()]).view(None,Some(0),None),
 @OTHER@:Slice::literal(vec![81,82])});
 method::@SYMBOL@(p.clone());let a=p.deref_place().load();
 assert!(a.@KEEP@==88&&a.@CODE@==0&&header(&a.@IDS@,false,0,0)&&header(&a.@ENTRIES@,false,0,2)&&header(&a.@ARENA@,false,0,3)&&header(&a.@OTHER@,false,2,2)&&a.@OTHER@.get(0)==81&&a.@OTHER@.get(1)==82);
 println!("plain/allocated-empty ok");
 let ids=Slice::literal(vec![10,20,30,40]);
 let arena=Slice::literal(vec![val(100,1,2),val(200,3,4),val(300,5,6),val(400,7,8)]);
 let entries=Slice::literal(vec![Entry{@TAG@:1,@VALUES@:Slice::default()},Entry{@TAG@:2,@VALUES@:arena.view(Some(1),Some(3),Some(3))},Entry{@TAG@:3,@VALUES@:Slice::default()}]);
 let old_ids=ids.view(Some(1),Some(3),Some(4));let old_arena=arena.view(Some(1),Some(3),Some(4));let old_entries=entries.view(Some(1),Some(2),Some(3));
 let p=Ptr::new(Owner{@KEEP@:77,@CODE@:9,@IDS@:old_ids.clone(),@ENTRIES@:old_entries.clone(),@ARENA@:old_arena.clone(),@OTHER@:Slice::literal(vec![71,72])});
 method::@SYMBOL@(p.clone());let a=p.deref_place().load();
 assert!(a.@KEEP@==77&&a.@CODE@==0&&header(&a.@IDS@,false,0,3)&&header(&a.@ENTRIES@,false,0,2)&&header(&a.@ARENA@,false,0,3)&&header(&a.@OTHER@,false,2,2)&&a.@OTHER@.get(0)==71&&a.@OTHER@.get(1)==72);
 let saved_entry=old_entries.get(0);let nested=saved_entry.@VALUES@;
 assert!(saved_entry.@TAG@==2&&header(&nested,false,2,2)&&checkval(nested.get(0),200,3,4)&&checkval(nested.get(1),300,5,6)&&old_ids.get(0)==20&&old_ids.get(1)==30&&old_arena.get(0).@OFFSET@==200&&old_arena.get(1).@OFFSET@==300);
 println!("plain/offset-nested-before-write ok");
 a.@IDS@.view(None,Some(1),None).set(0,91);
 let av=a.@ARENA@.view(None,Some(1),None);let mut v=av.get(0);v.@OFFSET@=909;av.set(0,v);
 let ev=a.@ENTRIES@.view(None,Some(1),None);let mut e=ev.get(0);e.@TAG@=9;ev.set(0,e);
 assert!(ids.get(0)==10&&ids.get(1)==91&&ids.get(2)==30&&ids.get(3)==40&&arena.get(0).@OFFSET@==100&&arena.get(1).@OFFSET@==909&&arena.get(2).@OFFSET@==300&&arena.get(3).@OFFSET@==400&&entries.get(0).@TAG@==1&&entries.get(1).@TAG@==9&&entries.get(2).@TAG@==3);
 assert!(old_ids.get(0)==91&&old_arena.get(0).@OFFSET@==909&&old_entries.get(0).@TAG@==9&&checkval(old_entries.get(0).@VALUES@.get(0),909,3,4));
 let ids2=Slice::literal(vec![50,60,70,80]);let arena2=Slice::literal(vec![val(500,1,2),val(600,3,4),val(700,5,6),val(800,7,8)]);
 let entries2=Slice::literal(vec![Entry{@TAG@:4,@VALUES@:Slice::default()},Entry{@TAG@:5,@VALUES@:arena2.view(Some(1),Some(3),Some(3))},Entry{@TAG@:6,@VALUES@:Slice::default()}]);
 let saved2=entries2.get(1).@VALUES@;let mut armed=p.deref_place().load();armed.@CODE@=17;armed.@IDS@=ids2.view(Some(1),Some(3),Some(4));armed.@ARENA@=arena2.view(Some(1),Some(3),Some(4));armed.@ENTRIES@=entries2.view(Some(1),Some(2),Some(3));p.deref_place().store(armed);
 method::@SYMBOL@(p.clone());let a=p.deref_place().load();
 assert!(a.@CODE@==0&&header(&a.@IDS@,false,0,3)&&header(&a.@ARENA@,false,0,3)&&header(&a.@ENTRIES@,false,0,2)&&a.@OTHER@.get(0)==71&&a.@KEEP@==77);
 let saved=old_entries.get(0);assert!(old_ids.get(0)==91&&old_ids.get(1)==30&&old_arena.get(0).@OFFSET@==909&&old_arena.get(1).@OFFSET@==300&&saved.@TAG@==9&&header(&saved.@VALUES@,false,2,2)&&saved.@VALUES@.get(0).@OFFSET@==909&&saved.@VALUES@.get(1).@OFFSET@==300);
 assert!(ids2.get(1)==60&&arena2.get(1).@OFFSET@==600&&entries2.get(1).@TAG@==5&&header(&saved2,false,2,2)&&saved2.get(0).@OFFSET@==600&&saved2.get(1).@OFFSET@==700);
 a.@IDS@.view(None,Some(2),None).set(1,92);
 let av=a.@ARENA@.view(None,Some(2),None);let mut v=av.get(1);v.@OFFSET@=919;av.set(1,v);
 let ev=a.@ENTRIES@.view(None,Some(1),None);let mut e=ev.get(0);e.@TAG@=19;ev.set(0,e);
 assert!(ids2.get(0)==50&&ids2.get(1)==60&&ids2.get(2)==92&&ids2.get(3)==80&&arena2.get(0).@OFFSET@==500&&arena2.get(1).@OFFSET@==600&&arena2.get(2).@OFFSET@==919&&arena2.get(3).@OFFSET@==800&&entries2.get(0).@TAG@==4&&entries2.get(1).@TAG@==19&&entries2.get(2).@TAG@==6&&saved2.get(1).@OFFSET@==919&&entries2.get(1).@VALUES@.get(1).@OFFSET@==919&&saved2.get(1).@PARTS@.0==[5,6]);
 assert!(ids.get(0)==10&&ids.get(1)==91&&ids.get(2)==30&&ids.get(3)==40&&nested.get(1).@OFFSET@==300&&old_entries.get(0).@TAG@==9);
 println!("plain/offset-write-alias-repeat ok");
}
`
const typedIRNeutralResetRustNamed=`use go_memory_types::@OWNER@ as Owner;
fn main(){
 method::@SYMBOL@(Ptr::<Owner>::default());println!("named/nil-receiver ok");
 let p=Ptr::new(Owner{@CODE@:65535,@KEEP@:true,@VALUES@:Slice::default()});
 method::@SYMBOL@(p.clone());let n=p.deref_place().load();
 assert!(n.@CODE@==0&&n.@KEEP@&&header(&n.@VALUES@,true,0,0));println!("named/nil-fields ok");
 let p=Ptr::new(Owner{@CODE@:60001,@KEEP@:true,@VALUES@:Slice::literal(vec![])});
 method::@SYMBOL@(p.clone());let n=p.deref_place().load();
 assert!(n.@CODE@==0&&n.@KEEP@&&header(&n.@VALUES@,false,0,0));println!("named/allocated-empty ok");
 let values=Slice::literal(vec![11,22,33,44]);let old=values.view(Some(1),Some(3),Some(4));
 let p=Ptr::new(Owner{@CODE@:50001,@KEEP@:true,@VALUES@:old.clone()});
 method::@SYMBOL@(p.clone());let n=p.deref_place().load();
 assert!(n.@CODE@==0&&n.@KEEP@&&header(&n.@VALUES@,false,0,3)&&old.len()==2&&old.get(0)==22&&old.get(1)==33);
 n.@VALUES@.view(None,Some(1),None).set(0,99);
 assert!(values.get(0)==11&&values.get(1)==99&&values.get(2)==33&&values.get(3)==44&&old.get(0)==99);
 let values2=Slice::literal(vec![55,66,77,88]);let saved2=values2.view(Some(1),Some(3),Some(4));let mut armed=p.deref_place().load();armed.@CODE@=12345;armed.@VALUES@=saved2.clone();p.deref_place().store(armed);
 method::@SYMBOL@(p.clone());let n=p.deref_place().load();
 assert!(n.@CODE@==0&&n.@KEEP@&&header(&n.@VALUES@,false,0,3)&&old.get(0)==99&&old.get(1)==33&&values.get(0)==11&&values.get(1)==99&&values.get(2)==33&&values.get(3)==44&&saved2.get(0)==66&&saved2.get(1)==77);
 n.@VALUES@.view(None,Some(2),None).set(1,89);assert!(values2.get(0)==55&&values2.get(1)==66&&values2.get(2)==89&&values2.get(3)==88&&saved2.get(1)==89&&old.get(1)==33);
 println!("named/offset-write-alias-repeat ok");
}
`

func typedIRNeutralResetABI(t *testing.T,r *typedIRFocusedLocalMutationMethodFragmentReceipt,label string)(string,[]string){
    t.Helper()
    if r==nil||r.StartupAuthority||r.ApplicationAuthority||r.RustSHA256!=externalSHA([]byte(r.Rust))||
        r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||len(r.Params)!=0||len(r.Results)!=0||len(r.MetadataOnlyTypes)!=0||
        !regexp.MustCompile("^s_[0-9]+_g_[A-Za-z0-9_]+$").MatchString(r.RustSymbol){t.Fatal("different actual emitted neutral Reset receipt")}
    names:=map[string]string{}
    prefix:="example.test/base."
    for _,row:=range r.Records{
        if row.Type==0||row.RustName!=fmt.Sprintf("Record_%d",row.Type){t.Fatal("different actual reset record ID")}
        if row.GoOwner=="example.test/base"&&strings.HasPrefix(row.GoType,prefix){
            key:=strings.TrimPrefix(row.GoType,prefix);if names[key]!=""{t.Fatal("duplicate actual named reset record")}
            names[key]=row.RustName
        }
    }
    root:="ResetOwner";if label=="named"{root="NamedResetOwner"}
    if names[root]==""||(label=="plain"&&(len(names)!=3||names["ResetEntry"]==""||names["ResetValue"]==""))||
        (label=="named"&&len(names)!=1){t.Fatal("different exact nominal neutral Reset roster")}
    rec:=func(name string)string{return "crate::go_memory_types::"+name}
    slice:=func(ty string)string{return "crate::go_memory::Slice<"+ty+">"}
    type field struct{name,goType,rust string}
    shapes:=map[string][]field{
        "ResetOwner":{{"Keep","uint64","u64"},{"Code","uint8","u8"},{"IDs","[]uint32",slice("u32")},{"Entries","[]"+prefix+"ResetEntry",slice(rec(names["ResetEntry"]))},{"Arena","[]"+prefix+"ResetValue",slice(rec(names["ResetValue"]))},{"OtherIDs","[]uint32",slice("u32")}},
        "ResetEntry":{{"Tag","uint8","u8"},{"Values","[]"+prefix+"ResetValue",slice(rec(names["ResetValue"]))}},
        "ResetValue":{{"Offset","uint64","u64"},{"Parts","[2]uint8","crate::go_memory::Array<u8, 2>"}},
        "NamedResetOwner":{{"Code",prefix+"NamedCount","u16"},{"Values",prefix+"NamedSlice",slice("u32")},{"Keep","bool","bool"}},
    }
    seen:=map[string]bool{};counts:=map[string]int{};var complete strings.Builder
    replacements:=[]string{"@OWNER@",names[root],"@SYMBOL@",r.RustSymbol}
    if label=="plain"{replacements=append(replacements,"@ENTRY@",names["ResetEntry"],"@VALUE@",names["ResetValue"])}
    allowed:=map[string]bool{root:true};if label=="plain"{allowed["ResetEntry"]=true;allowed["ResetValue"]=true}
    for _,row:=range r.Records{
        if seen[row.RustName]||len(row.Fields)==0{t.Fatal("different actual neutral Reset record roster")}
        seen[row.RustName]=true
        shape:=""
        for key,fields:=range shapes{
            if allowed[key]&&len(row.Fields)==len(fields)&&row.Fields[0].GoName==fields[0].name{
                if shape!=""{t.Fatal("ambiguous actual Reset record layout")};shape=key
            }
        }
        if shape==""||(row.GoOwner!=""&&(row.GoOwner!="example.test/base"||row.GoType!=prefix+shape||row.RustName!=names[shape]))||
            (row.GoOwner==""&&!strings.HasPrefix(row.GoType,"struct{")){t.Fatal("different actual neutral Reset record shape")}
        counts[shape]++
        var b strings.Builder
        fmt.Fprintf(&b,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n",row.RustName)
        for ordinal,want:=range shapes[shape]{
            got:=row.Fields[ordinal];name:=fmt.Sprintf("f_%d_g_%s",ordinal,want.name)
            if got.Ordinal!=ordinal||got.GoName!=want.name||got.GoType!=want.goType||got.RustName!=name||got.RustType!=want.rust{
                t.Fatalf("different independently expected Reset field ABI: %+v want %+v",got,want)}
            fmt.Fprintf(&b,"    pub %s: %s,\n",name,want.rust)
            if row.RustName==names[shape]{key:="@"+strings.ToUpper(want.name)+"@";if want.name=="OtherIDs"{key="@OTHER@"};replacements=append(replacements,key,name)}
        }
        b.WriteString("}\n");if externalSHA([]byte(b.String()))!=row.RustSHA256{t.Fatal("different actual generated Reset record hash")}
        complete.WriteString(b.String());complete.WriteByte('\n')
    }
    for name:=range allowed{if counts[name]!=2{t.Fatal("different exact nominal and underlying Reset record roster",name,counts[name])}}
    if complete.String()!=r.TypesRust{t.Fatal("different complete actual Reset type module")}
    recv:="crate::go_memory::Ptr<"+rec(names[root])+">"
    if r.Receiver.GoType!="*"+prefix+root||r.Receiver.RustType!=recv{t.Fatal("different exact nominal Reset receiver ABI")}
    first,_,_:=strings.Cut(r.Rust,"\n")
    signature:="^pub fn "+regexp.QuoteMeta(r.RustSymbol)+`\(mut [A-Za-z_][A-Za-z_0-9]*: `+regexp.QuoteMeta(recv)+`\) -> \(\) \{$`
    if !regexp.MustCompile(signature).MatchString(first){t.Fatalf("different actual emitted Reset ABI %s",first)}
    driver:=typedIRNeutralResetRustPlain;if label=="named"{driver=typedIRNeutralResetRustNamed}
    return driver,replacements
}

func typedIRRunNeutralResetRuntime(t *testing.T,workspace,source string,plain,named *typedIRFocusedLocalMutationMethodFragmentReceipt){
    t.Helper()
    q:=typedIRPrepareNeutralFragmentRuntime(t,workspace,"neutral-reset-runtime")
    if q==nil{return}
    q.prepareNative(t,map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "receiver_reset_mutation.go":[]byte(source),
        "cmd/neutral/main.go":[]byte(typedIRNeutralResetNativeDriver),
    },nil,[]string{"plain","named"},typedIRNeutralResetExpected)
    for _,caseRow:=range []struct{label string;receipt *typedIRFocusedLocalMutationMethodFragmentReceipt}{{"plain",plain},{"named",named}}{
        r:=caseRow.receipt
        body,replacements:=typedIRNeutralResetABI(t,r,caseRow.label)
        files:=map[string][]byte{"method.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust)}
        actual:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime)}
        extra:=""
        if strings.Contains(r.Rust,"crate::typed_ir_runtime::"){actual["typed_ir_runtime.rs"]=[]byte(typedIRRustRuntime);extra="mod typed_ir_runtime;"}
        if len(r.RuntimeAssets)!=len(actual){t.Fatal("different actual Reset runtime asset roster")}
        for _,row:=range r.RuntimeAssets{
            raw,ok:=actual[row.Path]
            if !ok||files[row.Path]!=nil||externalSHA(raw)!=row.SHA256{t.Fatal("different exact actual Reset runtime asset")}
            files[row.Path]=raw
        }
        replacements=append(replacements,"@EXTRA_RUNTIME@",extra)
        driver:=strings.NewReplacer(replacements...).Replace(typedIRNeutralResetRustPreamble+body)
        if strings.Contains(driver,"@"){t.Fatal("unresolved neutral Reset runtime ABI")}
        files["main.rs"]=[]byte(driver)
        q.runFragment(t,caseRow.label,files)
    }
}
