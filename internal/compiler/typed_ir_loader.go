package compiler

// Issue #802: generic loader. Go remains the authoritative parser,
// build-selection and type checker. No legacy application recognizers run
// on this route. The standard library uses typed export data; all other
// selected packages have ordinary source IR.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"go/version"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type typedIRLoader struct {
	pureSDK *typedIRPureSDKDiagnosticSource // explicit exact selected SDK source owner; never default adoption
	c *Compiler
	external types.Importer
	externalSource *typedIRExternalSourceOwner // actual explicit source-only canonical checker package
	capsulePlan *typedIRDependencyCapsulePlan // actual explicit fixed dependency source owners, not local bodies
	capsuleSelection *typedIRDependencyCapsuleSelection
	sizes types.Sizes
	captured map[*ast.File][]byte
	logical map[string]string // actual go list package ID -> Go source nominal path in test mode
	archivedImplicitLanguage map[*Package]string // only authenticated archive donor with absent declared Go language
}

type typedIRPackageImporter struct {
	loader *typedIRLoader
	owner *Package
}
func (i typedIRPackageImporter) Import(path string)(*types.Package,error){
	if q:=i.owner.ImportMap[path];q!=""{path=q}
	return i.loader.check(path)
}

func(l *typedIRLoader) check(path string)(*types.Package,error){
	if owner:=l.externalSource;owner!=nil&&owner.Package!=nil&&owner.Package.ImportPath==path{
		if l.c.pkgs[path]!=nil||owner.Package.Type==nil||owner.Package.Type.Path()!=path||
			owner.Package.State!=2||!owner.Package.Type.Complete(){return nil,fmt.Errorf("different actual source-only external package owner")}
		return owner.Package.Type,nil
	}
	p:=l.c.pkgs[path]
	if p==nil{
		if l.capsulePlan!=nil{
			if l.capsuleSelection==nil{return nil,fmt.Errorf("missing actual dependency capsule source selection")}
			row:=l.capsuleSelection.byPath[path]
			if row==nil{return nil,fmt.Errorf("unselected actual dependency capsule import: %s",path)}
			if !row.Standard{
				owner,err:=l.capsulePlan.check(path)
				if err!=nil{return nil,err}
				if owner==nil||owner.State!=2||owner.Type==nil||!owner.Type.Complete()||owner.Type.Path()!=path{
					return nil,fmt.Errorf("unowned actual dependency capsule source import: %s",path)
				}
				return owner.Type,nil
			}
		}
		return l.external.Import(path)
	}
	if p.State==2{return p.Type,nil}
	if p.State!=0{return nil,fmt.Errorf("source import cycle: %s",path)}
	p.State=1
	p.Info=&types.Info{
		Types:map[ast.Expr]types.TypeAndValue{},
		Defs:map[*ast.Ident]types.Object{},
		Uses:map[*ast.Ident]types.Object{},
		Implicits:map[ast.Node]types.Object{},
		Selections:map[*ast.SelectorExpr]*types.Selection{},
		Scopes:map[ast.Node]*types.Scope{},
		Instances:map[*ast.Ident]types.Instance{},
		FileVersions:map[*ast.File]string{},
	}
	cfg:=types.Config{Importer:typedIRPackageImporter{l,p},Sizes:l.sizes}
	language:=""
	if l.pureSDK!=nil&&l.pureSDK.owner==p {
		if p.Module!=nil||path!=l.pureSDK.path||l.archivedImplicitLanguage[p]!=""{return nil,fmt.Errorf("different exact private SDK language owner")}
		language=l.pureSDK.language
	}else{
	if p.Module==nil{return nil,fmt.Errorf("typed-ir requires an explicit Go source language version: %s",path)}
	language=p.Module.GoVersion
	if language==""{
		language=l.archivedImplicitLanguage[p]
		if p.Module.Main||language!="1.16"{return nil,fmt.Errorf("typed-ir requires an explicit Go source language version: %s",path)}
	}else if l.archivedImplicitLanguage[p]!=""{return nil,fmt.Errorf("different actual archived implicit language owner: %s",path)}
	}
	cfg.GoVersion="go"+language
	if !version.IsValid(cfg.GoVersion){return nil,fmt.Errorf("invalid Go module version: %s",path)}
	checkedPath:=path
	if logical:=l.logical[path];logical!=""{checkedPath=logical}
	checked,err:=cfg.Check(checkedPath,l.c.fs,p.Files,p.Info)
	if err!=nil{return nil,err}
	// Capture the exact original checker-owned generic declaration subtree,
	// its parser child slots and lexical function ancestry before publication.
	p.typedIRLocalGenericRHS=typedIRCaptureLocalGenericSources(p.Files,p.Info)
	// Only the explicit initialized private source owner gets a source-only
	// Types view. Checker-generated detached keys cannot reach ordinary IR.
	if s:=l.pureSDK;s!=nil&&s.initializedIntent!=nil&&s.owner==p{
		if err:=s.initializedProjection.project(p.Files,p.Info);err!=nil{return nil,err}
	}
	// The shared lexical-storage plan uses each actual checked file version:
	// old loop declarations share their cell, modern ones refresh it.
	for _,source:=range p.Files{
		effective:=p.Info.FileVersions[source]
		if !version.IsValid(effective){return nil,fmt.Errorf("missing checked source language version: %s",l.c.fs.PositionFor(source.Pos(),false).Filename)}
	}
	p.Type,p.State=checked,2
	return checked,nil
}

func typedIRGoCommand(root string,args ...string)*exec.Cmd{
	cmd:=exec.Command("go",args...)
	cmd.Dir=root
	// An existing module/cache is the input; translating does not fetch
	// missing packages or modify go.mod/go.sum. Nonempty overrides also
	// replace persisted values: GONOPROXY must not inherit GOPRIVATE and
	// select direct resolution, and checksum validation must remain local.
	var env []string
	for _,x:=range os.Environ(){
		if strings.HasPrefix(x,"GOPROXY=")||strings.HasPrefix(x,"GONOPROXY=")||
			strings.HasPrefix(x,"GOSUMDB=")||strings.HasPrefix(x,"GOVCS=")||
			strings.HasPrefix(x,"GOWORK=")||strings.HasPrefix(x,"GOTOOLCHAIN="){continue}
		env=append(env,x)
	}
	cmd.Env=append(env,"GOPROXY=off","GONOPROXY=none","GOSUMDB=off","GOVCS=*:off","GOWORK=off","GOTOOLCHAIN=local")
	return cmd
}
func typedIRGoOutput(root string,args ...string)([]byte,error){
	return typedIRGoCommandOutput(typedIRGoCommand(root,args...),args[0])
}
func typedIRGoCommandOutput(cmd *exec.Cmd,operation string)([]byte,error){
	raw,err:=cmd.Output()
	if e,ok:=err.(*exec.ExitError);ok{return nil,fmt.Errorf("go %s: %s",operation,strings.TrimSpace(string(e.Stderr)))}
	return raw,err
}

// GOFLAGS is the effective Go setting (including a persisted GOENV).
// Go's quoted flag values can contain spaces; recognize a leading
// source-overlay or alternate-manifest flag even when its argument is
// quoted. Reject rather than parse bytes selected by different metadata.
func typedIRHasAlternateSourceMetadata(flags string)(bool,error){
	// Same word boundaries as Go's cmd/internal/quoted.Split:
	// ASCII whitespace, a quoted whole word only at its start, no
	// backslash interpretation. This is a flag-name check, not a
	// general shell lexer.
	space:=func(c byte)bool{return c==' '||c=='\t'||c=='\r'||c=='\n'}
	for i:=0;i<len(flags);{
		for i<len(flags)&&space(flags[i]){i++}
		if i==len(flags){break}
		var word string
		if flags[i]=='\''||flags[i]=='"'{
			quote:=flags[i];i++;start:=i
			for i<len(flags)&&flags[i]!=quote{i++}
			if i==len(flags){return false,fmt.Errorf("malformed quoted effective GOFLAGS")}
			word=flags[start:i];i++
		}else{
			start:=i
			for i<len(flags)&&!space(flags[i]){i++}
			word=flags[start:i]
		}
		name:=word
		if eq:=strings.IndexByte(name,'=');eq>=0{name=name[:eq]}
		switch name{case "-overlay","--overlay","-modfile","--modfile":return true,nil}
	}
	return false,nil
}
func typedIRListCommand(root,flags string,args ...string)*exec.Cmd{
	cmd:=typedIRGoCommand(root,args...)
	var env []string
	for _,v:=range cmd.Env{if !strings.HasPrefix(v,"GOFLAGS="){env=append(env,v)}}
	// Freeze the probed effective value on the actual list command.
	// A nonempty whitespace value means no flags and prevents an empty
	// environment setting from falling back to a changed persisted one.
	if flags==""{flags=" "}
	cmd.Env=append(env,"GOFLAGS="+flags)
	return cmd
}

func typedIRListOutput(root,flags string,args ...string)([]byte,error){
	return typedIRGoCommandOutput(typedIRListCommand(root,flags,args...),args[0])
}

// The external ordinary profile is checked independently of the
// existing unrestricted-by-this-profile typed IR loader. Cache paths
// and other effective source-selection settings are retained.
type typedIRGoEnvironment struct{
    GOOS,GOARCH,GOFLAGS,GOVERSION,GOROOT,GOPROXY,GONOPROXY,GOSUMDB,GOVCS string
    GOAMD64,CGO_ENABLED,GOEXPERIMENT,GOENV,GOPATH,GOMODCACHE,GOCACHE,GO111MODULE,GOFIPS140,GOCACHEPROG,GODEBUG string
}

func typedIRFrozenGoCommand(probe *exec.Cmd,env []string,args ...string)*exec.Cmd{
    cmd:=exec.Command(probe.Path,args...)
    cmd.Dir=probe.Dir
    cmd.Env=append([]string(nil),env...)
    return cmd
}

// Explicit GOEXPERIMENT="" can fall back to persisted GOENV. Freeze
// the actual regular local configuration privately (or off if absent),
// without modifying the original or dropping its other settings. The
// caller checks effective values again before list uses the same env.
func typedIRFreezeGoEnvironmentFile(probe *exec.Cmd,actual typedIRGoEnvironment)(string,func()error,error){
    if probe==nil{return "",nil,fmt.Errorf("missing actual Go environment configuration")}
    // Go1.26.3 env reports an empty GOENV filename when the process
    // explicitly sets GOENV=off (cfg.EnvFile returns no filename).
    requested:=""
    for _,v:=range probe.Env{if strings.HasPrefix(v,"GOENV="){requested=strings.TrimPrefix(v,"GOENV=")}}
    disabled:=requested=="off"
    if disabled!=(actual.GOENV==""){return "",nil,fmt.Errorf("different effective Go environment configuration")}
    frozenFile:="off"
    cleanup:=func()error{return nil}
    if !disabled{
        if !filepath.IsAbs(actual.GOENV){return "",nil,fmt.Errorf("external manual source requires a canonical Go environment configuration")}
        info,err:=os.Lstat(actual.GOENV)
        if err!=nil&&!os.IsNotExist(err){return "",nil,fmt.Errorf("could not inspect effective Go environment configuration")}
        if err==nil{
            resolved,err:=filepath.EvalSymlinks(actual.GOENV)
            if err!=nil||resolved!=actual.GOENV||!info.Mode().IsRegular(){
                return "",nil,fmt.Errorf("external manual source requires a regular canonical Go environment configuration")
            }
            file,err:=os.Open(resolved)
            if err!=nil{return "",nil,fmt.Errorf("could not read effective Go environment configuration")}
            opened,statErr:=file.Stat()
            if statErr!=nil||!opened.Mode().IsRegular()||!os.SameFile(info,opened){
                file.Close();return "",nil,fmt.Errorf("different effective Go environment configuration")
            }
            raw,readErr:=io.ReadAll(file)
            closedInfo,statErr:=file.Stat()
            closeErr:=file.Close()
            if readErr!=nil||statErr!=nil||closeErr!=nil||!os.SameFile(opened,closedInfo)||
                opened.Size()!=int64(len(raw))||closedInfo.Size()!=opened.Size()||!closedInfo.ModTime().Equal(opened.ModTime()){
                return "",nil,fmt.Errorf("effective Go environment configuration changed while read")
            }
            dir,err:=os.MkdirTemp("","go2rust-external-goenv-")
            if err!=nil{return "",nil,fmt.Errorf("could not freeze effective Go environment configuration")}
            cleanup=func()error{return os.RemoveAll(dir)}
            canonicalDir,err:=filepath.EvalSymlinks(dir)
            if err!=nil||!filepath.IsAbs(canonicalDir){
                _=cleanup();return "",nil,fmt.Errorf("could not freeze effective Go environment configuration")
            }
            frozenFile=filepath.Join(canonicalDir,"env")
            if err=os.WriteFile(frozenFile,raw,0600);err!=nil{
                _=cleanup();return "",nil,fmt.Errorf("could not freeze effective Go environment configuration")
            }
            if err=os.Chmod(frozenFile,0600);err!=nil{
                _=cleanup();return "",nil,fmt.Errorf("could not protect frozen Go environment configuration")
            }
        }
    }
    return frozenFile,cleanup,nil
}

