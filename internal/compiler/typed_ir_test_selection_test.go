package compiler

import (
	"reflect"
	"testing"
)

func TestTypedIRTestSelectionPreservesConcreteAugmentedImportGraph(t *testing.T){
	base:=GoPackage{ImportPath:"example.test/library",Name:"library",Dir:"/module/library",Match:[]string{"./library"},
		GoFiles:[]string{"library.go"},TestGoFiles:[]string{"second_test.go","first_test.go"},XTestGoFiles:[]string{"outer_test.go"}}
	same:=GoPackage{ImportPath:"example.test/library [example.test/library.test]",Name:"library",Dir:base.Dir,ForTest:base.ImportPath,
		GoFiles:[]string{"library.go","first_test.go","second_test.go"},Imports:[]string{"testing"}}
	outer:=GoPackage{ImportPath:"example.test/library_test [example.test/library.test]",Name:"library_test",Dir:base.Dir,ForTest:base.ImportPath,
		GoFiles:[]string{"outer_test.go"},Imports:[]string{"example.test/library","testing"},
		ImportMap:map[string]string{"example.test/library":same.ImportPath}}
	stock:=GoPackage{ImportPath:"testing",Name:"testing",Export:"/cache/testing.a",Standard:true,Goroot:true,DepOnly:true}
	main:=GoPackage{ImportPath:"example.test/library.test",Name:"main",Dir:base.Dir,
		GoFiles:[]string{"/cache/testmain.go"},Imports:[]string{same.ImportPath,outer.ImportPath,"testing"}}
	selection,err:=prepareTypedIRTestSelection([]GoPackage{stock,base,same,outer,main},base.Dir)
	if err!=nil{t.Fatal(err)}
	if !reflect.DeepEqual(selection.roots,[]string{same.ImportPath,outer.ImportPath}){t.Fatalf("selected roots = %#v",selection.roots)}
	if len(selection.source)!=2||selection.logical[same.ImportPath]!=base.ImportPath||
		selection.logical[outer.ImportPath]!="example.test/library_test"{t.Fatalf("concrete source graph = %#v",selection.logical)}
	if _,ok:=selection.source[base.ImportPath];ok{t.Fatal("production duplicate was retained beside augmented test package")}
	if !reflect.DeepEqual(selection.testFiles[same.ImportPath],base.TestGoFiles){t.Fatal("actual Go tool test file order was changed")}
	if !reflect.DeepEqual(selection.testFiles[outer.ImportPath],base.XTestGoFiles){t.Fatal("actual external Test file order was changed")}
}

func TestTypedIRTestSelectionKeepsOriginalTestOnlyAugmentedSource(t *testing.T){
	base:=GoPackage{ImportPath:"example.test/testonly",Name:"testonly",Dir:"/module/testonly",Match:[]string{"./testonly"},
		TestGoFiles:[]string{"second_test.go","first_test.go"}}
	same:=GoPackage{ImportPath:base.ImportPath+" ["+base.ImportPath+".test]",Name:base.Name,Dir:base.Dir,ForTest:base.ImportPath,
		GoFiles:[]string{"first_test.go","second_test.go"},Imports:[]string{"testing"}}
	stock:=GoPackage{ImportPath:"testing",Name:"testing",Export:"/cache/testing.a",Standard:true,Goroot:true,DepOnly:true}
	main:=GoPackage{ImportPath:base.ImportPath+".test",Name:"main",Dir:base.Dir,
		GoFiles:[]string{"/cache/testmain.go"},Imports:[]string{same.ImportPath,"testing"},
		ImportMap:map[string]string{base.ImportPath:same.ImportPath}}
	selection,err:=prepareTypedIRTestSelection([]GoPackage{stock,base,same,main},base.Dir)
	if err!=nil{t.Fatal(err)}
	if selection.base!=base.ImportPath||!reflect.DeepEqual(selection.roots,[]string{same.ImportPath}){
		t.Fatalf("actual test-only roots = %#v",selection.roots)
	}
	if len(selection.source)!=1||selection.logical[same.ImportPath]!=base.ImportPath||
		!reflect.DeepEqual(selection.source[same.ImportPath].GoFiles,same.GoFiles)||
		!reflect.DeepEqual(selection.testFiles[same.ImportPath],base.TestGoFiles){
		t.Fatalf("different actual test-only source graph = %#v",selection.logical)
	}
	if _,ok:=selection.source[base.ImportPath];ok{t.Fatal("retained a source-less ordinary package")}
	if _,ok:=selection.source[main.ImportPath];ok{t.Fatal("retained the generated test-main as original source")}
}

func TestTypedIRTestNameUsesGoRootConvention(t *testing.T){
	for _,name:=range []string{"Test","TestX","TestÉtage","Test_1","Test123"}{if !typedIRTestName(name){t.Errorf("valid Go test name %s",name)}}
	for _,name:=range []string{"testX","Tester","Testé","ExampleX","BenchmarkX","FuzzX"}{if typedIRTestName(name){t.Errorf("not a Go Test root name %s",name)}}
}
