package main

// Native-only source extractor. The one original writer fixture is
// authored from the exact retained pinned Go test, never reconstructed
// from a summary or from a later observed database. This program does
// not import TreeDB, build the writer, or execute any original program.
import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	sourceSize = 22986
	sourceGit = "d94f24932d81e7c032b1b0c680aace82502a8866"
	sourceSHA = "5e24b9a8cfbaacc28778f3dc21232a6016455a22c9b45abc749d42248f2f5ae2"
	originalTest = "TestOpen_LocalAndRemoteParity"
	writerTest = "TestFreezeOriginal597"
	originalPackage = "treedb.dev"
	firstLine = 43
	writerEndLine = 97
)

type span struct {
	Start int `json:"start"`
	End int `json:"end"`
}
type imported struct {
	Alias string `json:"alias"`
	Path string `json:"path"`
	Span span `json:"span"`
	Used bool `json:"used_by_writer"`
}
type receipt struct {
	Schema string `json:"schema"`
	OriginalTest string `json:"original_test"`
	OriginalPath string `json:"original_path"`
	OriginalGit string `json:"original_git"`
	OriginalSHA256 string `json:"original_sha256"`
	OriginalBytes int `json:"original_bytes"`
	OriginalFunction span `json:"original_function"`
	WriterStartLine int `json:"writer_start_line"`
	WriterEndLine int `json:"writer_end_line"`
	OriginalBodyPrefix span `json:"original_body_prefix"`
	OriginalBodyPrefixSHA256 string `json:"original_body_prefix_sha256"`
	DirectoryStatement span `json:"directory_statement"`
	DirectorySourceSHA256 string `json:"directory_source_sha256"`
	UnchangedWriterSuffix span `json:"unchanged_writer_suffix"`
	UnchangedWriterSuffixSHA256 string `json:"unchanged_writer_suffix_sha256"`
	CheckpointStatement span `json:"checkpoint_statement"`
	CloseStatement span `json:"close_statement"`
	Imports []imported `json:"original_imports"`
	WriterVariable string `json:"writer_variable"`
	OptionsVariable string `json:"options_variable"`
	ReferenceMapVariable string `json:"reference_map_variable"`
	WriterCallSites map[string]int `json:"writer_call_sites"`
	GeneratedTest string `json:"generated_test"`
	GeneratedBytes int `json:"generated_bytes"`
	GeneratedSHA256 string `json:"generated_sha256"`
	GeneratedOriginalSuffix span `json:"generated_original_suffix"`
	ActualApplicationExecution bool `json:"actual_application_execution"`
}