func typedIRFreezeExternalGoEnvironment(probe *exec.Cmd,actual typedIRGoEnvironment)([]string,string,func()error,error){
    frozenFile,cleanup,err:=typedIRFreezeGoEnvironmentFile(probe,actual)
    if err!=nil{return nil,"",nil,err}
    overrides:=map[string]string{
        "GOENV":frozenFile,"GOOS":actual.GOOS,"GOARCH":actual.GOARCH,
        "GOAMD64":"v1","CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"",
    }
    var env []string
    for _,v:=range probe.Env{
        key,_,_:=strings.Cut(v,"=")
        if _,ok:=overrides[key];!ok{env=append(env,v)}
    }
    // Deterministic order; the cache-only and all other original
    // subprocess settings remain in the captured environment.
    for _,key:=range []string{"GOENV","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOEXPERIMENT","GOFLAGS"}{
        env=append(env,key+"="+overrides[key])
    }
    return env,frozenFile,cleanup,nil
}

func loadTypedIR(src,selector,tests string)(*IRProgram,error){
	return loadTypedIRWithExternal(src,selector,tests,"")
}

func loadTypedIRWithExternal(src,selector,tests,externalManifest string)(*IRProgram,error){
	return loadTypedIRWithExternalIntent(src,selector,tests,externalManifest,false)
}

func loadTypedIRWithExternalIntent(src,selector,tests,externalManifest string,localV3Pending bool)(*IRProgram,error){
	return loadTypedIRWithDependencyCapsuleIntent(src,selector,tests,externalManifest,"","",localV3Pending)
}

func loadTypedIRWithDependencyCapsuleIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool)(*IRProgram,error){
	return loadTypedIRWithMaintenanceIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,nil)
}

func loadTypedIRWithMaintenanceIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool,maintenanceModules *typedIRMaintenanceModuleSnapshot)(*IRProgram,error){
	return loadTypedIRWithSourceDispositionIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,maintenanceModules,"")
}

func loadTypedIRWithSourceDispositionIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool,maintenanceModules *typedIRMaintenanceModuleSnapshot,sourceManifest string)(*IRProgram,error){
	return loadTypedIRWithOrdinaryResourceIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,maintenanceModules,sourceManifest,"")
}
func loadTypedIRWithOrdinaryResourceIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool,maintenanceModules *typedIRMaintenanceModuleSnapshot,sourceManifest,ordinaryManifest string)(*IRProgram,error){
	return loadTypedIRWithOrdinaryArchiveIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,maintenanceModules,sourceManifest,ordinaryManifest,false)
}
func loadTypedIRWithOrdinaryArchiveIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool,maintenanceModules *typedIRMaintenanceModuleSnapshot,sourceManifest,ordinaryManifest string,allowArchives bool,archiveDiagnostics ...*typedIRDiagnosticTxn)(*IRProgram,error){
	return loadTypedIRWithOwnedV7Intent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,maintenanceModules,sourceManifest,ordinaryManifest,allowArchives,nil,archiveDiagnostics...)
}
func loadTypedIRWithOwnedV7Intent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool,maintenanceModules *typedIRMaintenanceModuleSnapshot,sourceManifest,ordinaryManifest string,allowArchives bool,owned *typedIROwnedV7Input,archiveDiagnostics ...*typedIRDiagnosticTxn)(*IRProgram,error){
	return loadTypedIRWithOwnedArchiveIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,maintenanceModules,sourceManifest,ordinaryManifest,allowArchives,owned,false,archiveDiagnostics...)
}
// Internal author only: actual same checked archive source registry, never an emission plan.
func loadTypedIROwnedArchiveAuthor(src,selector string)(*IRProgram,error){
	return loadTypedIRWithOwnedArchiveIntent(src,selector,"omit","","","",false,nil,"","",true,nil,true)
}
func loadTypedIRWithOwnedArchiveIntent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool,maintenanceModules *typedIRMaintenanceModuleSnapshot,sourceManifest,ordinaryManifest string,allowArchives bool,owned *typedIROwnedV7Input,author bool,archiveDiagnostics ...*typedIRDiagnosticTxn)(*IRProgram,error){
    return loadTypedIRWithOwnedArchiveIntentAndLibraryDiagnosticProfile(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,maintenanceModules,sourceManifest,ordinaryManifest,allowArchives,owned,author,nil,archiveDiagnostics...)
}

// Only selected receiverless scalar initialized-library diagnostics use the
// optional ordinary source receipt. Existing loaders make no such request.
func loadTypedIRForLibraryDiagnostic(src,selector string,profile *typedIRInitializedLibraryDiagnosticProfile)(*IRProgram,error){
    return loadTypedIRWithOwnedArchiveIntentAndLibraryDiagnosticProfile(src,selector,"omit","","","",false,nil,"","",false,nil,false,profile)
}
func loadTypedIRWithOwnedArchiveIntentAndLibraryDiagnosticProfile(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool,maintenanceModules *typedIRMaintenanceModuleSnapshot,sourceManifest,ordinaryManifest string,allowArchives bool,owned *typedIROwnedV7Input,author bool,libraryDiagnostic *typedIRInitializedLibraryDiagnosticProfile,archiveDiagnostics ...*typedIRDiagnosticTxn)(*IRProgram,error){
    return loadTypedIRWithPrivatePureSDKDiagnostic(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,maintenanceModules,sourceManifest,ordinaryManifest,allowArchives,owned,author,libraryDiagnostic,false,archiveDiagnostics...)
}
func loadTypedIRWithPrivatePureSDKDiagnostic(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool,maintenanceModules *typedIRMaintenanceModuleSnapshot,sourceManifest,ordinaryManifest string,allowArchives bool,owned *typedIROwnedV7Input,author bool,libraryDiagnostic *typedIRInitializedLibraryDiagnosticProfile,pureSDK bool,archiveDiagnostics ...*typedIRDiagnosticTxn)(*IRProgram,error){
    // Compatibility of the already-qualified private UTF16 experiment.
    key:="";if pureSDK{key="unicode/utf16"}
    return loadTypedIRWithPrivateSDKSourceSpecDiagnostic(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,maintenanceModules,sourceManifest,ordinaryManifest,allowArchives,owned,author,libraryDiagnostic,key,archiveDiagnostics...)
}
func loadTypedIRWithPrivateSDKSourceSpecDiagnostic(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool,maintenanceModules *typedIRMaintenanceModuleSnapshot,sourceManifest,ordinaryManifest string,allowArchives bool,owned *typedIROwnedV7Input,author bool,libraryDiagnostic *typedIRInitializedLibraryDiagnosticProfile,sdkKey string,archiveDiagnostics ...*typedIRDiagnosticTxn)(*IRProgram,error){
    return loadTypedIRWithPrivateSDKSourceIntentDiagnostic(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,maintenanceModules,sourceManifest,ordinaryManifest,allowArchives,owned,author,libraryDiagnostic,sdkKey,nil,"",archiveDiagnostics...)
}

// Private input-owned source transaction; the legacy public key parser is
// unchanged and cannot reach this new branch.
func loadTypedIRWithPrivateInitializedSDKSource(src,selector string,intent *typedIRSDKInitializedSourceIntent)(*IRProgram,error){
    frozen,err:=typedIRSDKFreezeInitializedIntent(intent)
    if err!=nil{return nil,err}
    return loadTypedIRWithPrivateSDKSourceIntentDiagnostic(src,selector,"omit","","","",false,nil,"","",false,nil,false,nil,"",frozen,"")
}

// The product request carries only an import path. Actual source intent is
// derived from this loader's frozen real SDK/source selection, not callers.
func loadTypedIRWithSDKSourcePackage(src,selector,path string)(*IRProgram,error){
    if !typedIRSDKInitSelectionPath(path){return nil,fmt.Errorf("different selected SDK dependency path")}
    return loadTypedIRWithPrivateSDKSourceIntentDiagnostic(src,selector,"omit","","","",false,nil,"","",false,nil,false,nil,"",nil,path)
}

