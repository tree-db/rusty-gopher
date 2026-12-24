package compiler

import (
    "encoding/json"
    "testing"
)

// In-memory ordinary metadata identity only. This does not alter or
// execute another Go toolchain, create modified source, or authorize a
// driver that omits its actual compiled file list.
func TestTypedIRStockIOInventoryMetadata(t *testing.T){
    var row typedIRSelectedListPackage
    raw:=[]byte(`{"ImportPath":"io","Name":"io","Standard":true,"Goroot":true,"GoFiles":["io.go","multi.go","pipe.go"],"CompiledGoFiles":["io.go","multi.go","pipe.go"]}`)
    if err:=json.Unmarshal(raw,&row);err!=nil{t.Fatal(err)}
    spec:=typedIRStockIOSourceSpec()
    if row.ImportPath!=spec.path||len(spec.sources)!=3||!row.Standard||!row.Goroot{t.Fatal("actual selected package metadata fields lost")}
    ordinary,err:=typedIRStockInventoryNames("/stock/src/io",row.GoFiles,false);if err!=nil{t.Fatal(err)}
    compiled,err:=typedIRStockInventoryNames("/stock/src/io",row.CompiledGoFiles,true);if err!=nil{t.Fatal(err)}
    if !typedIRStockInventorySameSet(ordinary,spec.selected)||!typedIRStockInventorySameSet(compiled,spec.selected){
        t.Fatal("complete ordinary selected and compiled Go inventory refused")
    }
    var missing typedIRSelectedListPackage
    if err:=json.Unmarshal([]byte(`{"ImportPath":"io","GoFiles":["io.go","multi.go","pipe.go"]}`),&missing);err!=nil{t.Fatal(err)}
    if typedIRStockInventorySameSet(missing.CompiledGoFiles,spec.selected){
        t.Fatal("absent actual compiler inventory inferred from declared files")
    }
    if typedIRStockInventorySameSet([]string{"io.go","pipe.go"},spec.selected){
        t.Fatal("incomplete selected inventory admitted")
    }
    if _,err:=typedIRStockInventoryNames("/stock/src/io",[]string{"io.go","io.go","pipe.go"},true);err==nil{
        t.Fatal("duplicate actual compiled source identity admitted")
    }
}
