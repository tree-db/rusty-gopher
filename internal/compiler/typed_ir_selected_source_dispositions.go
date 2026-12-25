package compiler

// Explicit ordinary selected source dispositions. The selected Go checker
// still owns every original local file, declaration and InitOrder row.
// This receipt authorizes only source custody of declared unentered
// assembly, never an assembly call, startup omission or Rust body.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const typedIRSelectedSourceDispositionsSchema = "go2rust-selected-source-dispositions/v1"
const typedIRSelectedSourceDispositionsReceiptSchema = "go2rust-selected-source-dispositions/receipt-v1"
const typedIRSelectedUnenteredAssembly = "generated_unentered_assembly"

type typedIRSelectedAssemblyFile struct {
	File string `json:"file"`
	Bytes int `json:"bytes"`
	SHA256 string `json:"sha256"`
}
type typedIRSelectedBodylessSpec struct {
	ID string `json:"id"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	DeclarationStart int `json:"declaration_start"`
	DeclarationEnd int `json:"declaration_end"`
	DeclarationSHA256 string `json:"declaration_sha256"`
	AsmSymbol string `json:"asm_symbol"`
	DirectiveStart int `json:"directive_start"`
	DirectiveEnd int `json:"directive_end"`
	DirectiveSHA256 string `json:"directive_sha256"`
}
type typedIRSelectedSourceDispositionPackageSpec struct {
	GoPackage string `json:"go_package"`
	Disposition string `json:"disposition"`
	AssemblyFiles []typedIRSelectedAssemblyFile `json:"assembly_files"`
	BodylessFunctions []typedIRSelectedBodylessSpec `json:"bodyless_functions"`
}
type typedIRSelectedSourceDispositionsSpec struct {
	Schema string `json:"schema"`
	Packages []typedIRSelectedSourceDispositionPackageSpec `json:"packages"`
}
type typedIRSelectedGoSourceReceipt struct {
	GoPackage string `json:"go_package"`
	File string `json:"file"`
	Bytes int `json:"bytes"`
	SHA256 string `json:"sha256"`
}
type typedIRSelectedSourceDispositionReceipt struct {
	Schema string `json:"schema"`
	ManifestPath string `json:"manifest_path"`
	ManifestSHA256 string `json:"manifest_sha256"`
	GoVersion string `json:"go_version"`
	GoOS string `json:"go_os"`
	GoArch string `json:"go_arch"`
	GoAMD64 string `json:"go_amd64"`
	SelectedGoFiles []typedIRSelectedGoSourceReceipt `json:"selected_go_files"`
	Packages []typedIRSelectedSourceDispositionPackageSpec `json:"packages"`
	TextflagHeader *typedIRSelectedAssemblyFile `json:"textflag_header,omitempty"`
	CapsuleTexts []typedIRSelectedCapsuleAssemblyText `json:"capsule_texts,omitempty"`
}

// The actual canonical checked declaration and source pointers are not
// serialized. The final graph observer consumes these same original
// objects, not fresh parser/checker objects or a package-name allowlist.
type typedIRSelectedBodylessReceipt struct {
	pkg *Package
	decl *ast.FuncDecl
	origin *types.Func
	file *ast.File
	id,goFile,goSHA256,declarationSHA256,asmSymbol,directiveSHA256 string
	declarationStart,declarationEnd,directiveStart,directiveEnd int
}
type typedIRSelectedSourcePhysical struct {
	goBytes map[string][]byte
	assemblyBytes map[string][]byte
	headerBytes []byte
	capsuleTexts map[string]typedIRSelectedCapsuleAssemblyText
	receipt typedIRSelectedSourceDispositionReceipt
}
type typedIRSelectedSourceChecked struct {
	packages map[string]*Package
	infos map[string]*types.Info
	types map[string]*types.Package
	files map[string]*ast.File
	bodyless map[*types.Func]*typedIRSelectedBodylessReceipt
}
type typedIRSelectedSourceDispositions struct {
	selection *typedIRDependencyCapsuleSelection // exact selected driver metadata only
	capsule *typedIRDependencyCapsulePlan // explicit v4 nested policy only, nil in ordinary mode
	localDisposition *typedIRDependencyCapsuleLocalDisposition // same canonical bound v4 local owner
	root,selector,manifestPath,manifestRel,manifestSHA,sourceSHA string
	manifestRaw []byte
	spec typedIRSelectedSourceDispositionsSpec
	physical *typedIRSelectedSourcePhysical
	compiler *Compiler
	loader *typedIRLoader
	fset *token.FileSet
	checked *typedIRSelectedSourceChecked
	bodylessOrigins map[*types.Func]*typedIRSelectedBodylessReceipt
}

func typedIRSelectedSourceRelative(name string) bool {
	if name==""||name=="."||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||
		strings.ContainsAny(name,"\\\x00\r\n\t")||!utf8.ValidString(name) {return false}
	for _,part:=range strings.Split(name,"/"){
		if part==""||part=="."||part==".."{return false}
	}
	return true
}

func typedIRSelectedSourcePath(root,name string)(string,error){
	if !typedIRSelectedSourceRelative(name)||!filepath.IsAbs(root)||filepath.Clean(root)!=root{
		return "",fmt.Errorf("invalid selected source disposition path: %s",name)
	}
	path:=filepath.Join(root,filepath.FromSlash(name))
	rel,err:=filepath.Rel(root,path)
	if err!=nil||filepath.ToSlash(rel)!=name||!in(root,path){return "",fmt.Errorf("different selected source disposition path: %s",name)}
	return path,nil
}

func typedIRSelectedSourceRead(path string,max int64)([]byte,error){
	if !filepath.IsAbs(path)||filepath.Clean(path)!=path||max<=0{return nil,fmt.Errorf("invalid selected source physical path")}
	resolved,err:=filepath.EvalSymlinks(path)
	if err!=nil||resolved!=path{return nil,fmt.Errorf("selected source is not a canonical physical file: %s",path)}
	before,err:=os.Lstat(path)
	if err!=nil||!before.Mode().IsRegular()||before.Size()<=0||before.Size()>max{return nil,fmt.Errorf("selected source is not a bounded regular file: %s",path)}
	f,err:=os.Open(path);if err!=nil{return nil,err}
	opened,err:=f.Stat()
	if err!=nil||!opened.Mode().IsRegular()||!os.SameFile(before,opened)||before.Size()!=opened.Size()||!before.ModTime().Equal(opened.ModTime()){
		_ = f.Close();return nil,fmt.Errorf("selected source file changed while opening: %s",path)
	}
	raw,readErr:=io.ReadAll(io.LimitReader(f,max+1))
	after,statErr:=f.Stat()
	closeErr:=f.Close()
	live,pathErr:=os.Lstat(path)
	resolved,resolveErr:=filepath.EvalSymlinks(path)
	if readErr!=nil||statErr!=nil||closeErr!=nil||pathErr!=nil||resolveErr!=nil||resolved!=path||
		!after.Mode().IsRegular()||!live.Mode().IsRegular()||!os.SameFile(before,after)||!os.SameFile(before,live)||
		before.Size()!=after.Size()||before.Size()!=live.Size()||int64(len(raw))!=before.Size()||
		!before.ModTime().Equal(after.ModTime())||!before.ModTime().Equal(live.ModTime()){
		return nil,fmt.Errorf("selected source file changed while reading: %s",path)
	}
	return raw,nil
}

// Reuse the common strict manual JSON token parser for duplicate keys.
// Verify exact required field sets separately, including non-null raw
// values where zero is a legitimate original source byte offset.
func typedIRSelectedSourceFields(raw []byte,keys ...string)(map[string]json.RawMessage,error){
	var m map[string]json.RawMessage
	if err:=json.Unmarshal(raw,&m);err!=nil{return nil,err}
	if m==nil||len(m)!=len(keys){return nil,fmt.Errorf("different selected source disposition object fields")}
	for _,key:=range keys{
		v,ok:=m[key]
		if !ok||bytes.Equal(bytes.TrimSpace(v),[]byte("null")){return nil,fmt.Errorf("missing selected source disposition field: %s",key)}
	}
	return m,nil
}
func typedIRSelectedSourceArray(raw []byte)([]json.RawMessage,error){
	var rows []json.RawMessage
	if err:=json.Unmarshal(raw,&rows);err!=nil{return nil,err}
	if len(rows)==0{return nil,fmt.Errorf("empty selected source disposition roster")}
	return rows,nil
}
func typedIRReadSelectedSourceDispositions(raw []byte)(typedIRSelectedSourceDispositionsSpec,error){
	var spec typedIRSelectedSourceDispositionsSpec
	if !utf8.Valid(raw){return spec,fmt.Errorf("invalid selected source disposition UTF-8")}
	check:=json.NewDecoder(bytes.NewReader(raw))
	if err:=typedIRManualJSONValue(check);err!=nil{return spec,err}
	if _,err:=check.Token();err!=io.EOF{return spec,fmt.Errorf("trailing selected source disposition data")}
	top,err:=typedIRSelectedSourceFields(raw,"schema","packages");if err!=nil{return spec,err}
	pkgs,err:=typedIRSelectedSourceArray(top["packages"]);if err!=nil{return spec,err}
	for _,pkg:=range pkgs{
		fields,err:=typedIRSelectedSourceFields(pkg,"go_package","disposition","assembly_files","bodyless_functions");if err!=nil{return spec,err}
		files,err:=typedIRSelectedSourceArray(fields["assembly_files"]);if err!=nil{return spec,err}
		for _,file:=range files{if _,err:=typedIRSelectedSourceFields(file,"file","bytes","sha256");err!=nil{return spec,err}}
		funcs,err:=typedIRSelectedSourceArray(fields["bodyless_functions"]);if err!=nil{return spec,err}
		for _,fn:=range funcs{if _,err:=typedIRSelectedSourceFields(fn,"id","go_file","go_sha256","declaration_start",
			"declaration_end","declaration_sha256","asm_symbol","directive_start","directive_end","directive_sha256");err!=nil{return spec,err}}
	}
	if err=json.Unmarshal(raw,&spec);err!=nil{return spec,err}
	if spec.Schema!=typedIRSelectedSourceDispositionsSchema{return spec,fmt.Errorf("different selected source disposition schema")}
	paths,files,ids,symbols:=map[string]bool{},map[string]bool{},map[string]bool{},map[string]bool{}
	for i:=range spec.Packages{
		pkg:=&spec.Packages[i]
		if pkg.GoPackage==""||paths[pkg.GoPackage]||pkg.Disposition!=typedIRSelectedUnenteredAssembly{
			return spec,fmt.Errorf("different explicit selected assembly-bearing package disposition")
		}
		paths[pkg.GoPackage]=true
		for _,a:=range pkg.AssemblyFiles{
			if !typedIRSelectedSourceRelative(a.File)||filepath.Ext(a.File)!=".s"||a.Bytes<=0||
				files[a.File]||!typedIRManualCanonicalDigest(a.SHA256){
				return spec,fmt.Errorf("invalid or duplicate selected assembly file")
			}
			files[a.File]=true
		}
		for _,fn:=range pkg.BodylessFunctions{
			name,ok:=typedIRSelectedSourceAsmName(fn.AsmSymbol)
			if !ok||fn.ID!="go.func/v1:"+pkg.GoPackage+"#"+name||name=="_"||name=="init"||name=="main"||
				ids[fn.ID]||symbols[pkg.GoPackage+"\x00"+fn.AsmSymbol]||
				!typedIRSelectedSourceRelative(fn.GoFile)||filepath.Ext(fn.GoFile)!=".go"||
				!typedIRManualCanonicalDigest(fn.GoSHA256)||!typedIRManualCanonicalDigest(fn.DeclarationSHA256)||
				!typedIRManualCanonicalDigest(fn.DirectiveSHA256)||fn.DeclarationStart<0||
				fn.DeclarationEnd<=fn.DeclarationStart||fn.DirectiveStart<0||
				fn.DirectiveEnd<=fn.DirectiveStart||fn.DirectiveEnd>fn.DeclarationStart{
				return spec,fmt.Errorf("invalid or duplicate selected bodyless declaration")
			}
			ids[fn.ID]=true
			symbols[pkg.GoPackage+"\x00"+fn.AsmSymbol]=true
		}
		sort.Slice(pkg.AssemblyFiles,func(i,j int)bool{return pkg.AssemblyFiles[i].File<pkg.AssemblyFiles[j].File})
		sort.Slice(pkg.BodylessFunctions,func(i,j int)bool{return pkg.BodylessFunctions[i].ID<pkg.BodylessFunctions[j].ID})
	}
	sort.Slice(spec.Packages,func(i,j int)bool{return spec.Packages[i].GoPackage<spec.Packages[j].GoPackage})
	return spec,nil
}

var typedIRSelectedSourceAsmSymbolRE=regexp.MustCompile("^·([A-Za-z_][A-Za-z0-9_]*)\\(SB\\)$")
var typedIRSelectedSourceAsmTextRE=regexp.MustCompile("^TEXT[ \\t]+(·[A-Za-z_][A-Za-z0-9_]*\\(SB\\)),[ \\t]*(NOSPLIT|4),[ \\t]*\\$[0-9]+-[0-9]+$")
var typedIRSelectedSourceInstructionRE=regexp.MustCompile("^[A-Z][A-Z0-9]*([ \\t]+[A-Za-z0-9_ $+(),\\-*/.\\t]+)?$")
var typedIRSelectedSourceStaticBaseRE=regexp.MustCompile("(^|[^A-Za-z0-9_])SB([^A-Za-z0-9_]|$)")
var typedIRSelectedSourceNumericDefineRE=regexp.MustCompile("^#define[ \\t]+([A-Z][A-Z0-9_]*)[ \\t]+([0-9]+)$")

func typedIRSelectedSourceAsmName(symbol string)(string,bool){
	m:=typedIRSelectedSourceAsmSymbolRE.FindStringSubmatch(symbol)
	if len(m)!=2{return "",false};return m[1],true
}
func typedIRSelectedSourceLine(raw string)string{
	if i:=strings.Index(raw,"//");i>=0{raw=raw[:i]}
	return strings.TrimSpace(raw)
}

// First unentered subset is deliberately a text-only source fence,
// not an assembler or native ABI implementation. One optional standard
// header may supply numeric flags. There are no global data declarations,
// extra symbols, macro programs or external symbol references. The real
// Go driver has selected and compiled these source files independently.
func typedIRSelectedSourceAssembly(raw []byte)([]string,bool,error){
	if !utf8.Valid(raw)||bytes.ContainsAny(raw,"\x00\r\\"){return nil,false,fmt.Errorf("different selected assembly text encoding")}
	var symbols []string
	seen:=map[string]bool{}
	header,seenText,body:=false,false,false
	for _,source:=range strings.Split(string(raw),"\n"){
		line:=typedIRSelectedSourceLine(source)
		if line==""{continue}
		if line=="#include \"textflag.h\""{
			if header||seenText{return nil,false,fmt.Errorf("different selected assembly header position")}
			header=true;continue
		}
		if strings.HasPrefix(line,"TEXT"){
			m:=typedIRSelectedSourceAsmTextRE.FindStringSubmatch(line)
			if len(m)!=3||seen[m[1]]||seenText&&!body||m[2]=="NOSPLIT"&&!header{
				return nil,false,fmt.Errorf("unclassified or duplicate selected assembly TEXT symbol")
			}
			seen[m[1]]=true
			symbols=append(symbols,m[1]);seenText=true;body=false
			continue
		}
		// Assembly text bodies can contain ordinary local-register/stack
		// instruction operands only in this first subset. No source label,
		// external/global SB address, extra directive, data, preprocessor
		// or statement separator is accepted. We do not interpret opcodes.
		if !seenText||strings.ContainsAny(line,"#;:\"'<>")||strings.Contains(line,"/*")||
			typedIRSelectedSourceStaticBaseRE.MatchString(line)||strings.Contains(line,"·")||
			!typedIRSelectedSourceInstructionRE.MatchString(line){
			return nil,false,fmt.Errorf("unclassified selected assembly source statement")
		}
		op:=strings.Fields(line)[0]
		switch op{
		case "DATA","GLOBL","FUNCDATA","PCDATA","WORD","LONG","QUAD","BYTE","END","INCLUDE","CALL","JMP":
			return nil,false,fmt.Errorf("selected assembly source has an unsupported directive or symbol transfer: %s",op)
		}
		body=true
	}
	if !seenText||!body||len(symbols)==0{return nil,false,fmt.Errorf("missing complete selected assembly TEXT bodies")}
	return symbols,header,nil
}

// The same actual selected Go installation owns this standard include.
// Authenticate the restricted numeric macro language, then bind its
// entire regular file bytes into the revalidated source receipt. This
// is not permission for any other include or preprocessor directive.
func typedIRSelectedSourceTextflagHeader(root string)([]byte,error){
	if !filepath.IsAbs(root)||filepath.Clean(root)!=root{return nil,fmt.Errorf("different selected Go toolchain root")}
	raw,err:=typedIRSelectedSourceRead(filepath.Join(root,"pkg","include","textflag.h"),1<<20)
	if err!=nil{return nil,err}
	if !utf8.Valid(raw)||bytes.ContainsAny(raw,"\x00\r\\"){return nil,fmt.Errorf("different selected textflag.h encoding")}
	defs:=map[string]uint64{}
	for _,source:=range strings.Split(string(raw),"\n"){
		line:=typedIRSelectedSourceLine(source)
		if line==""{continue}
		m:=typedIRSelectedSourceNumericDefineRE.FindStringSubmatch(line)
		if len(m)!=3{return nil,fmt.Errorf("unclassified selected textflag.h macro")}
		if _,ok:=defs[m[1]];ok{return nil,fmt.Errorf("duplicate selected textflag.h macro")}
		value,err:=strconv.ParseUint(m[2],10,32);if err!=nil{return nil,fmt.Errorf("invalid selected numeric textflag.h macro")}
		defs[m[1]]=value
	}
	if defs["NOSPLIT"]!=4{return nil,fmt.Errorf("different selected numeric NOSPLIT flag")}
	return raw,nil
}

func typedIRSelectedSourceRegion(raw []byte,start,end int,sha string)bool{
	return start>=0&&start<end&&end<=len(raw)&&typedIRManualDigest(raw[start:end])==sha
}

func(d *typedIRSelectedSourceDispositions) collectPhysical()(*typedIRSelectedSourcePhysical,error){
	if d==nil||d.selection==nil{return nil,fmt.Errorf("missing selected source disposition metadata")}
	if err:=d.selection.revalidate();err!=nil{return nil,err}
	p:=&typedIRSelectedSourcePhysical{goBytes:map[string][]byte{},assemblyBytes:map[string][]byte{}}
	if d.capsule!=nil{p.capsuleTexts=map[string]typedIRSelectedCapsuleAssemblyText{}}
	p.receipt=typedIRSelectedSourceDispositionReceipt{
		Schema:typedIRSelectedSourceDispositionsReceiptSchema,ManifestPath:d.manifestRel,ManifestSHA256:d.manifestSHA,
		GoVersion:d.selection.environment.GOVERSION,GoOS:d.selection.environment.GOOS,GoArch:d.selection.environment.GOARCH,
		GoAMD64:d.selection.environment.GOAMD64,SelectedGoFiles:[]typedIRSelectedGoSourceReceipt{},Packages:d.spec.Packages,
	}
	specs:=map[string]*typedIRSelectedSourceDispositionPackageSpec{}
	for i:=range d.spec.Packages{pkg:=&d.spec.Packages[i];specs[pkg.GoPackage]=pkg}
	actual:=map[string]bool{}
	usedPaths:=map[string]bool{d.manifestRel:true}
	localCount:=0
	for i:=range d.selection.rows{
		row:=&d.selection.rows[i]
		if row.Standard{continue}
		if d.capsule!=nil{
			// The actual separate canonical capsule owns the other
			// selected/nonlocal/source-only source rows. This proof
			// covers every selected Go/assembly file in precisely
			// the explicitly generated subset owners, not all
			// foreign code in the native dependency graph.
			if !typedIRDependencyCapsuleLocal(row)||d.localDisposition.roles[row.ImportPath]!=typedIRDependencyCapsuleGeneratedSubset{continue}
		}
		if !typedIRDependencyCapsuleLocal(row){return nil,fmt.Errorf("selected source disposition requires ordinary main-module source: %s",row.ImportPath)}
		localCount++
		dir,err:=filepath.EvalSymlinks(row.Dir)
		if err!=nil||dir!=row.Dir||!filepath.IsAbs(dir)||!in(d.root,dir)||
			len(row.GoFiles)==0||len(row.GoFiles)!=len(row.CompiledGoFiles){
			return nil,fmt.Errorf("different selected ordinary local source package: %s",row.ImportPath)
		}
		if len(row.CgoFiles)+len(row.HFiles)+len(row.CFiles)+len(row.CXXFiles)+len(row.MFiles)+len(row.FFiles)+
			len(row.SwigFiles)+len(row.SwigCXXFiles)+len(row.SysoFiles)+len(row.EmbedFiles)+len(row.EmbedPatterns)!=0{
			return nil,fmt.Errorf("selected local source has unsupported non-assembly foreign or embedded code: %s",row.ImportPath)
		}
		pkg:=specs[row.ImportPath]
		if (len(row.SFiles)!=0)!=(pkg!=nil){return nil,fmt.Errorf("different exact selected assembly-bearing package roster: %s",row.ImportPath)}
		if pkg!=nil{actual[row.ImportPath]=true}
		goNames:=map[string]string{}
		goRel:=map[string]bool{}
		for _,name:=range row.GoFiles{
			if filepath.Base(name)!=name||filepath.Ext(name)!=".go"||!typedIRSelectedSourceRelative(name)||goNames[name]!=""{
				return nil,fmt.Errorf("different selected local Go file name: %s",row.ImportPath)
			}
			path:=filepath.Join(dir,name)
			rel,err:=filepath.Rel(d.root,path);if err!=nil{return nil,err};rel=filepath.ToSlash(rel)
			if _,err=typedIRSelectedSourcePath(d.root,rel);err!=nil||usedPaths[rel]{return nil,fmt.Errorf("duplicate or invalid selected physical Go source: %s",rel)}
			raw,err:=typedIRSelectedSourceRead(path,64<<20);if err!=nil{return nil,err}
			p.goBytes[rel]=raw
			goNames[name]=rel;goRel[rel]=true;usedPaths[rel]=true
			p.receipt.SelectedGoFiles=append(p.receipt.SelectedGoFiles,typedIRSelectedGoSourceReceipt{row.ImportPath,rel,len(raw),typedIRManualDigest(raw)})
		}
		for _,name:=range row.CompiledGoFiles{
			physical,err:=typedIRDependencyCapsulePhysicalName(dir,name,true)
			if err!=nil||goNames[physical]==""{return nil,fmt.Errorf("different exact selected compiled Go source: %s",row.ImportPath)}
			delete(goNames,physical)
		}
		if len(goNames)!=0{return nil,fmt.Errorf("incomplete exact selected compiled Go source: %s",row.ImportPath)}
		if pkg==nil{continue}

		assemblyNames:=map[string]bool{}
		for _,name:=range row.SFiles{
			if filepath.Base(name)!=name||filepath.Ext(name)!=".s"||!typedIRSelectedSourceRelative(name){return nil,fmt.Errorf("invalid selected assembly physical name")}
			rel,err:=filepath.Rel(d.root,filepath.Join(dir,name));if err!=nil{return nil,err};rel=filepath.ToSlash(rel)
			if _,err=typedIRSelectedSourcePath(d.root,rel);err!=nil||assemblyNames[rel]||usedPaths[rel]{
				return nil,fmt.Errorf("duplicate or invalid selected assembly path")
			}
			assemblyNames[rel]=true
		}
		asmSymbols:=map[string]bool{}
		for _,file:=range pkg.AssemblyFiles{
			if !assemblyNames[file.File]||usedPaths[file.File]{return nil,fmt.Errorf("unselected explicit assembly source file: %s",file.File)}
			delete(assemblyNames,file.File);usedPaths[file.File]=true
			path,err:=typedIRSelectedSourcePath(d.root,file.File);if err!=nil{return nil,err}
			raw,err:=typedIRSelectedSourceRead(path,64<<20);if err!=nil{return nil,err}
			if len(raw)!=file.Bytes||typedIRManualDigest(raw)!=file.SHA256{return nil,fmt.Errorf("changed selected assembly source bytes: %s",file.File)}
			var symbols []string
			var header bool
			if d.capsule==nil{
				symbols,header,err=typedIRSelectedSourceAssembly(raw)
			}else{
				var texts []typedIRSelectedCapsuleAssemblyText
				texts,header,err=typedIRSelectedCapsuleAssembly(raw)
				if err==nil{
					for _,body:=range texts{
						body.GoPackage,body.AssemblyFile=row.ImportPath,file.File
						key:=typedIRSelectedCapsuleAsmKey(row.ImportPath,body.Symbol)
						if _,exists:=p.capsuleTexts[key];exists{return nil,fmt.Errorf("duplicate actual capsule assembly TEXT source")}
						p.capsuleTexts[key]=body
						p.receipt.CapsuleTexts=append(p.receipt.CapsuleTexts,body)
						symbols=append(symbols,body.Symbol)
					}
				}
			}
			if err!=nil{return nil,fmt.Errorf("%s: %w",file.File,err)}
			for _,symbol:=range symbols{
				if asmSymbols[symbol]{return nil,fmt.Errorf("duplicate selected assembly TEXT symbol across files")}
				asmSymbols[symbol]=true
			}
			if header{
				// The actual package may not shadow the standard header.
				if _,err=os.Lstat(filepath.Join(dir,"textflag.h"));!os.IsNotExist(err){return nil,fmt.Errorf("selected assembly textflag.h shadow or inaccessible source")}
				if p.headerBytes==nil{
					p.headerBytes,err=typedIRSelectedSourceTextflagHeader(d.selection.environment.GOROOT)
					if err!=nil{return nil,err}
					p.receipt.TextflagHeader=&typedIRSelectedAssemblyFile{"pkg/include/textflag.h",len(p.headerBytes),typedIRManualDigest(p.headerBytes)}
				}
			}
			p.assemblyBytes[file.File]=raw
		}
		if len(assemblyNames)!=0{return nil,fmt.Errorf("incomplete exact selected assembly source file census")}
		for _,fn:=range pkg.BodylessFunctions{
			raw:=p.goBytes[fn.GoFile]
			if !goRel[fn.GoFile]||!asmSymbols[fn.AsmSymbol]||typedIRManualDigest(raw)!=fn.GoSHA256||
				!typedIRSelectedSourceRegion(raw,fn.DeclarationStart,fn.DeclarationEnd,fn.DeclarationSHA256)||
				!typedIRSelectedSourceRegion(raw,fn.DirectiveStart,fn.DirectiveEnd,fn.DirectiveSHA256)||
				string(raw[fn.DirectiveStart:fn.DirectiveEnd])!="//go:noescape"{
				return nil,fmt.Errorf("different explicit selected bodyless source/symbol: %s",fn.ID)
			}
			delete(asmSymbols,fn.AsmSymbol)
		}
		if len(asmSymbols)!=0{return nil,fmt.Errorf("unclassified selected assembly TEXT symbol")}
	}
	if localCount==0||len(actual)!=len(specs)||len(p.assemblyBytes)==0{return nil,fmt.Errorf("incomplete explicit selected assembly-bearing local source roster")}
	sort.Slice(p.receipt.SelectedGoFiles,func(i,j int)bool{
		a,b:=p.receipt.SelectedGoFiles[i],p.receipt.SelectedGoFiles[j]
		if a.GoPackage!=b.GoPackage{return a.GoPackage<b.GoPackage};return a.File<b.File
	})
	if d.capsule!=nil{
		if len(p.capsuleTexts)==0||len(p.capsuleTexts)!=len(p.receipt.CapsuleTexts){return nil,fmt.Errorf("different complete selected capsule TEXT source census")}
		sort.Slice(p.receipt.CapsuleTexts,func(i,j int)bool{
			a,b:=p.receipt.CapsuleTexts[i],p.receipt.CapsuleTexts[j]
			if a.GoPackage!=b.GoPackage{return a.GoPackage<b.GoPackage}
			if a.AssemblyFile!=b.AssemblyFile{return a.AssemblyFile<b.AssemblyFile}
			return a.Symbol<b.Symbol
		})
	}
	return p,nil
}

func prepareTypedIRSelectedSourceDispositions(root,selector string,profile typedIRGoEnvironment,
	rows []typedIRSelectedListPackage,manifest string)(*typedIRSelectedSourceDispositions,error){
	selection,err:=prepareTypedIRDependencyCapsuleSelection(root,selector,profile,rows)
	if err!=nil{return nil,err}
	if manifest==""{return nil,fmt.Errorf("missing explicit selected source dispositions manifest")}
	if !filepath.IsAbs(manifest){
		if !typedIRSelectedSourceRelative(manifest){return nil,fmt.Errorf("invalid selected source dispositions manifest path")}
		manifest=filepath.Join(root,filepath.FromSlash(manifest))
	}
	if filepath.Clean(manifest)!=manifest{return nil,fmt.Errorf("noncanonical selected source dispositions manifest path")}
	rel,err:=filepath.Rel(root,manifest);if err!=nil{return nil,err};rel=filepath.ToSlash(rel)
	path,err:=typedIRSelectedSourcePath(root,rel)
	if err!=nil||path!=manifest{return nil,fmt.Errorf("selected source dispositions manifest outside original source root")}
	raw,err:=typedIRSelectedSourceRead(path,4<<20);if err!=nil{return nil,err}
	spec,err:=typedIRReadSelectedSourceDispositions(raw);if err!=nil{return nil,err}
	d:=&typedIRSelectedSourceDispositions{selection:selection,root:root,selector:selector,manifestPath:path,
		manifestRel:rel,manifestRaw:raw,manifestSHA:typedIRManualDigest(raw),spec:spec}
	d.physical,err=d.collectPhysical()
	if err!=nil{return nil,err}
	encoded,err:=json.Marshal(d.physical.receipt);if err!=nil{return nil,err}
	d.sourceSHA=typedIRManualDigest(encoded)
	return d,nil
}

// This is only the early ordinary source gate. Neither the canonical
// bodyless declaration exception nor executable admission is granted
// by this physical selected-row predicate.
func(d *typedIRSelectedSourceDispositions) allowsAssembly(importPath string)bool{
	if d==nil||d.selection==nil||d.physical==nil{return false}
	row:=d.selection.byPath[importPath]
	if !typedIRDependencyCapsuleLocal(row)||len(row.SFiles)==0{return false}
	for _,pkg:=range d.spec.Packages{if pkg.GoPackage==importPath{return true}}
	return false
}

func(d *typedIRSelectedSourceDispositions) checkPhysical()error{
	if d==nil||d.selection==nil||d.physical==nil||d.root!=d.selection.root||d.selector!=d.selection.selector||
		!typedIRManualCanonicalDigest(d.manifestSHA)||!typedIRManualCanonicalDigest(d.sourceSHA){
		return fmt.Errorf("missing exact selected source disposition")
	}
	limit:=int64(4<<20)
	if d.capsule!=nil{
		// The one actual outer capsule manifest may include the
		// complete selected dependency source inventory. Its
		// already captured exact length is the bounded read size.
		limit=int64(len(d.manifestRaw))
	}
	raw,err:=typedIRSelectedSourceRead(d.manifestPath,limit)
	if err!=nil{return err}
	if !bytes.Equal(raw,d.manifestRaw)||typedIRManualDigest(raw)!=d.manifestSHA{return fmt.Errorf("selected source dispositions manifest changed")}
	var spec typedIRSelectedSourceDispositionsSpec
	if d.capsule==nil{spec,err=typedIRReadSelectedSourceDispositions(raw)
	}else{spec,err=d.capsuleSpec()}
	if err!=nil{return err}
	if !reflect.DeepEqual(spec,d.spec){return fmt.Errorf("selected source disposition roster changed")}
	now,err:=d.collectPhysical();if err!=nil{return err}
	encoded,err:=json.Marshal(now.receipt);if err!=nil{return err}
	if typedIRManualDigest(encoded)!=d.sourceSHA||!reflect.DeepEqual(now,d.physical){return fmt.Errorf("selected source disposition physical evidence changed")}
	return nil
}

// Capture only actual canonical checked source. Never parse an alternate
// local source owner or use the selected export package as its identity.
func(d *typedIRSelectedSourceDispositions) capture(l *typedIRLoader)(*typedIRSelectedSourceChecked,error){
	if l==nil||l.c==nil||l.c.fs==nil||l.c.root!=d.root||l.externalSource!=nil||len(l.logical)!=0{
		return nil,fmt.Errorf("different selected source disposition checker")
	}
	if d.capsule==nil{
		if l.capsulePlan!=nil||l.capsuleSelection!=nil||d.localDisposition!=nil{
			return nil,fmt.Errorf("different ordinary selected source disposition checker")
		}
	}else if d.localDisposition==nil||d.capsule.localDisposition!=d.localDisposition||
		d.localDisposition.loader!=l||d.localDisposition.compiler!=l.c||l.capsulePlan!=d.capsule||
		l.capsuleSelection!=d.selection{
		return nil,fmt.Errorf("different actual bound capsule selected source disposition checker")
	}
	out:=&typedIRSelectedSourceChecked{packages:map[string]*Package{},infos:map[string]*types.Info{},
		types:map[string]*types.Package{},files:map[string]*ast.File{},bodyless:map[*types.Func]*typedIRSelectedBodylessReceipt{}}
	specs:=map[string]typedIRSelectedBodylessSpec{}
	for _,pkg:=range d.spec.Packages{
		for _,fn:=range pkg.BodylessFunctions{specs[fn.ID]=fn}
	}
	seenTypes:=map[*types.Package]bool{}
	seenAST:=map[*ast.File]bool{}
	for i:=range d.selection.rows{
		row:=&d.selection.rows[i]
		if !typedIRDependencyCapsuleLocal(row){continue}
		if d.capsule!=nil&&d.localDisposition.roles[row.ImportPath]!=typedIRDependencyCapsuleGeneratedSubset{continue}
		pkg:=l.c.pkgs[row.ImportPath]
		if pkg==nil||pkg.State!=2||pkg.Info==nil||pkg.Type==nil||!pkg.Type.Complete()||
			pkg.Type.Path()!=row.ImportPath||pkg.Type.Name()!=row.Name||seenTypes[pkg.Type]||
			!reflect.DeepEqual(pkg.GoPackage,row.GoPackage)||len(pkg.Files)!=len(row.GoFiles){
			return nil,fmt.Errorf("different canonical selected local source checker owner: %s",row.ImportPath)
		}
		seenTypes[pkg.Type]=true
		out.packages[row.ImportPath]=pkg;out.infos[row.ImportPath]=pkg.Info;out.types[row.ImportPath]=pkg.Type
		expected,err:=typedIRDependencyCapsuleDirect(row);if err!=nil{return nil,err}
		imports:=map[string]*types.Package{}
		for _,path:=range expected{
			actual,err:=l.check(path);if err!=nil{return nil,err}
			if actual==nil||!actual.Complete()||actual.Path()!=path{return nil,fmt.Errorf("different canonical selected source import")}
			if typedIRDependencyCapsuleLocal(d.selection.byPath[path]){
				local:=l.c.pkgs[path]
				if local==nil||local.Type!=actual{return nil,fmt.Errorf("different checked selected local import")}
			}
			imports[path]=actual
		}
		seenImports:=map[string]bool{}
		for _,actual:=range pkg.Type.Imports(){
			if actual==nil||imports[actual.Path()]!=actual||seenImports[actual.Path()]{return nil,fmt.Errorf("different canonical selected source import roster")}
			seenImports[actual.Path()]=true
		}
		if len(seenImports)!=len(imports){return nil,fmt.Errorf("incomplete canonical selected source imports")}

		for j,file:=range pkg.Files{
			if file==nil||file.Name==nil||file.Name.Name!=row.Name||seenAST[file]{return nil,fmt.Errorf("different actual selected source AST")}
			seenAST[file]=true
			path:=filepath.Join(row.Dir,row.GoFiles[j])
			rel,err:=filepath.Rel(d.root,path);if err!=nil{return nil,err};rel=filepath.ToSlash(rel)
			raw,ok:=l.captured[file]
			tf:=l.c.fs.File(file.Pos())
			if !ok||tf==nil||tf.Name()!=path||tf.Size()!=len(raw)||!bytes.Equal(raw,d.physical.goBytes[rel])||
				!version.IsValid(pkg.Info.FileVersions[file])||out.files[rel]!=nil{
				return nil,fmt.Errorf("different actual selected original Go parser bytes: %s",rel)
			}
			out.files[rel]=file
			usedDirectives:=map[*ast.Comment]bool{}
			for _,decl:=range file.Decls{
				fn,ok:=decl.(*ast.FuncDecl);if !ok||fn.Body!=nil{continue}
				if fn.Name==nil||fn.Recv!=nil||fn.Type==nil||(fn.Type.TypeParams!=nil&&len(fn.Type.TypeParams.List)!=0){
					return nil,fmt.Errorf("unclassified selected bodyless Go declaration: %s",rel)
				}
				origin,ok:=pkg.Info.Defs[fn.Name].(*types.Func)
				if !ok||origin==nil||origin.Pkg()!=pkg.Type||origin.Origin()!=origin||pkg.Type.Scope().Lookup(origin.Name())!=origin||
					origin.Pos()!=fn.Name.Pos(){
					return nil,fmt.Errorf("different actual checked selected bodyless declaration: %s",rel)
				}
				sig,ok:=origin.Type().(*types.Signature)
				if !ok||sig.Recv()!=nil||sig.TypeParams().Len()!=0||origin.Name()!=fn.Name.Name{
					return nil,fmt.Errorf("unclassified checked selected bodyless callable: %s",rel)
				}
				id:="go.func/v1:"+row.ImportPath+"#"+origin.Name()
				want,ok:=specs[id]
				if !ok||!d.allowsAssembly(row.ImportPath)||out.bodyless[origin]!=nil||want.GoFile!=rel||
					tf.Offset(fn.Pos())!=want.DeclarationStart||tf.Offset(fn.End())!=want.DeclarationEnd||
					typedIRManualDigest(raw)!=want.GoSHA256||
					!typedIRSelectedSourceRegion(raw,want.DeclarationStart,want.DeclarationEnd,want.DeclarationSHA256){
					return nil,fmt.Errorf("unclassified or changed original selected bodyless declaration: %s",id)
				}
				if fn.Doc==nil{return nil,fmt.Errorf("missing original selected noescape directive: %s",id)}
				var directive *ast.Comment
				for _,c:=range fn.Doc.List{
					if c!=nil&&c.Text=="//go:noescape"{
						if directive!=nil{return nil,fmt.Errorf("duplicate original selected noescape directive: %s",id)}
						directive=c
					}
				}
				if directive==nil||usedDirectives[directive]||tf.Offset(directive.Pos())!=want.DirectiveStart||
					tf.Offset(directive.End())!=want.DirectiveEnd||
					!typedIRSelectedSourceRegion(raw,want.DirectiveStart,want.DirectiveEnd,want.DirectiveSHA256){
					return nil,fmt.Errorf("different actual noescape attachment to selected declaration: %s",id)
				}
				if d.capsule!=nil{
					text,ok:=d.physical.capsuleTexts[typedIRSelectedCapsuleAsmKey(row.ImportPath,want.AsmSymbol)]
					if !ok||text.GoPackage!=row.ImportPath||text.Symbol!=want.AsmSymbol||
						!typedIRSelectedCapsuleAssemblySignature(text,sig){
						return nil,fmt.Errorf("different actual selected capsule assembly frame source declaration: %s",id)
					}
				}
				usedDirectives[directive]=true
				out.bodyless[origin]=&typedIRSelectedBodylessReceipt{pkg:pkg,decl:fn,origin:origin,file:file,
					id:id,goFile:rel,goSHA256:want.GoSHA256,declarationSHA256:want.DeclarationSHA256,
					asmSymbol:want.AsmSymbol,directiveSHA256:want.DirectiveSHA256,
					declarationStart:want.DeclarationStart,declarationEnd:want.DeclarationEnd,
					directiveStart:want.DirectiveStart,directiveEnd:want.DirectiveEnd}
				delete(specs,id)
			}
			// No hidden go:linkname or unclassified executable Go
			// directive in any selected ordinary local source owner.
			for _,group:=range file.Comments{
				for _,comment:=range group.List{
					if comment==nil||!strings.HasPrefix(comment.Text,"//go:"){continue}
					if strings.HasPrefix(comment.Text,"//go:build ")||comment.Text=="//go:noescape"&&usedDirectives[comment]{continue}
					return nil,fmt.Errorf("unclassified selected local Go directive: %s:%d",rel,tf.Offset(comment.Pos()))
				}
			}
		}
	}
	expectedPackages:=len(l.c.pkgs)
	if d.capsule==nil{
		if len(l.captured)!=len(out.files){return nil,fmt.Errorf("incomplete ordinary selected source parser census")}
	}else{
		// The canonical full local checker and B actual physical
		// source receipts separately retain every other local owner.
		expectedPackages=len(d.spec.Packages)
		if len(out.bodyless)!=len(d.physical.capsuleTexts){return nil,fmt.Errorf("incomplete checked capsule assembly TEXT declaration census")}
	}
	if len(out.packages)!=expectedPackages||len(out.files)!=len(d.physical.goBytes)||
		len(specs)!=0||len(out.bodyless)==0{return nil,fmt.Errorf("incomplete exact canonical selected source disposition census")}
	return out,nil
}

func(d *typedIRSelectedSourceDispositions) bindChecked(l *typedIRLoader)error{
	if d==nil||d.compiler!=nil||d.loader!=nil||d.checked!=nil||d.bodylessOrigins!=nil{return fmt.Errorf("different selected source dispositions binding transaction")}
	if err:=d.checkPhysical();err!=nil{return err}
	out,err:=d.capture(l);if err!=nil{return err}
	d.compiler,d.loader,d.fset,d.checked=l.c,l,l.c.fs,out
	d.bodylessOrigins=out.bodyless
	return nil
}

func(d *typedIRSelectedSourceDispositions) matchesCompiler(c *Compiler)bool{
	return d!=nil&&c!=nil&&d.compiler==c&&d.loader!=nil&&d.loader.c==c&&
		d.fset==c.fs&&d.checked!=nil&&len(d.bodylessOrigins)!=0&&
		(d.capsule==nil&&d.localDisposition==nil||
			d.capsule!=nil&&d.localDisposition!=nil&&d.capsule.localDisposition==d.localDisposition&&
				d.localDisposition.compiler==c&&d.localDisposition.loader==d.loader&&
				d.loader.capsulePlan==d.capsule&&d.loader.capsuleSelection==d.selection)
}

func(d *typedIRSelectedSourceDispositions) bodyless(pkg *Package,decl *ast.FuncDecl,origin *types.Func)bool{
	if d==nil||!d.matchesCompiler(d.compiler)||pkg==nil||decl==nil||origin==nil{return false}
	row:=d.bodylessOrigins[origin]
	return row!=nil&&row.pkg==pkg&&row.decl==decl&&row.origin==origin&&decl.Body==nil&&
		pkg.Info!=nil&&pkg.Info.Defs[decl.Name]==origin&&d.checked.packages[pkg.ImportPath]==pkg
}

func(d *typedIRSelectedSourceDispositions) revalidate()error{
	if d==nil||!d.matchesCompiler(d.compiler){return fmt.Errorf("missing actual canonical selected source dispositions binding")}
	if err:=d.checkPhysical();err!=nil{return err}
	now,err:=d.capture(d.loader);if err!=nil{return err}
	if len(now.packages)!=len(d.checked.packages)||len(now.files)!=len(d.checked.files)||
		len(now.bodyless)!=len(d.bodylessOrigins)||len(d.checked.bodyless)!=len(d.bodylessOrigins){
		return fmt.Errorf("different retained selected source disposition checker census")
	}
	for path,pkg:=range now.packages{
		if d.checked.packages[path]!=pkg||d.checked.infos[path]!=now.infos[path]||d.checked.types[path]!=now.types[path]{
			return fmt.Errorf("different retained actual local source checker object")
		}
	}
	for path,file:=range now.files{if d.checked.files[path]!=file{return fmt.Errorf("different retained actual original Go AST")}}
	for origin,row:=range now.bodyless{
		old:=d.bodylessOrigins[origin]
		if old==nil||old!=d.checked.bodyless[origin]||*old!=*row||!d.bodyless(old.pkg,old.decl,origin){
			return fmt.Errorf("different retained actual selected bodyless declaration receipt")
		}
	}
	return nil
}

func(d *typedIRSelectedSourceDispositions) receipt()(any,error){
	if err:=d.revalidate();err!=nil{return nil,err}
	// Copy the serializable receipt so callers get no reference into the
	// immutable source plan or its canonical checked source objects.
	raw,err:=json.Marshal(d.physical.receipt);if err!=nil{return nil,err}
	var out typedIRSelectedSourceDispositionReceipt
	if err=json.Unmarshal(raw,&out);err!=nil{return nil,err}
	return out,nil
}
