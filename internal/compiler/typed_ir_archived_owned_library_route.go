package compiler

// Explicit separate compile-only command route. The archive loader
// returns the actual preintern checked registry with stock metadata.
// Ordinary typed-IR never sees a partial executable program.
import(
 "encoding/json"
 "fmt"
 "path/filepath"
)

func prepareTypedIROwnedArchiveLibraryInput(src,name string)(*typedIROwnedArchiveLibraryInputs,error){
 if name==""{return nil,nil}
 path,raw,err:=typedIRManualInputBytes(&IRProgram{Compiler:&Compiler{root:src}},name)
 if err!=nil{return nil,nil} // preserve existing unrecognized input fallback/refusal
 var envelope struct{Schema string `json:"schema"`}
 if err:=json.Unmarshal(raw,&envelope);err!=nil||envelope.Schema!=typedIROwnedArchiveLibrarySchema{return nil,nil}
 return typedIROwnedArchiveLibraryCapture(filepath.Dir(path),path,raw)
}

type typedIROwnedArchiveLibraryRefusal struct{
 Schema string `json:"schema"`
 Stage string `json:"stage"`
 Failure string `json:"failure"`
 Emission string `json:"emission"`
 Observation *typedIROwnedV11CutRefusal `json:"source_observation,omitempty"`
}
func typedIROwnedArchiveLibraryFail(stage string,err error,observation *typedIROwnedV11CutRefusal){
 r:=typedIROwnedArchiveLibraryRefusal{"go2rust-archived-owned-library-refusal/v1",stage,err.Error(),"refused_no_private_library_output",observation}
 raw,e:=json.Marshal(r);if e!=nil{fail("typed-ir-owned-library",err.Error())}
 fail("typed-ir-owned-library",string(raw))
}

func runTypedIROwnedArchiveLibrary(src,selector,out string,input *typedIROwnedArchiveLibraryInputs)int{
 if input==nil||input.spec==nil{fail("typed-ir-owned-library","missing explicit private library input")}
 owned:=&typedIROwnedV7Input{path:input.sourcePath,root:input.root,raw:append([]byte(nil),input.sourceManifest...),
 manifest:typedIROwnedV7Manifest{Schema:typedIROwnedV11Schema,Resource:input.source.Resource},archiveCut:&input.source,archiveLibrary:input}
 p,err:=loadTypedIRWithOwnedV7Intent(src,selector,"omit","","","",false,nil,"","",true,owned)
 if err!=nil{typedIROwnedArchiveLibraryFail("source_acquisition",err,nil)}
 if p==nil||p.ownedV7!=owned||owned.program!=nil||p.Entry!=0||p.archiveSource==nil||p.IntBits!=64||p.StockProfile==nil{
  typedIROwnedArchiveLibraryFail("source_acquisition",fmt.Errorf("different actual preintern compile-only archive source registry"),nil)
 }
 fresh,err:=p.archiveSource.output(out);if err!=nil{typedIROwnedArchiveLibraryFail("fresh_output",err,nil)}
 fresh,err=typedIRSelectedSourceOutput(p.Compiler.root,fresh);if err!=nil{typedIROwnedArchiveLibraryFail("fresh_output",err,nil)}
 // This is the same actual entry/source/IR proof, without rebuilding or
 // omitting the whole startup worklist. All original startup roots are
 // retained in the actual source registry and output ledger unexecuted.
 refused:=owned.observeArchiveSourceCut(p,true)
 observed,ok:=refused.(*typedIROwnedV11CutRefusal)
 if !ok||observed==nil{if refused==nil{refused=fmt.Errorf("missing actual compile-only source observation")};typedIROwnedArchiveLibraryFail("source_observation",refused,nil)}
 binding,err:=typedIROwnedArchiveLibraryBind(input,p,observed);if err!=nil{typedIROwnedArchiveLibraryFail("compile_only_binding",err,observed)}
 assets,err:=typedIROwnedArchiveLibraryCaptureAssets(input);if err!=nil{typedIROwnedArchiveLibraryFail("asset_custody",err,observed)}
 globals,err:=typedIROwnedArchiveLibraryGlobals(binding);if err!=nil{typedIROwnedArchiveLibraryFail("global_source_slots",err,observed)}
 files,err:=emitTypedIROwnedArchiveLibrary(binding,assets,globals);if err!=nil{typedIROwnedArchiveLibraryFail("rust_library_emission",err,observed)}
 if err:=input.recheck();err!=nil{typedIROwnedArchiveLibraryFail("final_source_custody",err,observed)}
 if err:=typedIROwnedV11RecheckSourceOnly(owned,p);err!=nil{typedIROwnedArchiveLibraryFail("final_source_custody",err,observed)}
 checked,err:=p.archiveSource.output(fresh);if err!=nil||checked!=fresh{typedIROwnedArchiveLibraryFail("final_output",fmt.Errorf("changed exact fresh compile-only output"),observed)}
 checked,err=typedIRSelectedSourceOutput(p.Compiler.root,fresh);if err!=nil||checked!=fresh{typedIROwnedArchiveLibraryFail("final_output",fmt.Errorf("changed exact fresh compile-only output"),observed)}
 if len(files)==0||len(files["go2rust-archived-owned-library.json"])==0||len(files["src/lib.rs"])==0||len(files["src/main.rs"])!=0||len(p.Compiler.files)!=0{
  typedIROwnedArchiveLibraryFail("final_output",fmt.Errorf("different actual private compile-only library output"),observed)
 }
 p.Compiler.files=files
 if err:=p.Compiler.publishFiles(fresh,"none");err!=nil{typedIROwnedArchiveLibraryFail("publication",err,observed)}
 fmt.Printf("typed-ir: generated private compile-only archived owned library (%d generated bodies, %d explicit hand wrappers; original startup not executed)\n",len(binding.Generated),len(binding.Hand))
 return 0
}