func sha(raw []byte) string {
	s := sha256.Sum256(raw)
	return hex.EncodeToString(s[:])
}
func git(raw []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(raw))
	h.Write(raw)
	return hex.EncodeToString(h.Sum(nil))
}
func canonical(path string) bool {
	return path != "" && filepath.IsAbs(path) && filepath.Clean(path) == path
}
func readOriginal(name string) ([]byte,error) {
	if !canonical(name) { return nil,fmt.Errorf("noncanonical original source path") }
	resolved,err := filepath.EvalSymlinks(name)
	if err != nil || resolved != name { return nil,fmt.Errorf("noncanonical actual original source") }
	before,err := os.Lstat(name)
	if err != nil || !before.Mode().IsRegular() || before.Size() != sourceSize {
		return nil,fmt.Errorf("different actual pinned readonly test physical type/size")
	}
	raw,err := os.ReadFile(name)
	if err != nil { return nil,err }
	after,err := os.Lstat(name)
	if err != nil || !os.SameFile(before,after) || !after.ModTime().Equal(before.ModTime()) ||
		len(raw) != sourceSize || sha(raw) != sourceSHA || git(raw) != sourceGit {
		return nil,fmt.Errorf("different exact original readonly test bytes")
	}
	return raw,nil
}
func newPath(name string) error {
	if !canonical(name) { return fmt.Errorf("noncanonical generated source/receipt path") }
	parent := filepath.Dir(name)
	p,err := filepath.EvalSymlinks(parent)
	if err != nil || p != parent { return fmt.Errorf("noncanonical generated source/receipt parent") }
	info,err := os.Lstat(parent)
	if err != nil || !info.IsDir() { return fmt.Errorf("missing generated source/receipt parent") }
	if _,err = os.Lstat(name); !os.IsNotExist(err) { return fmt.Errorf("generated source/receipt path already exists") }
	return nil
}
func emit(name string, raw []byte) error {
	if err:=newPath(name);err!=nil{return err}
	f,err:=os.OpenFile(name,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
	if err!=nil{return err}
	n,writeErr:=f.Write(raw)
	closeErr:=f.Close()
	if writeErr!=nil{return writeErr}
	if closeErr!=nil{return closeErr}
	if n!=len(raw){return fmt.Errorf("short generated source/receipt write")}
	actual,err:=os.ReadFile(name)
	if err!=nil||sha(actual)!=sha(raw){return fmt.Errorf("different actual generated source/receipt bytes")}
	return nil
}
func interval(fs *token.FileSet,n ast.Node) span {
	return span{fs.PositionFor(n.Pos(),false).Offset,fs.PositionFor(n.End(),false).Offset}
}
func actualIdent(e ast.Expr) *ast.Ident {
	i,_:=e.(*ast.Ident)
	return i
}
func nameIs(e ast.Expr,name string) bool {
	i:=actualIdent(e)
	return i!=nil&&i.Name==name
}
func sameLocal(e ast.Expr,decl *ast.Ident) bool {
	i:=actualIdent(e)
	return i!=nil&&decl!=nil&&decl.Obj!=nil&&i.Obj==decl.Obj&&i.Name==decl.Name
}
func selector(e ast.Expr) (*ast.Ident,string,bool) {
	s,ok:=e.(*ast.SelectorExpr)
	if !ok{return nil,"",false}
	base:=actualIdent(s.X)
	if base==nil{return nil,"",false}
	return base,s.Sel.Name,true
}
func aliasOf(spec *ast.ImportSpec,pkg string) string {
	if spec.Name!=nil{return spec.Name.Name}
	if pkg==originalPackage{return "treedb"} // authenticated actual selected package Name
	return path.Base(pkg)
}
func stringByteMap(t ast.Expr) bool {
	m,ok:=t.(*ast.MapType)
	if !ok||!nameIs(m.Key,"string"){return false}
	a,ok:=m.Value.(*ast.ArrayType)
	return ok&&a.Len==nil&&(nameIs(a.Elt,"byte")||nameIs(a.Elt,"uint8"))
}
func makeReferenceMap(e ast.Expr) bool {
	switch x:=e.(type) {
	case *ast.CompositeLit:
		return stringByteMap(x.Type)
	case *ast.CallExpr:
		return nameIs(x.Fun,"make")&&len(x.Args)>=1&&stringByteMap(x.Args[0])
	}
	return false
}
func rootCall(e ast.Expr,method string) (*ast.CallExpr,bool) {
	c,ok:=e.(*ast.CallExpr)
	if !ok{return nil,false}
	base,sel,ok:=selector(c.Fun)
	return c,ok&&base.Name=="treedb"&&base.Obj==nil&&sel==method
}
func optsField(e ast.Expr,opts *ast.Ident) (string,bool) {
	s,ok:=e.(*ast.SelectorExpr)
	if !ok{return "",false}
	if sameLocal(s.X,opts){return s.Sel.Name,true}
	p,ok:=optsField(s.X,opts)
	if !ok{return "",false}
	return p+"."+s.Sel.Name,true
}

func extract(raw []byte) ([]byte,*receipt,error) {
	fs:=token.NewFileSet()
	f,err:=parser.ParseFile(fs,"readonly/readonly_test.go",raw,parser.ParseComments|parser.AllErrors)
	if err!=nil{return nil,nil,err}
	var fn *ast.FuncDecl
	for _,decl:=range f.Decls{
		x,ok:=decl.(*ast.FuncDecl)
		if !ok||x.Name.Name!=originalTest{continue}
		if fn!=nil{return nil,nil,fmt.Errorf("duplicate original writer test")}
		fn=x
	}
	if fn==nil||fn.Recv!=nil||fn.Body==nil||fn.Type.Params==nil||
		len(fn.Type.Params.List)!=1||fn.Type.Results!=nil||
		fs.PositionFor(fn.Pos(),false).Line!=firstLine{
		return nil,nil,fmt.Errorf("different pinned original writer test declaration")
	}
	param:=fn.Type.Params.List[0]
	if len(param.Names)!=1||param.Names[0].Name!="t"||param.Names[0].Obj==nil{
		return nil,nil,fmt.Errorf("different actual original testing receiver")
	}
	testParam:=param.Names[0]
	star,ok:=param.Type.(*ast.StarExpr)
	if !ok{return nil,nil,fmt.Errorf("different actual original testing parameter type")}
	testAlias,member,ok:=selector(star.X)
	if !ok||member!="T"{return nil,nil,fmt.Errorf("different actual original testing parameter")}
	allImports:=[]imported{}
	importByAlias:=map[string]int{}
	pathSeen:=map[string]bool{}
	for _,spec:=range f.Imports{
		pkg,err:=strconv.Unquote(spec.Path.Value);if err!=nil{return nil,nil,err}
		alias:=aliasOf(spec,pkg)
		if alias=="."||pkg==""||pathSeen[pkg]{
			return nil,nil,fmt.Errorf("ambiguous or unsupported original import %q",pkg)
		}
		pathSeen[pkg]=true
		// Blank imports outside the extracted writer statements are
		// explicitly not part of this independent native writer command.
		if alias!="_"{
			if !token.IsIdentifier(alias){return nil,nil,fmt.Errorf("noncanonical original import alias")}
			if _,exists:=importByAlias[alias];exists{return nil,nil,fmt.Errorf("ambiguous original import alias")}
			importByAlias[alias]=len(allImports)
		}
		allImports=append(allImports,imported{Alias:alias,Path:pkg,Span:interval(fs,spec)})
	}
	ti,ok:=importByAlias[testAlias.Name]
	if !ok||allImports[ti].Path!="testing"{return nil,nil,fmt.Errorf("different actual testing package import")}
	allImports[ti].Used=true
	gi,ok:=importByAlias["treedb"]
	if !ok||allImports[gi].Path!=originalPackage{
		return nil,nil,fmt.Errorf("different actual writer library import")
	}

	// Use the exact authenticated original line boundary; never select
	// a later readonly or remote half by recognizing matching values.
	prefix:=[]ast.Stmt{}
	for _,stmt:=range fn.Body.List{
		line:=fs.PositionFor(stmt.Pos(),false).Line
		end:=fs.PositionFor(stmt.End(),false).Line
		if line>writerEndLine{break}
		if end>writerEndLine{return nil,nil,fmt.Errorf("original statement straddles writer boundary")}
		prefix=append(prefix,stmt)
	}
	if len(prefix)<5||len(prefix)>=len(fn.Body.List)||
		fs.PositionFor(prefix[len(prefix)-1].End(),false).Line!=writerEndLine{
		return nil,nil,fmt.Errorf("different complete original writer prefix boundary")
	}
	dirStmt,ok:=prefix[0].(*ast.AssignStmt)
	if !ok||dirStmt.Tok!=token.DEFINE||len(dirStmt.Lhs)!=1||len(dirStmt.Rhs)!=1||
		!nameIs(dirStmt.Lhs[0],"dir")||fs.PositionFor(dirStmt.Pos(),false).Line!=44{
		return nil,nil,fmt.Errorf("different actual original t.TempDir statement")
	}
	dirVar:=actualIdent(dirStmt.Lhs[0])
	dirCall,ok:=dirStmt.Rhs[0].(*ast.CallExpr)
	if !ok||len(dirCall.Args)!=0{return nil,nil,fmt.Errorf("different actual original t.TempDir invocation")}
	tbase,method,ok:=selector(dirCall.Fun)
	if !ok||method!="TempDir"||!sameLocal(tbase,testParam){return nil,nil,fmt.Errorf("different original TempDir owner")}

	var opts,writer,expected *ast.Ident
	for _,stmt:=range prefix[1:]{
		switch x:=stmt.(type){
		case *ast.AssignStmt:
			if x.Tok!=token.DEFINE{continue}
			if len(x.Rhs)==1 {
				if c,yes:=rootCall(x.Rhs[0],"OptionsFor");yes{
					if opts!=nil||len(x.Lhs)!=1||len(c.Args)!=2||!sameLocal(c.Args[1],dirVar){
						return nil,nil,fmt.Errorf("different original writer options declaration")
					}
					qual,profile,yes:=selector(c.Args[0])
					if !yes||qual.Name!="treedb"||qual.Obj!=nil||profile!="ProfileNoWALFast"{
						return nil,nil,fmt.Errorf("different original writer profile")
					}
					opts=actualIdent(x.Lhs[0])
				}
				if c,yes:=rootCall(x.Rhs[0],"Open");yes{
					if writer!=nil||opts==nil||len(x.Lhs)!=2||len(c.Args)!=1||!sameLocal(c.Args[0],opts){
						return nil,nil,fmt.Errorf("different original writer Open call")
					}
					writer=actualIdent(x.Lhs[0])
				}
			}
			if len(x.Lhs)==len(x.Rhs){
				for j,e:=range x.Rhs{
					if makeReferenceMap(e){
						if expected!=nil{return nil,nil,fmt.Errorf("ambiguous original expected value map")}
						expected=actualIdent(x.Lhs[j])
					}
				}
			}
		case *ast.DeclStmt:
			d,ok:=x.Decl.(*ast.GenDecl)
			if !ok||d.Tok!=token.VAR{continue}
			for _,raw:=range d.Specs{
				v,ok:=raw.(*ast.ValueSpec);if !ok{continue}
				if len(v.Names)==1&&(stringByteMap(v.Type)||len(v.Values)==1&&makeReferenceMap(v.Values[0])){
					if expected!=nil{return nil,nil,fmt.Errorf("ambiguous original expected value map")}
					expected=v.Names[0]
				}
			}
		}
	}
	if opts==nil||opts.Obj==nil||writer==nil||writer.Obj==nil||expected==nil||expected.Obj==nil{
		return nil,nil,fmt.Errorf("missing actual original writer/options/reference map declaration")
	}

	calls:=map[string]int{}
	thresholds,updates,deletes:=0,0,0
	rootCalls:=map[string]int{}
	writerUses:=map[*ast.Ident]bool{writer:true}
	testUses:=map[*ast.Ident]bool{}
	var bad error
	for _,stmt:=range prefix[1:]{
		ast.Inspect(stmt,func(n ast.Node)bool{
			if bad!=nil{return false}
			switch x:=n.(type){
			case *ast.GoStmt,*ast.DeferStmt:
				bad=fmt.Errorf("original writer prefix contains asynchronous or deferred work");return false
			case *ast.Ident:
				if sameLocal(x,writer)&&!writerUses[x] {
					bad=fmt.Errorf("unexpected original writer reference outside direct API call");return false
				}
				if sameLocal(x,testParam)&&!testUses[x] {
					bad=fmt.Errorf("unexpected original testing receiver reference outside direct fatal call");return false
				}
			case *ast.AssignStmt:
				for j,lhs:=range x.Lhs{
					if field,yes:=optsField(lhs,opts);yes{
						var num *ast.BasicLit
						if len(x.Rhs)==len(x.Lhs){num,_=x.Rhs[j].(*ast.BasicLit)}
						if x.Tok!=token.ASSIGN||field!="ValueLog.PointerThreshold"||num==nil||
							num.Kind!=token.INT||num.Value!="64"{
							bad=fmt.Errorf("different additional original writer option assignment");return false
						}
						thresholds++
					}
					if ix,ok:=lhs.(*ast.IndexExpr);ok&&sameLocal(ix.X,expected){updates++}
				}
			case *ast.CallExpr:
				if nameIs(x.Fun,"delete")&&len(x.Args)==2&&sameLocal(x.Args[0],expected){deletes++}
				base,method,ok:=selector(x.Fun)
				if ok&&sameLocal(base,writer){
					writerUses[base]=true
					switch method{
					case "Set","Delete","Checkpoint","Close":calls[method]++
					default:bad=fmt.Errorf("unexpected original writer API %s",method);return false
					}
				}
				if ok&&sameLocal(base,testParam){
					testUses[base]=true
					if method!="Fatal"&&method!="Fatalf" {
						bad=fmt.Errorf("different original testing call in writer prefix: %s",method);return false
					}
				}
				if ok&&base.Name=="treedb"&&base.Obj==nil{
					switch method{
					case "OptionsFor","Open":rootCalls[method]++
					default:bad=fmt.Errorf("unexpected original writer library API %s",method);return false
					}
				}
			case *ast.SelectorExpr:
				if id:=actualIdent(x.X);id!=nil&&id.Obj==nil{
					if j,exists:=importByAlias[id.Name];exists{allImports[j].Used=true}else{
						// Standard aliases and the actual original treedb
						// import are derived from checked original syntax.
						bad=fmt.Errorf("unresolved qualifier in original writer prefix: %s",id.Name);return false
					}
				}
			}
			return true
		})
	}
	if bad!=nil{return nil,nil,bad}
	if thresholds!=1||updates==0||deletes==0||calls["Set"]==0||calls["Delete"]==0||
		rootCalls["OptionsFor"]!=1||rootCalls["Open"]!=1||
		calls["Checkpoint"]!=1||calls["Close"]!=1||!allImports[gi].Used{
		return nil,nil,fmt.Errorf("different original writer API/reference/option census")
	}
	lastCallIn:=func(stmt ast.Stmt,method string)bool{
		n:=0
		ast.Inspect(stmt,func(x ast.Node)bool{
			c,ok:=x.(*ast.CallExpr);if !ok{return true}
			base,m,yes:=selector(c.Fun)
			if yes&&m==method&&sameLocal(base,writer){n++}
			return true
		})
		return n==1
	}
	last,checkpoint:=prefix[len(prefix)-1],prefix[len(prefix)-2]
	if !lastCallIn(last,"Close")||!lastCallIn(checkpoint,"Checkpoint"){
		return nil,nil,fmt.Errorf("original writer must end in real Checkpoint then Close")
	}

	dir:=interval(fs,dirStmt)
	bodyStart:=fs.PositionFor(fn.Body.Lbrace,false).Offset
	end:=interval(fs,last).End
	if bodyStart<0||dir.Start<bodyStart||dir.End<=dir.Start||end<=dir.End||end>len(raw){
		return nil,nil,fmt.Errorf("invalid exact original source boundary")
	}
	var out strings.Builder
	out.WriteString("// Native-only exact retained original writer prefix; never a translated reader.\n")
	out.WriteString("package writerfixture\n\nimport (\n")
	for _,imp:=range allImports{
		if !imp.Used{continue}
		out.WriteString("\t");out.Write(raw[imp.Span.Start:imp.Span.End]);out.WriteString("\n")
	}
	out.WriteString(")\n\nfunc "+writerTest+"(t *"+testAlias.Name+".T) ")
	out.Write(raw[bodyStart:dir.Start])
	out.WriteString("dir := originalWriterDirectory(t)")
	suffixStart:=out.Len()
	out.Write(raw[dir.End:end])
	suffixEnd:=out.Len()
	out.WriteString("\n\temitOriginalWriterReference(t, "+expected.Name+")\n}\n")
	generated:=[]byte(out.String())
	if string(generated[suffixStart:suffixEnd])!=string(raw[dir.End:end]){
		return nil,nil,fmt.Errorf("different generated exact original writer suffix")
	}
	if _,err:=parser.ParseFile(token.NewFileSet(),"writer_test.go",generated,parser.AllErrors);err!=nil{
		return nil,nil,fmt.Errorf("generated exact writer test parse: %w",err)
	}
	r:=&receipt{Schema:"treedb-original-writer-source/v1",OriginalTest:originalTest,
		OriginalPath:"readonly/readonly_test.go",OriginalGit:sourceGit,OriginalSHA256:sourceSHA,
		OriginalBytes:sourceSize,OriginalFunction:interval(fs,fn),WriterStartLine:firstLine,WriterEndLine:writerEndLine,
		OriginalBodyPrefix:span{bodyStart,end},OriginalBodyPrefixSHA256:sha(raw[bodyStart:end]),
		DirectoryStatement:dir,DirectorySourceSHA256:sha(raw[dir.Start:dir.End]),
		UnchangedWriterSuffix:span{dir.End,end},UnchangedWriterSuffixSHA256:sha(raw[dir.End:end]),
		CheckpointStatement:interval(fs,checkpoint),CloseStatement:interval(fs,last),Imports:allImports,
		WriterVariable:writer.Name,OptionsVariable:opts.Name,ReferenceMapVariable:expected.Name,
		WriterCallSites:calls,GeneratedTest:writerTest,GeneratedBytes:len(generated),GeneratedSHA256:sha(generated),
		GeneratedOriginalSuffix:span{suffixStart,suffixEnd},ActualApplicationExecution:false}
	return generated,r,nil
}

func main(){
	original:=flag.String("original","","canonical retained original readonly/readonly_test.go")
	output:=flag.String("out","","new native-only writer_test.go")
	evidence:=flag.String("receipt","","new exact source extraction JSON receipt")
	flag.Parse()
	err:=func()error{
		if flag.NArg()!=0||*original==*output||*original==*evidence||*output==*evidence{return fmt.Errorf("different exclusive source extraction paths")}
		if err:=newPath(*output);err!=nil{return err}
		if err:=newPath(*evidence);err!=nil{return err}
		raw,err:=readOriginal(*original);if err!=nil{return err}
		generated,r,err:=extract(raw);if err!=nil{return err}
		before,err:=readOriginal(*original);if err!=nil||sha(before)!=sha(raw){return fmt.Errorf("original test changed during extraction")}
		doc,err:=json.MarshalIndent(r,"","  ");if err!=nil{return err}
		if err=emit(*output,generated);err!=nil{return err}
		return emit(*evidence,append(doc,'\n'))
	}()
	if err!=nil{fmt.Fprintf(os.Stderr,"original readonly writer source extraction STOP: %v\n",err);os.Exit(1)}
}
