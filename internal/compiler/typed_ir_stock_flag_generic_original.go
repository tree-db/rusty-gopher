package compiler

import "fmt"

// Unsealed common eager source API adapter. The fixed provenance selector
// roster and Package field are coordinated with V's exact common owner;
// this function cannot create a source receipt or stock import authority.
func typedIRFlagGenericOriginalFor(s *preparedTypedIRStock)(*typedIRStockOriginalCalls,[]typedIRStockOriginalSelector,bool,error){
 if s==nil||s.program==nil||s.bindings==nil||s.owner==nil{return nil,nil,false,nil}
 p,b:=s.program,s.bindings
 if p.StockProfile==nil||p.Compiler==nil||p.Compiler.ext==nil||b.Program!=p||b.Graph==nil||
  p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||b.Graph.archiveCutObservation!=nil||
  b.Graph.selectedSourceProgram!=nil||b.Graph.manualPlan!=nil||p.pureSDKDiagnostic!=nil||typedIRHasGoSource(p)||
  !typedIRMathPureOrdinaryCommand(p,p.StockProfile)||!typedIRProcessExitOrdinary(p){return nil,nil,false,nil}
 profile:=p.StockProfile
 if profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
  profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||!p.StockPaths["flag"]{
  return nil,nil,false,nil
 }
 f:=p.Function(p.Entry);if f==nil{return nil,nil,false,nil}
 source:=p.SourcePackage(f.Package);if source==nil||source.Type==nil{return nil,nil,false,nil}
 directFlag,directFmt,directOS:=false,false,false
 for _,dep:=range source.Type.Imports(){
  if dep==nil{return nil,nil,false,fmt.Errorf("missing actual generic flag candidate dependency")}
  switch dep.Path(){case "flag":directFlag=true;case "fmt":directFmt=true;case "os":directOS=true}
 }
 if !directFlag||!directFmt{return nil,nil,false,nil}
 // Preserve legacy direct-os paths; only a genuine checked Usage receipt
 // with independently nominated inherited stream demand may enter here.
 for _,row:=range p.Packages[1:]{
  if row.Source==nil||row.Source.Type==nil{return nil,nil,false,fmt.Errorf("missing actual generic flag source owner")}
  for _,dep:=range row.Source.Type.Imports(){if dep==nil{return nil,nil,false,fmt.Errorf("missing actual generic flag source dependency")};if dep.Path()=="os"{directOS=true}}
 }
 if directOS {
  usage:=source.typedIRStockOriginalUsage
  if usage==nil||len(usage.occurrences)==0||s.owner.processStreams==nil{return nil,nil,false,nil}
  if !usage.matches(source,source.Type){return nil,nil,false,fmt.Errorf("different actual original flag Usage receipt")}
 }
 expected:=typedIRStockOriginalSelectors()
 original:=source.typedIRStockOriginalCalls
 if !flagCommandSelectorSubset(expected)||original==nil||!original.matches(source,source.Type,expected){
  return nil,nil,false,fmt.Errorf("missing actual common eager generic flag original source receipt")
 }
 return original,expected,true,nil
}