func loadTypedIRWithPrivateSDKSourceIntentDiagnostic(src,selector,tests,externalManifest,capsuleManifest,nativeManifest string,localV3Pending bool,maintenanceModules *typedIRMaintenanceModuleSnapshot,sourceManifest,ordinaryManifest string,allowArchives bool,owned *typedIROwnedV7Input,author bool,libraryDiagnostic *typedIRInitializedLibraryDiagnosticProfile,sdkKey string,sdkIntent *typedIRSDKInitializedSourceIntent,sdkRequested string,archiveDiagnostics ...*typedIRDiagnosticTxn)(*IRProgram,error){
    pureSDK:=sdkKey!=""||sdkIntent!=nil||sdkRequested!=""
    if sdkRequested!=""&&(!typedIRSDKInitSelectionPath(sdkRequested)||sdkKey!=""||sdkIntent!=nil){return nil,fmt.Errorf("conflicting selected SDK source owners")}
    if sdkKey!=""{if sdkIntent!=nil{return nil,fmt.Errorf("conflicting SDK source intents")};if _,ok:=typedIRPureSDKSpecForKey(sdkKey);!ok{return nil,fmt.Errorf("unknown exact private SDK source corpus")}}
    if sdkIntent!=nil{frozen,err:=typedIRSDKFreezeInitializedIntent(sdkIntent);if err!=nil{return nil,err};sdkIntent=frozen}

    if pureSDK&&(tests!="omit"||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||localV3Pending||maintenanceModules!=nil||sourceManifest!=""||ordinaryManifest!=""||allowArchives||owned!=nil||author||libraryDiagnostic!=nil||len(archiveDiagnostics)!=0){return nil,fmt.Errorf("different exact private SDK diagnostic profile")}

    if libraryDiagnostic!=nil{
        *libraryDiagnostic=typedIRInitializedLibraryDiagnosticProfile{}
        if tests!="omit"||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||localV3Pending||
            maintenanceModules!=nil||sourceManifest!=""||ordinaryManifest!=""||allowArchives||owned!=nil||author||len(archiveDiagnostics)!=0{
            return nil,fmt.Errorf("different ordinary initialized-library diagnostic source profile")
        }
    }
	ownedArchive:=author||owned!=nil&&owned.archiveSourceIntent()
	if ownedArchive&&(!allowArchives||author&&owned!=nil||tests!="omit"||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||maintenanceModules!=nil||localV3Pending||sourceManifest!=""||ordinaryManifest!=""){return nil,fmt.Errorf("archived owned source requires a distinct explicit fresh ordinary profile")}

	if owned!=nil&&(allowArchives&&!ownedArchive||tests!="omit"||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||maintenanceModules!=nil&&!typedIROwnedMaintenanceSchemaSupported(owned.manifest.Schema)||localV3Pending||sourceManifest!=""||ordinaryManifest!=""||len(archiveDiagnostics)>0&&archiveDiagnostics[0]!=nil&&!ownedArchive){
		return nil,fmt.Errorf("v7 owned resources require separate ordinary checked source")
	}
	if len(archiveDiagnostics)>1{return nil,fmt.Errorf("different archive diagnostic transaction")}
	if allowArchives&&(tests!="omit"||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||localV3Pending||sourceManifest!=""){
		return nil,fmt.Errorf("archived ordinary source requires a distinct ordinary checked command")
	}

	maintenanceProfile:=maintenanceModules!=nil
	ordinaryProfile:=ordinaryManifest!=""
	if ordinaryProfile&&(tests!="omit"||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||maintenanceProfile||localV3Pending||sourceManifest!=""){
		return nil,fmt.Errorf("explicit ordinary local resources require a distinct ordinary checked command")
	}
	selectedSourceProfile:=sourceManifest!=""
	if selectedSourceProfile&&(tests!="omit"||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||maintenanceProfile||localV3Pending){return nil,fmt.Errorf("explicit selected source dispositions require an ordinary command without maintenance, external, capsule or test authority")}
	exampleProof:=tests==typedIRExampleSourceProofMode
	if exampleProof&&(externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||localV3Pending||maintenanceModules!=nil||sourceManifest!=""||ordinaryManifest!=""||allowArchives||owned!=nil||author||libraryDiagnostic!=nil||pureSDK||len(archiveDiagnostics)!=0){return nil,fmt.Errorf("private Example source proof requires ordinary local selection")}
	if tests!="omit"&&tests!="unit"&&!exampleProof{return nil,fmt.Errorf("typed-ir supports production commands or all original Test roots under --tests unit")}
	root,err:=filepath.Abs(src)
	if err!=nil{return nil,err}
	root,err=filepath.EvalSymlinks(root)
	if err!=nil{return nil,err}
	modInfo,e:=os.Lstat(filepath.Join(root,"go.mod"))
	if e!=nil||!modInfo.Mode().IsRegular(){return nil,fmt.Errorf("expected regular local go.mod at source root")}
	if sumInfo,e:=os.Lstat(filepath.Join(root,"go.sum"));e==nil&&!sumInfo.Mode().IsRegular(){return nil,fmt.Errorf("go.sum must be a regular local module file")}else if e!=nil&&!os.IsNotExist(e){return nil,e}
	var sdkCallerModules []typedIRSDKInitializedCallerModule
	if sdkRequested!=""{sdkCallerModules,err=typedIRSDKInitializedCallerModules(root);if err!=nil{return nil,err}}
	if maintenanceProfile{
		captured,err:=typedIRCaptureMaintenanceModules(root)
		if err!=nil{return nil,err}
		*maintenanceModules=captured
	}
	archiveResource,resourceManifestSHA,err:=typedIRManualOrdinaryArchiveIntent(root,ordinaryManifest)
    if err!=nil{return nil,err}
    if ordinaryProfile&&allowArchives!=archiveResource{return nil,fmt.Errorf("different explicit ordinary resource archive schema")}
	var selectedSourceModules *typedIRMaintenanceModuleSnapshot
	if selectedSourceProfile||ordinaryProfile||owned!=nil||ownedArchive{
		captured,err:=typedIRCaptureMaintenanceModules(root);if err!=nil{return nil,err}
		selectedSourceModules=&captured
		if owned!=nil{owned.modules=selectedSourceModules}
	}
	var externalPlan *typedIRExternalPlan
	var externalValuePlan *typedIRExternalValueStartupPlan
	var externalValueStartup *typedIRExternalValueStartupProof
	if externalManifest!=""{
		if tests!="omit"{return nil,fmt.Errorf("explicit external manual source requires a production command")}
		externalPlan,externalValuePlan,err=readTypedIRExternalPlans(root,externalManifest);if err!=nil{return nil,err}
	}
	if localV3Pending&&externalValuePlan==nil{return nil,fmt.Errorf("combined manual source requires the explicit external initialized value capsule")}
	var capsulePlan *typedIRDependencyCapsulePlan
	if (capsuleManifest!="")!=(nativeManifest!=""){return nil,fmt.Errorf("explicit dependency capsule requires the actual fixed native artifact receipt")}
	if capsuleManifest!=""{
		if externalManifest!=""||tests!="omit"{return nil,fmt.Errorf("different explicit ordinary fixed dependency capsule route")}
		capsulePlan,err=readTypedIRDependencyCapsulePlan(root,capsuleManifest)
		if err!=nil{return nil,err}
		if capsulePlan==nil{return nil,fmt.Errorf("missing actual explicit dependency capsule source plan")}
	}
	if selector==""{selector="."}
	if selector!="."&&(!strings.HasPrefix(selector,"./")||strings.Contains(selector,"...")||
		"./"+filepath.ToSlash(filepath.Clean(selector))!=selector){
		return nil,fmt.Errorf("typed-ir requires one clean module-relative package directory")
	}
	dir,err:=filepath.EvalSymlinks(filepath.Join(root,selector))
	if err!=nil||!in(root,dir){return nil,fmt.Errorf("selected package directory is outside the module")}
	envArgs:=[]string{"env","-json","GOOS","GOARCH","GOFLAGS","GOVERSION","GOROOT","GOPROXY","GONOPROXY","GOSUMDB","GOVCS","GOAMD64","GOEXPERIMENT"}
	fixedExternalProfile:=externalPlan!=nil||capsulePlan!=nil
	fixedSourceProfile:=fixedExternalProfile||maintenanceProfile||selectedSourceProfile||ordinaryProfile||owned!=nil||ownedArchive
	// The explicit SDK source receipt and actual source selection must
	// share a frozen Go launcher, without inheriting the external,
	// maintenance or archive authority of fixedSourceProfile.
	freezeSourceProfile:=fixedSourceProfile||pureSDK
	if freezeSourceProfile||allowArchives||exampleProof{
		envArgs=append(envArgs,"CGO_ENABLED","GOENV","GOPATH","GOMODCACHE","GOCACHE","GO111MODULE","GOFIPS140","GOCACHEPROG")
	}
	if capsulePlan!=nil||maintenanceProfile||selectedSourceProfile||ordinaryProfile||allowArchives||owned!=nil||pureSDK||exampleProof{envArgs=append(envArgs,"GODEBUG")}
	probe:=typedIRGoCommand(root,envArgs...)
	raw,err:=typedIRGoCommandOutput(probe,"env")
	if err!=nil{return nil,err}
	var environment typedIRGoEnvironment
	if err=json.Unmarshal(raw,&environment);err!=nil{return nil,err}
    sdkToolDigest:=""
    if sdkRequested!=""{
        if !typedIRExampleGOENVDisabled(probe.Env,environment.GOENV){return nil,fmt.Errorf("selected SDK package requires explicit GOENV=off")}
        sdkToolDigest,err=typedIRSDKInitCaptureLauncher(environment,probe.Path)
        if err!=nil{return nil,err}
    }
    if sdkIntent!=nil{
        // The selected source intent binds the actual pinned launcher
        // before any selected source metadata or checker is accepted.
        if !typedIRExampleGOENVDisabled(probe.Env,environment.GOENV)||environment.GOROOT!=sdkIntent.GoRoot{return nil,fmt.Errorf("different explicit initialized SDK Go environment")}
        if err:=typedIRSDKInitCheckGoTool(sdkIntent,probe.Path);err!=nil{return nil,err}
    }
	if fixedSourceProfile&&(environment.GOPROXY!="off"||environment.GONOPROXY!="none"||environment.GOSUMDB!="off"||environment.GOVCS!="*:off"){
		if maintenanceProfile{return nil,fmt.Errorf("manual maintenance requires effective cache-only Go dependency resolution")}
		return nil,fmt.Errorf("explicit external manual source requires effective cache-only Go dependency resolution")
	}
	alternate,err:=typedIRHasAlternateSourceMetadata(environment.GOFLAGS)
	if err!=nil{return nil,err}
	if alternate{return nil,fmt.Errorf("typed-ir source overlays and alternate module files are not yet supported")}
	if exampleProof&&(environment.GOVERSION!="go1.26.3"||environment.GOOS!="linux"||environment.GOARCH!="amd64"||environment.GOAMD64!="v1"||environment.GOFLAGS!=""||environment.GOEXPERIMENT!=""||environment.CGO_ENABLED!="0"||!typedIRExampleGOENVDisabled(probe.Env,environment.GOENV)||environment.GOPROXY!="off"||environment.GONOPROXY!="none"||environment.GOSUMDB!="off"||environment.GOVCS!="*:off"||environment.GOFIPS140!="off"||environment.GODEBUG!=""||environment.GOCACHEPROG!=""){return nil,fmt.Errorf("private Example source proof requires pinned ordinary local Go profile")}
	var testingReceipt []byte
	if tests=="unit"{testingReceipt,err=typedIRTestingProfile(environment.GOVERSION,environment.GOROOT);if err!=nil{return nil,err}}
	// The shared memory/runtime ABI is first qualified for this Go target.
	if environment.GOOS!="linux"||environment.GOARCH!="amd64"{return nil,fmt.Errorf("typed-ir memory ABI currently requires Go linux/amd64")}
	if fixedSourceProfile&&(environment.GOVERSION!="go1.26.3"||environment.GOFLAGS!=""||
		environment.GOAMD64!="v1"||environment.CGO_ENABLED!="0"||environment.GOEXPERIMENT!=""){
		if maintenanceProfile{return nil,fmt.Errorf("manual maintenance requires Go1.26.3 linux/amd64 v1, cgo off, no experiments or Go flags")}
		return nil,fmt.Errorf("explicit external manual source requires the pinned ordinary Go target/profile")
	}
	if maintenanceProfile&&(environment.GODEBUG!=""||environment.GOFIPS140!="off"||environment.GOCACHEPROG!=""){
		return nil,fmt.Errorf("manual maintenance requires the pinned ordinary non-FIPS Go profile with no GODEBUG or cache program")
	}
	if capsulePlan!=nil&&!typedIRDependencyCapsuleProfile(environment){
		return nil,fmt.Errorf("explicit dependency capsule requires the fixed ordinary cache-only non-FIPS launch profile")
	}
	if (selectedSourceProfile||ordinaryProfile)&&!typedIRDependencyCapsuleProfile(environment){return nil,fmt.Errorf("explicit selected source dispositions require the fixed ordinary cache-only non-FIPS launch profile")}
	if (owned!=nil||ownedArchive)&&!typedIRDependencyCapsuleProfile(environment){return nil,fmt.Errorf("v7 owned resources require the fixed ordinary cache-only non-FIPS launch profile")}
	var frozenExternalEnv []string
	var releaseExternalEnv func()error
	if freezeSourceProfile{
		var frozenFile string
		frozenExternalEnv,frozenFile,releaseExternalEnv,err=typedIRFreezeExternalGoEnvironment(probe,environment)
		if err!=nil{return nil,err}
		defer func(){if releaseExternalEnv!=nil{_ = releaseExternalEnv()}}()
		check,err:=typedIRGoCommandOutput(typedIRFrozenGoCommand(probe,frozenExternalEnv,envArgs...),"env")
		if err!=nil{return nil,err}
		var effective typedIRGoEnvironment
		if err=json.Unmarshal(check,&effective);err!=nil{return nil,err}
		want:=environment
		want.GOENV=frozenFile;if frozenFile=="off"{want.GOENV=""}
		if effective!=want{return nil,fmt.Errorf("effective pinned external Go environment changed before source selection")}
	}
	sizes:=types.SizesFor("gc",environment.GOARCH)
	if sizes==nil{return nil,fmt.Errorf("unknown Go target architecture %s",environment.GOARCH)}
	intBits:=int(sizes.Sizeof(types.Typ[types.Int])*8)
	if intBits!=32&&intBits!=64{return nil,fmt.Errorf("unsupported Go int width %d",intBits)}
	if sizes.Sizeof(types.Typ[types.Uintptr])*8!=int64(intBits){return nil,fmt.Errorf("different Go uintptr target width")}

	listArgs:=[]string{"list","-mod=readonly","-deps","-export","-compiled","-json"}
	if tests=="unit"||exampleProof{listArgs=append(listArgs,"-test")}
	listArgs=append(listArgs,selector)
	controlledArchiveDiscovery:=allowArchives&&typedIROrdinaryArchiveEligible(root,probe,environment)
    if len(archiveDiagnostics)==1&&archiveDiagnostics[0]!=nil&&archiveDiagnostics[0].opts.ArchiveModuleLimit!=0&&!controlledArchiveDiscovery{
        return nil,fmt.Errorf("expanded archive source requires actual fixed GOENV=off cache-only selection")
    }
    if (archiveResource||ownedArchive)&&!controlledArchiveDiscovery{return nil,fmt.Errorf("explicit archived resource requires actual fixed GOENV=off cache-only selection")}
	if controlledArchiveDiscovery&&maintenanceProfile{
		// The archive's repeated source selections use exactly the
		// already verified frozen maintenance environment (GOENV=off),
		// not the unfrozen original launcher or a released config file.
		probe=typedIRFrozenGoCommand(probe,frozenExternalEnv,envArgs...)
		if !typedIROrdinaryArchiveEligible(root,probe,environment){return nil,fmt.Errorf("different controlled archived maintenance launch profile")}
	}
	if controlledArchiveDiscovery&&len(archiveDiagnostics)==1&&archiveDiagnostics[0]!=nil{
		if err=archiveDiagnostics[0].bindArchiveCache(environment.GOMODCACHE);err!=nil{return nil,err}
	}
	if freezeSourceProfile{
		raw,err=typedIRGoCommandOutput(typedIRFrozenGoCommand(probe,frozenExternalEnv,listArgs...),"list")
	}else if controlledArchiveDiscovery{
		// No archive candidate can start from legacy ambient selection.
		// Both probes use the same captured, cache-only, GOENV=off launcher.
		raw,err=typedIRGoCommandOutput(typedIRFrozenGoCommand(probe,probe.Env,listArgs...),"list")
	}else if exampleProof{
		// Use the same captured explicit GOENV=off launcher/environment
		// that produced the verified empty effective GOENV, not a fresh
		// ambient environment for the actual selected test variants.
		raw,err=typedIRGoCommandOutput(typedIRFrozenGoCommand(probe,probe.Env,listArgs...),"list")
	}else if libraryDiagnostic!=nil{
        var certified bool
        list:=typedIRListCommand(root,environment.GOFLAGS,listArgs...)
        raw,err,certified=typedIRInitializedLibraryDiagnosticList(probe,environment,list,libraryDiagnostic)
        if !certified{raw,err=typedIRGoCommandOutput(list,"list")}
    }else{raw,err=typedIRListOutput(root,environment.GOFLAGS,listArgs...)}
	if err!=nil{return nil,err}
	if maintenanceProfile{
		if err=typedIRRecheckMaintenanceModules(root,maintenanceModules);err!=nil{return nil,err}
		if allowArchives&&!controlledArchiveDiscovery&&typedIRArchivedRowsContainDependency(raw){
			return nil,fmt.Errorf("archived maintenance requires the actual controlled cache-only GOENV=off source profile")
		}
	}
	if selectedSourceModules!=nil{if err=typedIRRecheckMaintenanceModules(root,selectedSourceModules);err!=nil{return nil,err}}
	if releaseExternalEnv!=nil{
		if err=releaseExternalEnv();err!=nil{return nil,fmt.Errorf("could not remove frozen Go environment configuration")}
		releaseExternalEnv=nil
	}
	c:=&Compiler{root:root,workspaceOff:true,fs:token.NewFileSet(),pkgs:map[string]*Package{},files:map[string][]byte{}}
	l:=&typedIRLoader{c:c,sizes:sizes,captured:map[*ast.File][]byte{}}
	var archive *typedIROrdinaryArchivedSource
	if controlledArchiveDiscovery&&typedIRArchivedRowsContainDependency(raw){
		if ownedArchive{
			raw,archive,err=prepareTypedIROrdinaryArchivedSourceWithOwnedIntent(root,dir,probe,environment,envArgs,listArgs,author,archiveDiagnostics...)
		}else{
			raw,archive,err=prepareTypedIROrdinaryArchivedSourceWithResourceIntent(root,dir,probe,environment,envArgs,listArgs,archiveResource,archiveDiagnostics...)
		}
		if err!=nil{return nil,err}
		l=archive.graph.checker
		c=l.c
		environment=archive.env
	}else if ownedArchive{return nil,fmt.Errorf("missing actual selected archived owned dependency graph")}
	if len(archiveDiagnostics)==1&&archiveDiagnostics[0]!=nil&&archiveDiagnostics[0].opts.ArchiveModuleLimit!=0&&(archive==nil||archive.moduleLimit!=archiveDiagnostics[0].opts.ArchiveModuleLimit){return nil,fmt.Errorf("expanded archive source requires an actual ordinary selected external-module graph")}
	exports:=map[string]string{}
	listed:=map[string]bool{}
	stockPaths:=map[string]bool{}
	stockMetadata:=map[string]GoPackage{}
	stockCompiled:=map[string][]string{}
	var externalCompiled []string // actual selected driver CompiledGoFiles for explicit owner only
	var capsuleRows []typedIRSelectedListPackage
	var list []GoPackage
	dec:=json.NewDecoder(bytes.NewReader(raw))
	for{
		var listedSource typedIRSelectedListPackage
		if err=dec.Decode(&listedSource);err==io.EOF{break}else if err!=nil{return nil,err}
		q:=listedSource.GoPackage
		if capsulePlan!=nil||selectedSourceProfile{capsuleRows=append(capsuleRows,listedSource)}
		if q.ImportPath==""||listed[q.ImportPath]{return nil,fmt.Errorf("invalid or duplicate Go package metadata")}
		listed[q.ImportPath]=true
		if q.Export!=""{exports[q.ImportPath]=q.Export}
		if q.Standard&&q.Goroot{
			stockPaths[q.ImportPath]=true;stockMetadata[q.ImportPath]=q
			stockCompiled[q.ImportPath]=append([]string(nil),listedSource.CompiledGoFiles...)
		}
		if externalPlan!=nil&&q.ImportPath==externalPlan.spec.PackagePath{
			externalCompiled=append([]string(nil),listedSource.CompiledGoFiles...)
		}
		list=append(list,q)
	}
	var selectedSourceDispositions *typedIRSelectedSourceDispositions
	var privateInitializerPartition *typedIRSelectedPrivateInitializerPartition
	var localResourceSource *typedIRManualLocalResourceSource
	if selectedSourceProfile{
		selectedSourceDispositions,err=prepareTypedIRSelectedSourceDispositions(root,selector,environment,capsuleRows,sourceManifest)
		if err!=nil{return nil,err};if selectedSourceDispositions==nil{return nil,fmt.Errorf("missing actual selected source disposition plan")}
	}
	var capsuleSelection *typedIRDependencyCapsuleSelection
	var capsuleLocal *typedIRDependencyCapsuleLocalDisposition
	if capsulePlan!=nil{
		capsuleSelection,err=prepareTypedIRDependencyCapsuleSelection(root,selector,environment,capsuleRows)
		if err!=nil{return nil,err}
		if roles:=capsulePlan.localRoles();roles!=nil{
			capsuleLocal,err=prepareTypedIRDependencyCapsuleLocalDispositionVersion(capsuleSelection,roles,capsulePlan.localV4())
			if err!=nil{return nil,err}
			// The fixed source-only dependency checker precedes the
			// canonical local checker. Refuse a reverse source edge.
			for _,row:=range capsuleSelection.rows{
				if typedIRDependencyCapsuleLocal(&row){continue}
				for _,raw:=range row.Imports{
					path:=raw;if mapped:=row.ImportMap[raw];mapped!=""{path=mapped}
					if typedIRDependencyCapsuleLocal(capsuleSelection.byPath[path]){return nil,fmt.Errorf("nonlocal capsule source imports local checker owner: %s",path)}
				}
			}
		}
	}
	var selection *typedIRTestSelection
	if tests=="unit"||exampleProof{
		selection,err=prepareTypedIRTestSelection(list,dir)
		if err!=nil{return nil,err}
		l.logical=selection.logical
	}
	selected:=0
	for _,metadata:=range list{
		if archive!=nil||metadata.Standard&&metadata.Goroot{continue}
		key:=metadata.ImportPath
		if externalPlan!=nil&&key==externalPlan.spec.PackagePath{
			if l.externalSource!=nil{return nil,fmt.Errorf("duplicate selected external source owner")}
			var owner *typedIRExternalSourceOwner
			if externalValuePlan!=nil{
				proof,err:=externalValuePlan.checkSelected(metadata,externalCompiled,c.fs,sizes);if err!=nil{return nil,err}
				if proof==nil||proof.owner==nil||proof.plan!=externalValuePlan||externalValuePlan.base!=externalPlan{return nil,fmt.Errorf("different explicit external value startup owner")}
				externalValueStartup,owner=proof,proof.owner
			}else{
				var err error
				owner,err=externalPlan.checkSelected(metadata,externalCompiled,c.fs,sizes);if err!=nil{return nil,err}
			}
			l.externalSource=owner
			continue // source-check-only, never a generated local c.pkgs entry
		}
		if capsulePlan!=nil&&metadata.Module!=nil&&!metadata.Module.Main{
			// All selected nonlocal source owners will be checked by
			// the actual explicit capsule plan before local checker
			// import. Do not insert a generated local body or stock grant.
			continue
		}
		if selection!=nil{
			if _,keep:=selection.source[key];!keep{continue}
			metadata.ImportPath=selection.logical[key]
		}else if metadata.ForTest!=""{return nil,fmt.Errorf("typed-ir production route cannot include a test variant")}
		if len(metadata.EmbedFiles)+len(metadata.EmbedPatterns)!=0{return nil,fmt.Errorf("typed-ir embedded source data not yet lowered: %s",key)}
		selectedForeign:=selectedSourceDispositions!=nil&&selectedSourceDispositions.allowsAssembly(key)
		// The canonical subset role was checked against the complete
		// actual selected foreign roster above. Actual physical foreign
		// source and bodyless declarations are proved after the checker;
		// this permits only checking the original Go declarations.
		if capsuleLocal!=nil&&capsuleLocal.subsetSchema&&capsuleLocal.roles[key]==typedIRDependencyCapsuleGeneratedSubset&&
			typedIRDependencyCapsuleLocal(capsuleLocal.selection.byPath[key]){selectedForeign=true}
		if len(metadata.CgoFiles)+len(metadata.SFiles)+len(metadata.CFiles)+len(metadata.CXXFiles)+len(metadata.MFiles)+len(metadata.FFiles)+len(metadata.SwigFiles)+len(metadata.SwigCXXFiles)+len(metadata.SysoFiles)!=0&&
			(capsuleLocal==nil||!capsuleLocal.sourceOnly(key))&&!selectedForeign {
			return nil,fmt.Errorf("typed-ir source package has foreign code: %s",key)
		}
		if len(metadata.GoFiles)==0||!filepath.IsAbs(metadata.Dir){return nil,fmt.Errorf("missing ordinary Go source: %s",key)}
		if metadata.Module==nil||!metadata.Module.Main{return nil,fmt.Errorf("typed-ir source dependency outside selected main module: %s",key)}
		moduleDir,e:=filepath.EvalSymlinks(metadata.Module.Dir)
		if e!=nil||filepath.Clean(moduleDir)!=root{return nil,fmt.Errorf("typed-ir source dependency has a different main module root: %s",key)}
		packageDir,e:=filepath.EvalSymlinks(metadata.Dir)
		if e!=nil||!in(root,packageDir){return nil,fmt.Errorf("typed-ir source package directory outside selected root: %s",key)}
		metadata.Dir=packageDir
		p:=&Package{GoPackage:metadata}
		for _,name:=range metadata.GoFiles{
			physical:=filepath.Join(metadata.Dir,name)
			if filepath.IsAbs(name)||!in(metadata.Dir,physical)||!in(root,physical){return nil,fmt.Errorf("invalid Go source filename")}
			actual,e:=filepath.EvalSymlinks(physical)
			if e!=nil||actual!=physical||!in(root,actual){return nil,fmt.Errorf("typed-ir source file is not a canonical local file: %s",name)}
			info,e:=os.Stat(actual);if e!=nil||!info.Mode().IsRegular(){return nil,fmt.Errorf("typed-ir source file is not regular: %s",name)}
			content,err:=os.ReadFile(actual)
			if err!=nil{return nil,err}
			source,err:=parser.ParseFile(c.fs,physical,content,parser.ParseComments|parser.SkipObjectResolution)
			if err!=nil{return nil,err}
			p.Files=append(p.Files,source)
			l.captured[source]=content
		}
		c.pkgs[key]=p
		if selection==nil&&!metadata.DepOnly&&filepath.Clean(metadata.Dir)==filepath.Clean(dir){selected++}
	}
	if archive==nil&&selection==nil&&selected!=1{return nil,fmt.Errorf("expected exactly one ordinary selected source package")}
	if selection!=nil&&len(c.pkgs)!=len(selection.source){return nil,fmt.Errorf("incomplete typed original test source graph")}
	if externalPlan!=nil&&(l.externalSource==nil||externalPlan.owner!=l.externalSource){return nil,fmt.Errorf("explicit external source dependency was not selected")}
	if archive==nil{
		l.external=importer.ForCompiler(c.fs,"gc",func(path string)(io.ReadCloser,error){
			// The independent export corroboration in the external source
			// check does not become a second object in this stock importer.
			if externalPlan!=nil&&path==externalPlan.spec.PackagePath{return nil,fmt.Errorf("external package must retain its actual canonical source checker identity")}
			if capsuleSelection!=nil{
				row:=capsuleSelection.byPath[path]
				if row==nil||!row.Standard{return nil,fmt.Errorf("dependency capsule external package must retain its actual canonical source checker identity")}
			}
			if exports[path]==""{return nil,fmt.Errorf("missing selected stock package export: %s",path)}
			return os.Open(exports[path])
		})
		c.ext=l.external
	}
	var capsuleInput *typedIRDependencyCapsuleInput
	if capsulePlan!=nil{
		if err=capsulePlan.prepareSelected(capsuleSelection,c.fs,sizes,l.external);err!=nil{return nil,err}
		l.capsulePlan,l.capsuleSelection=capsulePlan,capsuleSelection
		native,err:=prepareTypedIRDependencyCapsuleNativeInput(capsuleSelection,nativeManifest,capsuleLocal!=nil)
		if err!=nil{return nil,err}
		capsuleInput=&typedIRDependencyCapsuleInput{plan:capsulePlan,selection:capsuleSelection,native:native}
		if capsuleLocal==nil{
			sourceSHA,err:=capsulePlan.checkNativeSourceSnapshot(native.sourceSnapshot)
			if err!=nil{return nil,err}
			if sourceSHA!=native.spec.SourceSHA256{return nil,fmt.Errorf("different actual native dependency source snapshot")}
			capsuleInput.sourceSHA=sourceSHA
		}
	}
	if pureSDK{
        if archive!=nil||l.external==nil{return nil,fmt.Errorf("different exact private SDK diagnostic loader")}
        if sdkRequested!=""{
            sdkIntent,err=typedIRSDKInitCaptureSelectedIntent(environment,probe.Path,sdkToolDigest,list,stockMetadata,stockCompiled,sdkRequested)
            if err!=nil{return nil,err}
        }
        if sdkIntent!=nil{
            l.pureSDK,err=prepareTypedIRInitializedSDKSource(l,environment,list,stockMetadata,stockCompiled,sdkIntent)
        }else{l.pureSDK,err=prepareTypedIRPureSDKDiagnosticSource(l,environment,list,stockMetadata,stockCompiled,sdkKey)}
        if err!=nil{return nil,err}
        if sdkRequested!=""{if err=l.pureSDK.bindInitializedPublicSelection(probe,frozenExternalEnv,envArgs,listArgs,environment,raw,sdkCallerModules);err!=nil{return nil,err}}
        // Check and corroborate the canonical real source before any user
        // package can obtain an import object.
        if _,err=l.check(l.pureSDK.path);err!=nil{return nil,err}
        if err=l.pureSDK.checkChecked(l);err!=nil{return nil,err}
        delete(stockPaths,l.pureSDK.path)
    }
	for _,key:=range c.keys(){if _,err=l.check(key);err!=nil{return nil,err}}
	if capsuleLocal!=nil{
		if capsuleInput==nil||capsuleInput.plan!=capsulePlan{return nil,fmt.Errorf("different actual explicit local checker plan")}
		if err=capsuleLocal.bindChecked(l);err!=nil{return nil,err}
		if err=capsulePlan.bindSelectedLocals(capsuleLocal);err!=nil{return nil,err}
		sourceSHA,err:=capsulePlan.checkNativeSourceSnapshot(capsuleInput.native.sourceSnapshot)
		if err!=nil{return nil,err}
		if sourceSHA!=capsuleInput.native.spec.SourceSHA256{return nil,fmt.Errorf("different actual native dependency source snapshot")}
		capsuleInput.sourceSHA=sourceSHA
		if capsulePlan.localV5(){
			if selectedSourceDispositions!=nil||capsuleLocal==nil||len(capsulePlan.manifest.LocalResources)!=1{
				return nil,fmt.Errorf("different explicit v5 local nominal resource checked source")
			}
			localResourceSource,err=prepareTypedIRManualLocalResourceCheckedSource(c,capsuleLocal,capsulePlan.manifest.LocalResources[0])
			if err!=nil{return nil,err}
			if localResourceSource==nil{return nil,fmt.Errorf("missing actual local nominal resource checked source")}
		}
		if capsulePlan.localV4(){
			if selectedSourceDispositions!=nil{return nil,fmt.Errorf("conflicting actual ordinary and capsule source dispositions")}
			selectedSourceDispositions,err=prepareTypedIRSelectedSourceDispositionsForCapsule(capsuleLocal,capsulePlan.localSubsetForeignSpecs())
			if err!=nil{return nil,err}
			if selectedSourceDispositions==nil{return nil,fmt.Errorf("missing actual generated subset foreign source receipt")}
			if specs:=capsulePlan.localSubsetPrivateSpecs();len(specs)!=0{
				privateInitializerPartition,err=prepareTypedIRSelectedPrivateInitializerPartition(capsuleLocal,specs)
				if err!=nil{return nil,err}
				if privateInitializerPartition==nil{return nil,fmt.Errorf("missing actual generated subset private initializer source receipt")}
			}
		}
	}
	if selectedSourceProfile{
		if selectedSourceDispositions==nil{return nil,fmt.Errorf("missing actual ordinary selected source disposition")}
		if err=selectedSourceDispositions.bindChecked(l);err!=nil{return nil,err}
	}
	ordinary,err:=prepareTypedIRManualOrdinaryResourceInput(c,ordinaryManifest,l.captured)
	if err!=nil{return nil,err}
    if ordinaryProfile&&(ordinary==nil||archiveResource&&externalSHA(ordinary.raw)!=resourceManifestSHA||
        archiveResource!=(typedIRManualArchiveResourceSchema(ordinary.manifest.Schema))||
        archiveResource!=(archive!=nil)||archiveResource&&(archive.graph==nil||archive.graph.resourceForeign==nil||archive.compatibility!=nil)){
        return nil,fmt.Errorf("different actual explicit archived resource source and manifest transaction")
    }
	p,err:=newTypedIRProgramWithOwnedLifecycleAndPureSDKDiagnostic(c,capsuleLocal,selectedSourceDispositions,privateInitializerPartition,ordinary,archive,localResourceSource,owned,l.pureSDK,l.captured)
	if err!=nil{
        if ownedArchive&&len(archiveDiagnostics)==1&&archiveDiagnostics[0]!=nil&&archiveDiagnostics[0].archiveAdmission!=nil{
            report:=archiveDiagnostics[0].archiveAdmission
            // An original source acquisition can succeed while a manual
            // binding/startup proof refuses. Preserve measured source-only
            // observations, never assign actual IR or emission coverage.
            if report.NormalFailure==""{report.NormalFailure=err.Error()}
            if refusal,ok:=err.(*typedIROwnedV11CutRefusal);ok&&owned!=nil&&owned.archiveSourceIntent()&&archive!=nil&&
                archive.graph!=nil&&archive.graph.ownedSource!=nil{
                proposed,e:=typedIRArchivedOwnedStartupProposedCut(owned.archiveCut,refusal.Source)
                if e==nil{report.OwnedStartupCandidates,e=typedIRArchivedOwnedStartupCandidateCensus(archive.graph.ownedSource.report,proposed)}
                if e!=nil{report.OwnedStartupCandidateFailure=e.Error()}
            }
        }
        return nil,err
    }
	if selectedSourceProfile||ordinaryProfile{
		if p.Entry==0||selectedSourceModules==nil{return nil,fmt.Errorf("explicit selected source dispositions require the actual ordinary command")}
		p.selectedSourceModules=selectedSourceModules
	}
	p.IntBits=intBits
	p.GoSizes=l.sizes
	p.StockPaths=stockPaths
	p.StockProfile=&typedIRStockProfile{GoRoot:environment.GOROOT,GoVersion:environment.GOVERSION,
		GoOS:environment.GOOS,GoArch:environment.GOARCH,GoFlags:environment.GOFLAGS,
		GoAMD64:environment.GOAMD64,GoExperiment:environment.GOEXPERIMENT,
		packages:stockMetadata,compiledGoFiles:stockCompiled}
	if l.pureSDK!=nil{if err=l.pureSDK.checkProgram(p);err!=nil{return nil,err}}
	if capsuleInput!=nil{
		if p.Entry==0||int(p.Entry)>=len(p.Symbols){return nil,fmt.Errorf("missing actual dependency capsule command entry")}
		source:=p.SourcePackage(p.Symbols[p.Entry].Package)
		if source==nil||source.Type==nil||source.Type.Path()!=capsuleSelection.main{return nil,fmt.Errorf("different actual dependency capsule command owner")}
		p.dependencyCapsuleInput=capsuleInput
		if capsuleLocal!=nil{
			p.manualResourcePlan,err=prepareTypedIRManualResourcePlan(p,capsuleInput,capsuleLocal)
			if err!=nil{return nil,err}
		}
		if capsuleInput.plan.localV5(){
			if localResourceSource==nil{return nil,fmt.Errorf("missing actual checked local nominal resource plan source")}
			p.manualLocalResourcePlan,err=prepareTypedIRManualLocalResourcePlan(p,capsuleInput,capsuleLocal)
			if err!=nil{return nil,err}
			if p.manualLocalResourcePlan==nil{return nil,fmt.Errorf("missing actual explicit local nominal resource input plan")}
		}else if localResourceSource!=nil{return nil,fmt.Errorf("legacy capsule contains local nominal resource source")}
	}
	if externalPlan!=nil{
		if p.Entry==0||p.packageIDs[l.externalSource.Package.Type]!=0||p.StockPaths[externalPlan.spec.PackagePath]{return nil,fmt.Errorf("different explicit external source command ownership")}
		if (externalValuePlan!=nil)!=(externalValueStartup!=nil){return nil,fmt.Errorf("missing actual selected external value startup receipt")}
		p.externalPlan=externalPlan
		p.externalValueStartup=externalValueStartup
		if externalValueStartup!=nil{if err:=checkTypedIRExternalValueStartupSourceScope(p,externalValueStartup,localV3Pending);err!=nil{return nil,err}}
	}
	if exampleProof{
		p.exampleSourceProofMode=true
		p.exampleSourceRoot,err=typedIRFindExampleSourceRoot(p,selection);if err!=nil{return nil,err}
	}else if selection!=nil{
		p.TestingGoVersion,p.TestingGoRoot,p.TestingProfile=environment.GOVERSION,environment.GOROOT,testingReceipt
		testing,err:=l.external.Import("testing");if err!=nil{return nil,err}
		if _,err=prepareTypedIRTestRoots(p,selection,testing);err!=nil{return nil,err}
	}
	return p,nil
}

