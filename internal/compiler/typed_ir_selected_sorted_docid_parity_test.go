package compiler

import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Selected original TreeDB collection declarations only, plus an authored
// ordinary valid driver. This is not the whole collections package.
func TestTypedIRSelectedTreeDBSortedDocIDSetOrdinaryParity(t *testing.T){
 root:=filepath.Join("..","..","testdata","typed_ir","selected_treedb_sorted_docid")
 type filePin struct{bytes int;hash string}
 read:=func(t *testing.T,name string,pin filePin)[]byte{
  t.Helper()
  p:=filepath.Join(root,name)
  st,err:=os.Lstat(p)
  if err!=nil||!st.Mode().IsRegular()||st.Size()!=int64(pin.bytes){t.Fatal("different exact selected TreeDB fixture",name,err)}
  b,err:=os.ReadFile(p)
  if err!=nil||len(b)!=pin.bytes||fmt.Sprintf("%x",sha256.Sum256(b))!=pin.hash{t.Fatal("different exact selected TreeDB fixture bytes",name,err)}
  return b
 }
 _=read(t,"native.status",filePin{2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"})
 _=read(t,"native.stdout",filePin{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"})
 _=read(t,"receipt.json",filePin{15597,"abf9fe188a7b44d4eba1afbb86759f191e5363f179e05ab6f829bac068a9fca4"})
 _=read(t,"linked-evidence.json",filePin{5683,"53691c4786abf8b2e60928b90a5789d1c3a7680aa716446b0d80aa6b408bf6ab"})
 expected:=string(read(t,"expected.stderr",filePin{957,"956857e853c03ddf55f839d8f743c0d9a34fca24561383a918a7fbc0d42e7c30"}))
 if strings.Count(expected,"\n")!=76||!strings.HasSuffix(expected,"\n"){t.Fatal("different exact measured native row count")}
 pins:=map[string]filePin{
  "LICENSE":{1071,"6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"},
  "go.mod":{53,"c36225537881f8bb164bf326528c9453df76935faf82548c9715df6b8316c437"},
  "main.go":{1067,"a929e4d300ee92c5398f809a9f703ba3140e30e1776d11d5eebdce896cd463fa"},
  "indexed_row_query_selected.go":{2327,"969583ea973a00047e33030f8068cfd92b5c6bf7f2f2e17dd4e169c4beb7d870"},
 }
 for _,layout:=range []string{"default","readable"}{
  t.Run(layout,func(t *testing.T){
   factory:=func(t *testing.T)typedIRNumericParityArchiveFixture{
    t.Helper()
    temp,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(temp){t.Fatal("different exact selected TreeDB input root",err)}
    inputs,source:=map[string][]byte{},map[string][]byte{}
    for name,pin:=range pins{
     saved:=name+".txt";if name=="LICENSE"{saved="LICENSE-TreeDB"}
     raw:=read(t,saved,pin);path:=filepath.Join(temp,name)
     if err:=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}
     inputs[path]=raw;if strings.HasSuffix(name,".go"){source[name]=raw}
    }
    if len(source)!=2||source["main.go"]==nil||source["indexed_row_query_selected.go"]==nil{t.Fatal("different selected source roster")}
    zero:=0
    return typedIRNumericParityArchiveFixture{root:temp,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:[]string{"src/go/indexed_row_query_selected.rs","src/go/main.rs"},ordinaryProcessStatus:&zero,verifyEmission:func(t *testing.T,generated string){
     t.Helper()
     raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
     var m struct{Schema,Backend string;Files []Entry}
     if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=2{t.Fatal("different selected TreeDB source manifest",err)}
     seen:=map[string]bool{}
     for _,row:=range m.Files{
      body,ok:=source[row.Go];want:="src/go/"+strings.TrimSuffix(row.Go,".go")+".rs"
      if !ok||seen[row.Go]||row.Rust!=want||row.Package!="example.org/sorted-doc-id-selected"||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256(body)){t.Fatal("different exact selected source counterpart",row)}
      seen[row.Go]=true
      f,err:=os.Lstat(filepath.Join(generated,filepath.FromSlash(want)))
      if err!=nil||!f.Mode().IsRegular()||f.Size()==0{t.Fatal("missing actual selected counterpart",want,err)}
     }
     body,err:=os.ReadFile(filepath.Join(generated,"src/go/indexed_row_query_selected.rs"))
     if err!=nil||bytes.Count(body,[]byte("go_sort_interface::sort_interface"))!=2||
      bytes.Count(body,[]byte("_g_sort_slice.index_place(a).store(y)"))!=2||
      bytes.Count(body,[]byte("checked ordinary no-growth append proof reached growth"))<1||
      bytes.Count(body,[]byte("qualified_heap_capacity(old, new_len, 24, true,"))!=1{t.Fatal("different actual selected TreeDB sort/intersection/union source",err)}
    }}
   }
   if layout=="readable"{
    typedIRNumericProductionParityCheckedReadableFixtureMode(t,76,"",&expected,factory)
   }else{
    typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,76,"",&expected,true,factory)
   }
  })
 }
}
