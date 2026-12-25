package compiler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the actual standalone manifest decoder, not a synthetic
// renderer map or a generated collision. These retain the valid original
// selected source/ABI/path pins and change only permitted owner/role
// labels before source checking. No provider or resource use is inferred.
func TestTypedIRManualOrdinaryResourceAssetNamespace(t *testing.T) {
	raw,err:=os.ReadFile(filepath.Join("..","..","testdata","typed_ir","dual_local_resource_neutral","ordinary-manifest-baseline.json.txt"))
	if err!=nil{t.Fatal(err)}
	original,err:=typedIRDecodeManualOrdinaryResourceInput(raw)
	if err!=nil{t.Fatalf("existing original manifest: %v",err)}
	if len(original.Resources)!=2{t.Fatal("different neutral owner roster")}
	paths:=map[string]bool{}
	for _,row:=range original.Resources{
		for _,op:=range row.Source.Operations{
			stem:=typedIRManualOrdinaryResourceModuleName(row.ID,op.Role)
			if stem!="manual_local_resource_"+row.ID+"_"+op.Role{t.Fatal("changed existing stable module name")}
			for _,name:=range []string{stem+".rs",stem+"_source.rs"}{
				if paths[name]{t.Fatal("different actual fixture asset namespace")};paths[name]=true
			}
		}
	}
	if len(paths)!=18{t.Fatal("different actual baseline wrapper/hand roster")}
	clone:=func()typedIRManualOrdinaryResourceManifest{
		var m typedIRManualOrdinaryResourceManifest
		if err:=json.Unmarshal(raw,&m);err!=nil{t.Fatal(err)}
		return m
	}
	rename:=func(row *typedIRManualOrdinaryResourceSpec,old,next string){
		for j:=range row.Source.Operations{
			if row.Source.Operations[j].Role==old{row.Source.Operations[j].Role=next;return}
		}
		t.Fatalf("missing actual fixture operation label: %s",old)
	}
	refuse:=func(m typedIRManualOrdinaryResourceManifest,path string){
		data,err:=json.Marshal(m);if err!=nil{t.Fatal(err)}
		_,err=typedIRDecodeManualOrdinaryResourceInput(data)
		if err==nil||!strings.Contains(err.Error(),"ambiguous standalone ordinary resource output asset")||!strings.Contains(err.Error(),path){
			t.Fatalf("expected exact namespace collision %s, got %v",path,err)
		}
	}
	cross:=clone()
	for j:=range cross.Resources{
		row:=&cross.Resources[j]
		switch row.ID{
		case "reader":row.ID="a_b";rename(row,"reader_count","c")
		case "inventory":row.ID="a";rename(row,"contains","b_c")
		default:t.Fatal("different actual fixture owner label")
		}
	}
	refuse(cross,"src/manual_local_resource_a_b_c.rs")
	snapshot:=clone()
	for j:=range snapshot.Resources{
		row:=&snapshot.Resources[j]
		if row.ID=="inventory"{rename(row,"contains","x");rename(row,"retire","x_source")}
	}
	refuse(snapshot,"src/manual_local_resource_inventory_x_source.rs")
}