func(p *IRProgram) checkSourceSnapshot()error{
	if p==nil{return fmt.Errorf("missing source snapshot")}
	if p.pureSDKDiagnostic!=nil{if err:=p.pureSDKDiagnostic.checkProgram(p);err!=nil{return err}}
	if p.ownedV7!=nil{
		if p.ownedV7.program!=p||p.ownedV7.modules==nil{return fmt.Errorf("missing exact v7 source module snapshot")}
		if err:=typedIRRecheckMaintenanceModules(p.Compiler.root,p.ownedV7.modules);err!=nil{return err}
	}
	if p.archiveSource!=nil{if err:=p.archiveSource.verify(p);err!=nil{return err}}
	if p.selectedSourceDispositions!=nil{
		if !p.selectedSourceDispositions.matchesCompiler(p.Compiler){return fmt.Errorf("missing actual selected source disposition custody")}
		if p.localSourceDisposition==nil{
			if p.selectedSourceModules==nil{return fmt.Errorf("missing actual ordinary selected source module custody")}
			if err:=typedIRRecheckMaintenanceModules(p.Compiler.root,p.selectedSourceModules);err!=nil{return err}
		}else if !p.localSourceDisposition.subsetSchema||p.selectedSourceModules!=nil{
			return fmt.Errorf("different actual explicit generated subset source disposition")
		}
		if err:=p.selectedSourceDispositions.revalidate();err!=nil{return err}
	}
	if p.privateInitializerPartition!=nil{
		if err:=p.privateInitializerPartition.revalidate();err!=nil{return err}
	}
	if p.localSourceDisposition!=nil{
		if err:=p.localSourceDisposition.revalidate();err!=nil{return err}
		if p.manualResourcePlan==nil{return fmt.Errorf("missing actual explicit manual resource source")}
		if err:=p.manualResourcePlan.revalidateInputs();err!=nil{return err}
	}
	if p.manualLocalResourceSource!=nil||p.manualLocalResourcePlan!=nil{
		if p.manualOrdinaryResources!=nil||p.manualLocalResourceSource==nil||p.manualLocalResourcePlan==nil||
			p.dependencyCapsuleInput==nil||p.dependencyCapsuleInput.plan==nil||!p.dependencyCapsuleInput.plan.localV5(){
			return fmt.Errorf("different exact explicit local nominal resource source snapshot")
		}
		if err:=p.manualLocalResourcePlan.revalidateInputs();err!=nil{return err}
	}
	if r:=p.manualOrdinaryResources;r!=nil{
		if p.selectedSourceModules==nil{return fmt.Errorf("missing actual ordinary resource module custody")}
		if err:=typedIRRecheckMaintenanceModules(p.Compiler.root,p.selectedSourceModules);err!=nil{return err}
		for _,source:=range r.sources{if err:=r.revalidatePlan(r.plans[source]);err!=nil{return err}}
		if r.use==nil||r.host==nil{return fmt.Errorf("missing final actual ordinary local resource source/use proof")}
		if err:=r.use.revalidate();err!=nil{return err}
		if err:=r.host.revalidate();err!=nil{return err}
	}
	for _,f:=range p.Files[1:]{
		if f.Source==nil{return fmt.Errorf("missing physical parser bytes: %s",f.Path)}
		if p.archiveSource!=nil&&p.archiveSource.origins[f.AST].owner!=""{continue}
		if p.pureSDKDiagnostic!=nil{if _,ok:=p.pureSDKDiagnostic.sourceOrigin(f.AST);ok{continue}}
		actual,err:=filepath.EvalSymlinks(f.Physical)
		if err!=nil||actual!=f.Physical||!in(p.Compiler.root,actual){return fmt.Errorf("source path changed during translation: %s",f.Path)}
		info,err:=os.Stat(actual);if err!=nil||!info.Mode().IsRegular(){return fmt.Errorf("source file changed during translation: %s",f.Path)}
		live,err:=os.ReadFile(actual)
		if err!=nil{return err}
		if !bytes.Equal(live,f.Source){return fmt.Errorf("source changed during translation: %s",f.Path)}
	}
	return nil
}

func runTypedIR(src,selector,out,mode,appendProfile,tests string,manualOptions ...string)int{
	return runTypedIRWithExternal(src,selector,out,mode,appendProfile,tests,"",manualOptions...)
}

func runTypedIRWithExternal(src,selector,out,mode,appendProfile,tests,externalManifest string,manualOptions ...string)int{
	return runTypedIRWithDependencyCapsules(src,selector,out,mode,appendProfile,tests,externalManifest,"","",manualOptions...)
}

func runTypedIRWithDependencyCapsules(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest string,manualOptions ...string)int{
	return runTypedIRWithMaintenance(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest,typedIRMaintenanceOptions{},manualOptions...)
}

func runTypedIRWithMaintenance(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest string,maintenance typedIRMaintenanceOptions,manualOptions ...string)int{
	return runTypedIRWithMaintenanceAndDiagnostics(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest,maintenance,typedIRDiagnosticOptions{},manualOptions...)
}

func runTypedIRWithMaintenanceAndDiagnostics(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest string,maintenance typedIRMaintenanceOptions,diagnostics typedIRDiagnosticOptions,manualOptions ...string)int{
	return runTypedIRWithMaintenanceDiagnosticsAndRustSourceMap(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest,maintenance,diagnostics,false,manualOptions...)
}

func runTypedIRWithMaintenanceDiagnosticsAndRustSourceMap(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest string,maintenance typedIRMaintenanceOptions,diagnostics typedIRDiagnosticOptions,rustSourceMap bool,manualOptions ...string)int{
	return runTypedIRWithSourceDispositions(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest,maintenance,diagnostics,rustSourceMap,"",manualOptions...)
}

func runTypedIRWithSourceDispositions(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest string,maintenance typedIRMaintenanceOptions,diagnostics typedIRDiagnosticOptions,rustSourceMap bool,sourceManifest string,manualOptions ...string)int{
	return runTypedIRWithOrdinaryResources(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest,maintenance,diagnostics,rustSourceMap,sourceManifest,"",manualOptions...)
}
func runTypedIRWithOrdinaryResources(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest string,maintenance typedIRMaintenanceOptions,diagnostics typedIRDiagnosticOptions,rustSourceMap bool,sourceManifest,ordinaryManifest string,manualOptions ...string)int{
	return runTypedIRWithOrdinaryResourcesLayout(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest,maintenance,diagnostics,rustSourceMap,sourceManifest,ordinaryManifest,false,false,manualOptions...)
}

func runTypedIRWithOrdinaryResourcesLayout(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest string,maintenance typedIRMaintenanceOptions,diagnostics typedIRDiagnosticOptions,rustSourceMap bool,sourceManifest,ordinaryManifest string,readableLocals,readableModules bool,manualOptions ...string)int{
    return runTypedIRWithOrdinaryResourcesLayoutAndSDKSpec(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest,maintenance,diagnostics,rustSourceMap,sourceManifest,ordinaryManifest,readableLocals,readableModules,"","",manualOptions...)
}
func runTypedIRWithSDKSourceSpec(src,selector,out,selection string,readable bool)int{
    if typedIRSDKSourceSelectionKey(selection)==""{fail("typed-ir-sdk-source-spec","unknown exact versioned SDK source spec")}
    return runTypedIRWithOrdinaryResourcesLayoutAndSDKSpec(src,selector,out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable,selection,"")
}
func runTypedIRWithSDKSourcePackage(src,selector,out,selection string,readableModules bool)int{
    if !typedIRSDKInitSelectionPath(selection){fail("typed-ir-sdk-source-package","different selected SDK dependency path")}
    return runTypedIRWithOrdinaryResourcesLayoutAndSDKSpec(src,selector,out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",false,readableModules,"",selection)
}
func runTypedIRWithOrdinaryResourcesLayoutAndSDKSpec(src,selector,out,mode,appendProfile,tests,externalManifest,capsuleManifest,nativeManifest string,maintenance typedIRMaintenanceOptions,diagnostics typedIRDiagnosticOptions,rustSourceMap bool,sourceManifest,ordinaryManifest string,readableLocals,readableModules bool,sdkSelection,sdkRequested string,manualOptions ...string)int{
    sdkKey:=""
    if sdkRequested!=""{
        if sdkSelection!=""||!typedIRSDKInitSelectionPath(sdkRequested)||selector==""||mode!="none"||tests!="omit"||appendProfile!=""||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||maintenance!=(typedIRMaintenanceOptions{})||diagnostics!=(typedIRDiagnosticOptions{})||rustSourceMap||sourceManifest!=""||ordinaryManifest!=""||readableLocals||len(manualOptions)!=0{fail("typed-ir-sdk-source-package","SDK source package requires isolated ordinary command profile")}
    }
    if sdkSelection!=""{
        sdkKey=typedIRSDKSourceSelectionKey(sdkSelection)
        if sdkKey==""||selector==""||mode!="none"||tests!="omit"||appendProfile!=""||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||maintenance!=(typedIRMaintenanceOptions{})||diagnostics!=(typedIRDiagnosticOptions{})||rustSourceMap||sourceManifest!=""||ordinaryManifest!=""||readableLocals!=readableModules||len(manualOptions)!=0{fail("typed-ir-sdk-source-spec","SDK source spec requires isolated ordinary command profile")}
    }
    if _,err:=diagnostics.ArchiveModuleLimit.effective();err!=nil{fail("typed-ir-source",err.Error())}
    if diagnostics.ArchiveModuleLimit!=0&&(selector==""||mode!="none"||tests!="omit"||appendProfile!=""||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||sourceManifest!=""||ordinaryManifest!=""||maintenance.Enabled||maintenance.Previous!=""||maintenance.Candidate!=""||maintenance.PreviousLedgerSHA256!=""||maintenance.DependencyReview||diagnostics.Path==""||diagnostics.Scope!="selected"||readableLocals||readableModules||len(manualOptions)>1||len(manualOptions)==1&&manualOptions[0]!=""){
        fail("typed-ir-source","expanded archive source requires an ordinary selected diagnostic command without another source, manual, resource, append or layout profile")
    }
	readableLayout:="readable-locals"
	if readableLocals&&readableModules{readableLayout="readable"}else if readableModules{readableLayout="readable-modules"}
	if (readableLocals||readableModules) && (tests!="omit"||mode!="none"||appendProfile!=""||
		externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||sourceManifest!=""||ordinaryManifest!=""||
		maintenance.Enabled||maintenance.Previous!=""||maintenance.Candidate!=""||maintenance.PreviousLedgerSHA256!=""||
		diagnostics.Path!=""||rustSourceMap||len(manualOptions)>1||len(manualOptions)==1&&manualOptions[0]!=""){
		fail("typed-ir-"+readableLayout,readableLayout+" requires an ordinary command, tests omit, postprocess none, and no manual/append/diagnostic/source-map profile")
	}
 if len(manualOptions)==1&&manualOptions[0]!=""{
  runnable,err:=prepareTypedIROwnedArchiveRunnableInput(src,manualOptions[0]);if err!=nil{fail("typed-ir-owned-runnable",err.Error())}
  if runnable!=nil{
   if mode!="none"||tests!="omit"||appendProfile!=""||sourceManifest!=""||ordinaryManifest!=""||externalManifest!=""||
    capsuleManifest!=""||nativeManifest!=""||maintenance.Enabled||maintenance.Previous!=""||maintenance.Candidate!=""||
    diagnostics.Path!=""||rustSourceMap{fail("typed-ir-owned-runnable","explicit bounded original observer requires fresh ordinary route and exact source/startup ownership input")}
   return runTypedIROwnedArchiveRunnable(src,selector,out,runnable)
  }
 }
 if len(manualOptions)==1&&manualOptions[0]!=""{
  combined,err:=prepareTypedIROwnedArchiveCombinedInput(src,manualOptions[0]);if err!=nil{fail("typed-ir-owned-combined",err.Error())}
  if combined!=nil{
   if mode!="none"||tests!="omit"||appendProfile!=""||sourceManifest!=""||ordinaryManifest!=""||externalManifest!=""||
    capsuleManifest!=""||nativeManifest!=""||maintenance.Enabled||maintenance.Previous!=""||maintenance.Candidate!=""||
    diagnostics.Path!=""||rustSourceMap{fail("typed-ir-owned-combined","explicit combined source candidate requires fresh source-only ordinary route")}
   return runTypedIROwnedArchiveCombined(src,selector,out,combined)
  }
 }
 if len(manualOptions)==1&&manualOptions[0]!=""{
  library,err:=prepareTypedIROwnedArchiveLibraryInput(src,manualOptions[0]);if err!=nil{fail("typed-ir-owned-library",err.Error())}
  if library!=nil{
   if mode!="none"||tests!="omit"||appendProfile!=""||sourceManifest!=""||ordinaryManifest!=""||externalManifest!=""||
    capsuleManifest!=""||nativeManifest!=""||maintenance.Enabled||maintenance.Previous!=""||maintenance.Candidate!=""||
    diagnostics.Path!=""||rustSourceMap{
    fail("typed-ir-owned-library","private compile-only library requires fresh explicit ordinary source, no executable/maintenance/diagnostic/append profile")
   }
   return runTypedIROwnedArchiveLibrary(src,selector,out,library)
  }
 }
	var owned *typedIROwnedV7Input
	if len(manualOptions)==1&&manualOptions[0]!=""{
		var err error;owned,err=prepareTypedIROwnedV7Input(src,manualOptions[0]);if err!=nil{fail("typed-ir-manual",err.Error())}
	}
	if owned!=nil&&(mode!="none"||tests!="omit"||appendProfile!=""||sourceManifest!=""||ordinaryManifest!=""||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||maintenance.Candidate!=""||maintenance.Previous!=""&&!maintenance.Enabled||maintenance.Enabled&&!typedIROwnedMaintenanceSchemaSupported(owned.manifest.Schema)||diagnostics.Path!=""&&!(owned.archiveSourceIntent()&&diagnostics.Scope=="selected")||rustSourceMap){
		fail("typed-ir-manual","owned resources require fresh ordinary direct command or explicit v7/V10-derived maintenance, without other source, diagnostic or append profiles")
	}
	ordinaryProfile:=ordinaryManifest!=""
	resourceSchema,_,_:=typedIRManualOrdinaryArchiveSchemaIntent(src,ordinaryManifest) // only positively read v3 affects the old early profile guard
	startupResource:=resourceSchema==typedIRManualArchivedStartupResourceSchema
	if startupResource&&(len(manualOptions)!=1||manualOptions[0]==""){fail("typed-ir-manual-local-resources","explicit archived resource startup requires one bodyless adapter manifest")}
	if ordinaryProfile&&(mode!="none"||tests!="omit"||appendProfile!=""||sourceManifest!=""||externalManifest!=""||
		capsuleManifest!=""||nativeManifest!=""||maintenance.Enabled||maintenance.Previous!=""||maintenance.Candidate!=""||
		diagnostics.Path!=""||rustSourceMap||len(manualOptions)>1||(!startupResource&&len(manualOptions)==1&&manualOptions[0]!="")){
		fail("typed-ir-manual-local-resources","standalone local resources require fresh ordinary typed-ir without other source, manual, test, append, diagnostic or postprocess profiles")
	}
	privateAppend:=appendProfile==typedIRPrivateBoundedValueAppendProfile
	privateAppendPhases:=appendProfile==typedIRPrivateBoundedValueAppendPhasesProfile
	privateAppendProfile:=privateAppend||privateAppendPhases
	if privateAppendProfile&&(mode!="none"||tests!="omit"||sourceManifest!=""||externalManifest!=""||capsuleManifest!=""||
		nativeManifest!=""||maintenance.Enabled||maintenance.Previous!=""||maintenance.Candidate!=""||
		diagnostics.Path!=""||rustSourceMap||len(manualOptions)>1||(len(manualOptions)==1&&manualOptions[0]!="")){
		fail("typed-ir-append-profile","private bounded value append requires a fresh ordinary command with --tests omit --postprocess none and no other source/manual/diagnostic profile")
	}
	if sourceManifest!=""&&(mode!="none"||tests!="omit"||appendProfile!=""||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||maintenance.Enabled||rustSourceMap){fail("typed-ir-source-dispositions","selected source dispositions require an ordinary fresh typed-ir command, --tests omit --postprocess none, no maintenance/external/capsule/append/source-map profile")}
	if rustSourceMap&&(mode!="none"||tests!="omit"||appendProfile!=""||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""){fail("typed-ir-rust-source-map","unsupported source map command profile")}
	if diagnostics.Path!=""&&(mode!="none"||tests!="omit"||appendProfile!=""||externalManifest!=""||capsuleManifest!=""||nativeManifest!=""||maintenance.Candidate!=""){fail("typed-ir-diagnostics","unsupported diagnostic command profile")}
	diagnosticTxn,diagnosticErr:=prepareTypedIRDiagnostics(src,out,diagnostics)
	if diagnosticErr!=nil{fail("typed-ir-diagnostics",diagnosticErr.Error())}
	if diagnosticTxn!=nil{
		if err:=diagnosticTxn.prepareMaintenance(maintenance,out);err!=nil{fail("typed-ir-diagnostics",err.Error())}
		out=diagnosticTxn.out;defer diagnosticTxn.finishFailure()
	}
	switch mode{case "none","fmt","check","fix":default:fail("typed-ir","expected postprocess none, fmt, check, or fix")}
	if maintenance.Enabled&&(mode!="none"||tests!="omit"||appendProfile!=""||externalManifest!=""){
		fail("typed-ir-manual-maintenance","maintenance requires an ordinary typed-ir command, --tests omit, --postprocess none, no external manual or append profile")
	}
	if maintenance.Enabled&&maintenance.Candidate!=""&&(capsuleManifest!=""||nativeManifest!=""){
		fail("typed-ir-manual-maintenance","fixed dependency capsule maintenance supports report/regeneration only, not candidate selection")
	}
	localV3Pending:=externalManifest!=""&&len(manualOptions)==1&&manualOptions[0]!=""
	if externalManifest!=""{
		if mode!="none"||tests!="omit"||appendProfile!=""||len(manualOptions)>1{
			fail("typed-ir-external-manual","first explicit external manual route requires ordinary command, --tests omit, --postprocess none and no append profile")
		}
	}
	if capsuleManifest!=""||nativeManifest!=""{
		if capsuleManifest==""||nativeManifest==""||externalManifest!=""||mode!="none"||tests!="omit"||appendProfile!=""||
			len(manualOptions)!=1||manualOptions[0]==""{
			fail("typed-ir-dependency-capsule","first fixed dependency capsule requires explicit local v3 and native artifact manifests, ordinary command, --tests omit, --postprocess none and no append profile")
		}
	}
	progress:=newTypedIRCapsulePhaseProgress(capsuleManifest,nativeManifest)
	progress.phase("source.load")
	var maintenanceModules *typedIRMaintenanceModuleSnapshot
	if maintenance.Enabled{maintenanceModules=&typedIRMaintenanceModuleSnapshot{}}
	resourceArchive,_,resourceErr:=typedIRManualOrdinaryArchiveIntent(src,ordinaryManifest)
    if resourceErr!=nil{fail("typed-ir-source",resourceErr.Error())}
	allowArchives:=!readableLocals&&!readableModules&&(owned==nil||owned.archiveSourceIntent())&&mode=="none"&&tests=="omit"&&appendProfile==""&&sourceManifest==""&&(ordinaryManifest==""||resourceArchive)&&
		externalManifest==""&&capsuleManifest==""&&nativeManifest==""&&len(manualOptions)<=1
	var program *IRProgram
	var err error
	if sdkRequested!=""{
		if owned!=nil||diagnosticTxn!=nil||maintenanceModules!=nil||localV3Pending{fail("typed-ir-sdk-source-package","different actual isolated SDK loader input")}
		program,err=loadTypedIRWithSDKSourcePackage(src,selector,sdkRequested)
		if err!=nil{fail("typed-ir-sdk-source-package",err.Error())}
		if program==nil||program.Entry==0||program.IntBits!=64||len(program.TestRoots)!=0||program.archiveSource!=nil||program.pureSDKDiagnostic==nil||program.pureSDKDiagnostic.path!=sdkRequested||program.pureSDKDiagnostic.initializedIntent==nil{fail("typed-ir-sdk-source-package","missing actual selected SDK package owner")}
		out,err=program.pureSDKDiagnostic.publicOutput(program,out);if err!=nil{fail("typed-ir-sdk-source-package",err.Error())}
	}else if sdkKey!=""{
		if owned!=nil||diagnosticTxn!=nil||maintenanceModules!=nil||localV3Pending{fail("typed-ir-sdk-source-spec","different actual isolated SDK loader input")}
		program,err=loadTypedIRWithPrivateSDKSourceSpecDiagnostic(src,selector,tests,"","","",false,nil,"","",false,nil,false,nil,sdkKey)
		if err!=nil{fail("typed-ir-sdk-source-spec",err.Error())}
		if program==nil||program.Entry==0||program.IntBits!=64||len(program.TestRoots)!=0||program.archiveSource!=nil||program.pureSDKDiagnostic==nil||program.pureSDKDiagnostic.path!=sdkKey{fail("typed-ir-sdk-source-spec","missing actual adopted ordinary SDK source command")}
		out,err=program.pureSDKDiagnostic.publicOutput(program,out);if err!=nil{fail("typed-ir-sdk-source-spec",err.Error())}
	}else{
		program,err=loadTypedIRWithOwnedV7Intent(src,selector,tests,externalManifest,capsuleManifest,nativeManifest,localV3Pending,maintenanceModules,sourceManifest,ordinaryManifest,allowArchives,owned,diagnosticTxn)
		if err!=nil{fail("typed-ir-source",err.Error())}
	}
	if readableLocals||readableModules {
		if program.Entry==0||program.archiveSource!=nil {fail("typed-ir-"+readableLayout,readableLayout+" requires an actual ordinary command")}
		program.Compiler.typedIRReadableLocals=readableLocals
		program.Compiler.typedIRReadableModules=readableModules
	}
	if program.archiveSource!=nil{
		out,err=program.archiveSource.output(out);if err!=nil{fail("typed-ir-source",err.Error())}
	}
	if owned!=nil{
		if program.ownedV7!=owned||owned.program!=program||program.Entry==0||program.IntBits!=64{fail("typed-ir-manual","missing exact checked v7 resource program")}
		out,err=typedIRSelectedSourceOutput(program.Compiler.root,out);if err!=nil{fail("typed-ir-manual",err.Error())}
	}
	program.capsuleProgress=progress
	progress.phase("manual.input")
	if diagnosticTxn!=nil{diagnosticTxn.program=program;diagnosticTxn.stage="manual"}
	if sourceManifest!=""{
		out,err=typedIRSelectedSourceOutput(program.Compiler.root,out);if err!=nil{fail("typed-ir-source-dispositions",err.Error())}
	}
	if ordinaryProfile{
		if program.Entry==0||program.IntBits!=64||len(program.TestRoots)!=0||program.manualOrdinaryResources==nil||program.manualOrdinaryResources.program!=program{
			fail("typed-ir-manual-local-resources","missing actual checked ordinary 64-bit resource command")
		}
		out,err=typedIRSelectedSourceOutput(program.Compiler.root,out);if err!=nil{fail("typed-ir-manual-local-resources",err.Error())}
	}
	if privateAppendProfile{
		if program.Entry==0||program.IntBits!=64||len(program.TestRoots)!=0||program.StockProfile==nil||
			program.StockProfile.GoVersion!="go1.26.3"||program.StockProfile.GoOS!="linux"||program.StockProfile.GoArch!="amd64"{
			fail("typed-ir-append-profile","private bounded value append requires an ordinary 64-bit checked Go command")
		}
		out,err=typedIRSelectedSourceOutput(program.Compiler.root,out);if err!=nil{fail("typed-ir-append-profile",err.Error())}
	}
	if program.localSourceDisposition!=nil&&program.localSourceDisposition.subsetSchema&&maintenance.Enabled{
		fail("typed-ir-dependency-capsule","first generated local subset requires a fresh nonmaintenance output")
	}
	maintenanceTxn,err:=prepareTypedIRManualMaintenance(program,maintenance,out,maintenanceModules)
	if err!=nil{fail("typed-ir-manual-maintenance",err.Error())}
	if len(manualOptions)>1{fail("typed-ir-manual","expected one explicit manual adapter manifest")}
	if len(manualOptions)==1&&manualOptions[0]!=""{
		if mode!="none"||tests!="omit"||program.Entry==0||appendProfile!=""{fail("typed-ir-manual","first explicit manual adapter route requires an ordinary command, --tests omit, --postprocess none and no append profile")}
		if err=prepareTypedIRManualInput(program,manualOptions[0]);err!=nil{fail("typed-ir-manual",err.Error())}
	}
	if startupResource&&!typedIRManualArchivedResourcePlanAllowed(program){fail("typed-ir-manual-local-resources","different explicit archived resource startup/bodyless adapter manifests")}
	if sourceManifest!=""&&program.manualPlan!=nil{
		plan:=program.manualPlan
		m,err:=typedIRManualDecode(plan.manifest)
		ordinary:=m.Schema=="go2rust-manual-adapters/v1"&&!plan.bodylessOnly
		bodyless:=m.Schema==typedIRManualBodylessSchema&&plan.bodylessOnly&&typedIRManualBodylessProfile(program)&&len(plan.decls)!=0
		if bodyless{
			for _,d:=range plan.decls{if !plan.validBodyless(d)||plan.declaration(d.origin)!=d{bodyless=false;break}}
		}
		if m.Schema==typedIRManualBodylessSchema&&!bodyless{fail("typed-ir-source-dispositions","unproved explicit selected-source bodyless adapter plan")}
		if err!=nil||(!ordinary&&!bodyless)||len(m.Initializers)!=0||len(m.Omissions)!=0{fail("typed-ir-source-dispositions","first selected source disposition profile coexists only with explicit ordinary v1 body adapters")}
	}
	if program.localSourceDisposition!=nil&&program.localSourceDisposition.subsetSchema{
		program.selectedSubsetEndian,err=prepareTypedIRSelectedSubsetEndian(program)
		if err!=nil{typedIRReport(program,err)}
		if program.selectedSubsetEndian==nil{fail("typed-ir-dependency-capsule","missing actual generated subset target-endian source proof")}
	}
	if err=maintenanceTxn.attach();err!=nil{fail("typed-ir-manual-maintenance",err.Error())}
	if diagnosticTxn!=nil{
		if program.manualPlan!=nil{
			m,err:=typedIRManualDecode(program.manualPlan.manifest)
			if err!=nil||m.Schema!="go2rust-manual-adapters/v1"||len(m.Initializers)!=0||len(m.Omissions)!=0{fail("typed-ir-diagnostics","diagnostic profile supports only explicit local v1 body adapters")}
		}
		if err=diagnosticTxn.bindMaintenance(maintenanceTxn);err!=nil{fail("typed-ir-diagnostics",err.Error())}
		diagnosticTxn.manualReady=true;diagnosticTxn.stage="graph"
	}
	// The source-only pending shape allowed no import/startup authority.
	// Before building the ordinary graph require the actual checked v3
	// manifest and the same sole-local initialized dependency scope.
	if localV3Pending{
		if program.manualPlan==nil||len(program.manualPlan.omissions)==0{fail("typed-ir-external-manual","combined manual source requires explicit local v3 source dispositions")}
		if err=checkTypedIRExternalValueStartupScope(program,program.externalValueStartup);err!=nil{fail("typed-ir-external-manual",err.Error())}
	}
	if program.dependencyCapsuleInput!=nil&&(program.manualPlan==nil||len(program.manualPlan.omissions)==0){
		fail("typed-ir-dependency-capsule","fixed dependency capsule requires the actual explicit local v3 source dispositions")
	}
	var heapReceipt []byte
	// Observable slice capacity needs the actual Go target's heap oracle,
	// exactly as on the legacy path, not a per-package growth guess.
	if appendProfile!=""&&!privateAppendProfile{
		if appendProfile!=heapMode{fail("typed-ir-append-profile","expected "+heapMode+", "+typedIRPrivateBoundedValueAppendProfile+" or "+typedIRPrivateBoundedValueAppendPhasesProfile)}
		program.Compiler.heapClasses,heapReceipt,_,program.Compiler.heapGoRoot=loadHeapProfile(program.Compiler.root,appendProfile)
		program.Compiler.heapProfileName=appendProfile
	}
	program.constantEarlyReturnExplicitAppend=appendProfile!=""
	roots:=[]typedIRRoot{}
	for _,test:=range program.TestRoots{roots=append(roots,typedIRRoot{Func:test.Object})}
	progress.phase("graph.reachability")
	bindings,err:=prepareTypedIRReachableFunctions(program,roots...)
	if err!=nil{typedIRReport(program,err)}
	if diagnosticTxn!=nil{diagnosticTxn.graphReady(bindings)}
	var interfaces *typedIRInterfacePlanner
	for{
		progress.phase("graph.lower")
		if diagnosticTxn!=nil{diagnosticTxn.stage="lower"}
		if err=lowerTypedIRInstances(program,bindings);err!=nil{typedIRReport(program,err)}
		if diagnosticTxn!=nil{diagnosticTxn.stage="interface"}
		// Discover actual local interface-call method bodies before
		// proving a value-family-dependent native sink. This provisional
		// inventory is not a prepared stock or emission transaction.
		progress.phase("graph.interface_inventory")
		inventory,err:=collectTypedIRInterfaceInventory(program,bindings)
		if err!=nil{typedIRReport(program,err)}
		localRoots,err:=inventory.localRoots()
		if err!=nil{typedIRReport(program,err)}
		beforeLocalInstances,beforeLocalClosures:=len(bindings.Graph.instances),len(bindings.Graph.closures)
		beforeLocalExpanded:=bindings.Graph.expanded
		if beforeLocalExpanded!=beforeLocalInstances{typedIRReport(program,fmt.Errorf("incomplete actual interface demand graph"))}
		if diagnosticTxn!=nil{diagnosticTxn.stage="graph";diagnosticTxn.graphPending()}
		if err=bindings.Graph.AddRoots(localRoots);err!=nil{typedIRReport(program,err)}
		localInstances,localClosures:=len(bindings.Graph.instances),len(bindings.Graph.closures)
		if localInstances<beforeLocalInstances||localClosures<beforeLocalClosures||
			bindings.Graph.expanded<beforeLocalExpanded||bindings.Graph.expanded!=localInstances{
			typedIRReport(program,fmt.Errorf("nonmonotone actual interface demand graph"))
		}
		if localInstances!=beforeLocalInstances||localClosures!=beforeLocalClosures{
			if err=bindings.AddConcreteBodies();err!=nil{typedIRReport(program,err)}
			if diagnosticTxn!=nil{diagnosticTxn.graphReady(bindings)}
			continue // never finish an inventory for a stale body set
		}
		if diagnosticTxn!=nil{diagnosticTxn.graphReady(bindings);diagnosticTxn.stage="interface"}
		progress.phase("graph.interface_finish")
		interfaces,err=inventory.finishWithDiagnostics(diagnosticTxn)
		if err!=nil{typedIRReport(program,err)}
		if diagnosticTxn!=nil{diagnosticTxn.stage="stock"}
		progress.phase("graph.stock_providers")
		// Reachability reconstructs the physical symbol table, including
		// ordinary non-generic Test roots. Stock source/effect discovery
		// must observe their actual current concrete bodies, not the
		// pre-reconstruction source-registry symbol ordinals. The final
		// rejoin after fixed-point convergence remains mandatory.
		if len(program.TestRoots)!=0{
			if err=bindTypedIRTestRoots(program,bindings);err!=nil{typedIRReport(program,err)}
		}
		if _,err=prepareTypedIRStockWithStringIndexDiscovery(interfaces,bindings,true);err!=nil{typedIRReport(program,err)}
		if len(program.TestRoots)!=0{
			// The actual opaque testing provider shares D's typed scalar
			// formatter proof and must contribute demanded methods before
			// the same fixed-point graph is frozen.
			for _,fn:=range program.Functions{for _,block:=range fn.Blocks[1:]{for _,instruction:=range block.Instrs{
				if _,err=testingNativeFormatPlan(interfaces,fn,instruction);err!=nil{typedIRReport(program,err)}
			}}}
		}
		progress.phase("graph.dynamic_method_roots")
		roots,err:=interfaces.dynamicMethodRoots()
		if err!=nil{typedIRReport(program,err)}
		beforeInstances,beforeClosures:=len(bindings.Graph.Instances()),len(bindings.Graph.Closures())
		if diagnosticTxn!=nil{diagnosticTxn.stage="graph";diagnosticTxn.graphPending()}
		if err=bindings.Graph.AddRoots(roots);err!=nil{typedIRReport(program,err)}
		if err=bindings.AddConcreteBodies();err!=nil{typedIRReport(program,err)}
		if diagnosticTxn!=nil{diagnosticTxn.graphReady(bindings);diagnosticTxn.stage="interface"}
		if len(bindings.Graph.Instances())==beforeInstances&&len(bindings.Graph.Closures())==beforeClosures{
			if err=interfaces.bindDynamicMethods(bindings);err!=nil{typedIRReport(program,err)}
			break
		}
	}
	if len(program.TestRoots)!=0{
		if err=bindTypedIRTestRoots(program,bindings);err!=nil{typedIRReport(program,err)}
		// The generated ordinary unit harness is the default Go test
		// flags profile. The final bound graph proves post-init reach
		// for any actual canonical testing.Short use; general CLI flags
		// and command-mode testing are not part of this route.
		if err=prepareTypedIRTestingShort(interfaces,bindings,typedIRTestingDefaultFlags);err!=nil{typedIRReport(program,err)}
	}
	if program.ownedV7!=nil{if err=program.ownedV7.bindErrorRoots(program,bindings,interfaces);err!=nil{typedIRReport(program,err)}}
	progress.phase("capsule.prepare_operations")
	if diagnosticTxn!=nil{diagnosticTxn.stage="providers"}
	if err=program.prepareExternalManualProgram(bindings);err!=nil{typedIRReport(program,err)}
	if err=program.prepareDependencyCapsuleOperations(bindings,interfaces);err!=nil{typedIRReport(program,err)}
	if program.localSourceDisposition!=nil&&program.localSourceDisposition.subsetSchema{
		progress.phase("capsule.selected_subset_use")
		program.selectedSubsetUse,err=prepareTypedIRSelectedSubsetUse(program,bindings,interfaces)
		if err!=nil{typedIRReport(program,err)}
		if program.selectedSubsetUse==nil||program.selectedSubsetEndian==nil{fail("typed-ir-dependency-capsule","missing actual completed generated subset source/observer proof")}
		if err=program.selectedSubsetEndian.revalidate();err!=nil{typedIRReport(program,err)}
	}
	progress.phase("ir.verify")
	if diagnosticTxn!=nil{diagnosticTxn.stage="verify"}
	if err=verifyTypedIR(program);err!=nil{typedIRReport(program,err)}
	if privateAppend{
		program.privateBoundedValueAppend,err=prepareTypedIRPrivateBoundedValueAppend(program,bindings,interfaces)
		if err!=nil{typedIRReport(program,err)}
		if program.privateBoundedValueAppend==nil||len(program.privateBoundedValueAppend.sites)==0{
			fail("typed-ir-append-profile","missing actual checked private bounded value append site")
		}
	}else if privateAppendPhases{
		program.privateBoundedValueAppendPhases,err=prepareTypedIRPrivateBoundedValueAppendPhases(program,bindings,interfaces)
		if err!=nil{typedIRReport(program,err)}
		if program.privateBoundedValueAppendPhases==nil||len(program.privateBoundedValueAppendPhases.sites)==0{
			fail("typed-ir-append-profile","missing actual checked grouped private bounded value append site")
		}
	}
	// Only the completed actual graph may discharge explicit v3 source
	// dispositions. Never use this proof to omit a newly reached body.
	progress.phase("manual.source_regions")
	if program.manualPlan!=nil&&len(program.manualPlan.omissions)!=0{
		program.manualUnsafeRegions,err=prepareTypedIRManualUnsafeRegions(program,bindings,interfaces,program.manualPlan.omissions)
		if err!=nil{typedIRReport(program,err)}
	}
	progress.phase("capsule.finish")
	if err=program.finishDependencyCapsuleProgram(bindings,interfaces);err!=nil{typedIRReport(program,err)}
	if sourceManifest!=""{
		program.selectedSourceUse,err=prepareTypedIRSelectedSourceUse(program,bindings,interfaces)
		if err!=nil{typedIRReport(program,err)}
		if program.selectedSourceUse==nil{fail("typed-ir-source-dispositions","missing actual completed selected source use proof")}
	}
	if ordinaryProfile{
		r:=program.manualOrdinaryResources
		for _,source:=range r.sources{
			private:=r.ownedTypes[source]
			if private==nil{fail("typed-ir-manual-local-resources","missing selected private type metadata")}
			if err=private.verifyProgram(program,bindings,interfaces);err!=nil{typedIRReport(program,err)}
		}
		r.use,err=prepareTypedIRManualOrdinaryResourceUseProof(program,bindings,interfaces,r)
		if err!=nil{typedIRReport(program,err)}
		if r.use==nil{fail("typed-ir-manual-local-resources","missing actual checked ordinary resource lifetime/use proof")}
		for _,source:=range r.sources{
			part:=r.use.resources[source]
			if part==nil||part.base==nil||r.plans[source]==nil{fail("typed-ir-manual-local-resources","missing actual per-source resource lifetime proof")}
			r.plans[source].use=part.base
		}
		r.host,err=prepareTypedIRManualOrdinaryHostProof(program,bindings,interfaces,r)
		if err!=nil{typedIRReport(program,err)}
        if typedIRManualArchiveResourceSchema(r.manifest.Schema){
            if program.archiveSource==nil{fail("typed-ir-manual-local-resources","missing actual archived resource source")}
            if err=program.archiveSource.prepareResourceForeignUse(program,bindings,interfaces);err!=nil{typedIRReport(program,err)}
        }
	}
	if sdkRequested!=""{
		sdk:=program.pureSDKDiagnostic
		if sdk==nil||sdk.path!=sdkRequested||sdk.initializedIntent==nil{fail("typed-ir-sdk-source-package","different selected SDK ordinary prepared owner")}
		if err=sdk.commitInitializedOrdinary(program,interfaces);err!=nil{typedIRReport(program,err)}
	}
	progress.phase("rust.emit")
	var deferredSourceMap, deferredArchiveMap *typedIRRustSourceMapCapture
	if diagnosticTxn!=nil{diagnosticTxn.stage="emit"}
	if rustSourceMap{
		capture,mapErr:=newTypedIRRustSourceMapCapture(program,bindings)
		if mapErr!=nil{fail("typed-ir-rust-source-map",mapErr.Error())}
		if maintenanceTxn!=nil{
			if mapErr=maintenanceTxn.attachRustSourceMap(capture);mapErr!=nil{fail("typed-ir-rust-source-map",mapErr.Error())}
			deferredSourceMap=capture
		}else if program.archiveSource!=nil{
			deferredArchiveMap=capture
		}
		if err=emitTypedIRWithDiagnostics(program,interfaces,diagnosticTxn,capture);err!=nil{typedIRReport(program,err)}
	}else if err=emitTypedIRWithDiagnostics(program,interfaces,diagnosticTxn);err!=nil{typedIRReport(program,err)}
	if sdkRequested!=""{
		if err=program.pureSDKDiagnostic.commitInitializedPublicOutput(program,sdkRequested);err!=nil{fail("typed-ir-sdk-source-package",err.Error())}
	}
	progress.phase("output.source_custody")
	if diagnosticTxn!=nil{diagnosticTxn.stage="custody"}
	if heapReceipt!=nil{program.Compiler.files["go2rust-append-profile.json"]=heapReceipt}
	if len(program.TestRoots)!=0{
		actual,err:=typedIRTestingProfile(program.TestingGoVersion,program.TestingGoRoot);if err!=nil{fail("typed-ir-testing-profile",err.Error())}
		if !bytes.Equal(actual,program.TestingProfile){fail("typed-ir-testing-profile","actual stock testing profile changed during translation")}
		program.Compiler.files["go2rust-testing-profile.json"]=actual
	}
	if err=program.checkSourceSnapshot();err!=nil{fail("typed-ir-source",err.Error())}
	if program.manualPlan!=nil{if err=program.recheckManualInput();err!=nil{fail("typed-ir-manual",err.Error())}}
	if program.manualUnsafeRegions!=nil{if err=program.manualUnsafeRegions.revalidate();err!=nil{fail("typed-ir-manual-unsafe-regions",err.Error())}}
	if err=program.verifyExternalManualProgram();err!=nil{fail("typed-ir-external-manual",err.Error())}
	progress.phase("capsule.verify_output")
	if err=program.verifyDependencyCapsuleProgram();err!=nil{fail("typed-ir-dependency-capsule",err.Error())}
	if program.localSourceDisposition!=nil&&program.localSourceDisposition.subsetSchema{
		if program.selectedSubsetUse==nil||program.selectedSubsetEndian==nil{fail("typed-ir-dependency-capsule","missing final selected subset source proof")}
		if err=program.selectedSubsetUse.revalidate();err!=nil{fail("typed-ir-dependency-capsule",err.Error())}
		if err=program.selectedSubsetEndian.revalidate();err!=nil{fail("typed-ir-dependency-capsule",err.Error())}
	}
	if sourceManifest!=""{
		if err=program.appendSelectedSourceDispositionsReceipt();err!=nil{fail("typed-ir-source-dispositions",err.Error())}
		checkedOut,err:=typedIRSelectedSourceOutput(program.Compiler.root,out)
		if err!=nil||checkedOut!=out{fail("typed-ir-source-dispositions","selected source output changed before publication")}
	}
	if privateAppend{
		if program.privateBoundedValueAppend==nil{fail("typed-ir-append-profile","missing final checked private bounded append proof")}
		if err=program.privateBoundedValueAppend.revalidate();err!=nil{typedIRReport(program,err)}
		checkedOut,err:=typedIRSelectedSourceOutput(program.Compiler.root,out)
		if err!=nil||checkedOut!=out{fail("typed-ir-append-profile","private bounded value append output changed before publication")}
	}else if privateAppendPhases{
		if program.privateBoundedValueAppendPhases==nil{fail("typed-ir-append-profile","missing final checked grouped private bounded append proof")}
		if err=program.privateBoundedValueAppendPhases.revalidate();err!=nil{typedIRReport(program,err)}
		checkedOut,err:=typedIRSelectedSourceOutput(program.Compiler.root,out)
		if err!=nil||checkedOut!=out{fail("typed-ir-append-profile","grouped private bounded value append output changed before publication")}
	}
	if ordinaryProfile{
		if err=program.verifyManualOrdinaryResourceOutput();err!=nil{typedIRReport(program,err)}
		checkedOut,err:=typedIRSelectedSourceOutput(program.Compiler.root,out)
		if err!=nil||checkedOut!=out{fail("typed-ir-manual-local-resources","ordinary resource output changed before publication")}
	}
	// A maintained archive generation owns its actual archive receipt
	// along with every emitted/copied file. Append it before the
	// independent maintenance ledger seals the physical inventory.
	if archive:=program.archiveSource;archive!=nil&&maintenanceTxn!=nil{
		if deferredArchiveMap!=nil||deferredSourceMap!=nil&&deferredSourceMap.maintenance!=maintenanceTxn{fail("typed-ir-rust-source-map","different archived maintenance map ownership")}
		checkedOut,err:=archive.output(out)
		if err!=nil||checkedOut!=out{fail("typed-ir-source","archived maintenance output changed before publication")}
		if err=archive.appendReceipt(program);err!=nil{fail("typed-ir-source",err.Error())}
	}
	progress.phase("output.maintenance")
	maintenanceReport,changes,err:=maintenanceTxn.finish(bindings,deferredSourceMap)
	if err!=nil{fail("typed-ir-manual-maintenance",err.Error())}
	if diagnosticTxn!=nil{
		diagnosticTxn.stage="publication"
		if err=diagnosticTxn.ensureOutput();err!=nil{fail("typed-ir-publication",err.Error())}
	}
	if archive:=program.archiveSource;archive!=nil&&maintenanceTxn==nil{
		checkedOut,err:=archive.output(out)
		if err!=nil||checkedOut!=out{fail("typed-ir-source","archived ordinary output changed before publication")}
		if err=archive.appendReceipt(program);err!=nil{fail("typed-ir-source",err.Error())}
		if deferredArchiveMap!=nil{
			if deferredArchiveMap.p!=program||deferredArchiveMap.b!=bindings||deferredArchiveMap.maintenance!=nil||deferredArchiveMap.finished{
				fail("typed-ir-rust-source-map","different deferred archived source-map owner")
			}
			if err=deferredArchiveMap.finish(program.Compiler.files,program.Compiler.manifest);err!=nil{
				fail("typed-ir-rust-source-map",err.Error())
			}
		}
	}else if deferredArchiveMap!=nil{fail("typed-ir-rust-source-map","missing actual deferred archive source-map custody")}
	progress.phase("output.publish")
	if sdkRequested!=""{
		sdk:=program.pureSDKDiagnostic
		if err=sdk.addInitializedPublicReceipt(program,sdkRequested);err!=nil{fail("typed-ir-sdk-source-package",err.Error())}
		if err=program.Compiler.publishFilesCheckedStage(out,mode,func(stage string)error{
			return sdk.validateInitializedStagedPublication(program,sdkRequested,out,stage)
		});err!=nil{fail("typed-ir-publication",err.Error())}
	}else if sdkKey!=""{
		sdk:=program.pureSDKDiagnostic
		if err=sdk.addPublicReceipt(program,sdkSelection);err!=nil{fail("typed-ir-sdk-source-spec",err.Error())}
		if err=program.Compiler.publishFilesChecked(out,mode,func()error{
			return sdk.validatePublicPublication(program,sdkSelection,out)
		});err!=nil{fail("typed-ir-publication",err.Error())}
	}else if err=program.Compiler.publishFiles(out,mode);err!=nil{fail("typed-ir-publication",err.Error())}
	progress.finish()
	fmt.Printf("typed-ir: generated %d Go source counterparts\n",len(program.Files)-1)
	typedIRPrintManualMaintenance(maintenanceReport,changes)
	return 0
}

func typedIRReport(p *IRProgram,err error){
	if x,ok:=err.(irLowerFailure);ok{
		pos:=x.source
		path:=pos.Filename
		if rel,e:=filepath.Rel(p.Compiler.root,path);e==nil&&in(p.Compiler.root,path){path=filepath.ToSlash(rel)}
		panic(Reject{"typed-ir-unsupported",path,pos.Line,pos.Column,x.reason})
	}
	if x,ok:=err.(*irRustError);ok&&x.span.File!=0&&int(x.span.File)<len(p.Files){
		file:=p.Files[x.span.File]
		f:=p.Compiler.fs.File(file.AST.Pos())
		if f!=nil&&x.span.Start>=0&&x.span.Start<=f.Size(){
			pos:=f.PositionFor(f.Pos(x.span.Start),false)
			panic(Reject{"typed-ir-unsupported",file.Path,pos.Line,pos.Column,x.message})
		}
	}
	fail("typed-ir-unsupported",err.Error())
}
