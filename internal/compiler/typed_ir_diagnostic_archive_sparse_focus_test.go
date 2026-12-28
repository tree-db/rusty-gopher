package compiler

import(
    "encoding/json"
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strconv"
    "strings"
    "testing"
)

func TestTypedIRArchiveSelectedLiteralSparseCheckedOwner(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    var text strings.Builder
    text.WriteString("package base\nfunc Leaf(v int)int{return v}\nfunc Focus(x int)int{f:=func()int{return Leaf(x)};return f()}\n")
    // Deliberately exceed the existing whole-owner checked declaration
    // focus limit using actual independently checked unrelated bodies,
    // not synthetic metadata or an enlarged index cap.
    for i:=0;i<4100;i++{fmt.Fprintf(&text,"func Unused%04d()int{return %d}\n",i,i)}
    source:=text.String()
    offset:=strings.Index(source,"func()int{return Leaf(x)}")
    if offset<0{t.Fatal("missing exact neutral selected literal")}
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Focus(2)}\n",main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
    const root="go.func/v1:example.test/base#Focus"
    for _,selected:=range []bool{false,true}{t.Run(fmt.Sprintf("selected=%t",selected),func(t *testing.T){
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cuts-only"}
        if selected{args=append(args,"--archive-admission-focus-closure",strconv.Itoa(offset))}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different exact source-only selected root stop: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("sparse checked source selection emitted application")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticFocusCutsOnly||!a.DiagnosticFocusCutsOnlyStop||a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("different sparse root source-only authority")}
        checked:=a.DiagnosticCheckedSource
        ownerCount:=0
        for _,p:=range checked.Packages{if p.Package=="example.test/base"{
            if p.Status!="source_typechecked"||len(p.Sources)!=1||ownerCount!=0{t.Fatal("different actual neutral root owner source census")}
            ownerCount=len(p.Declarations)
        }}
        if ownerCount!=4102||ownerCount<=typedIRArchiveFocusMaxIndexRows{t.Fatal("different actual checked large root owner",ownerCount)}
        f:=checked.FocusedSourceCalls
        if f==nil||!f.RootCutsOnly||f.Complete||f.CompleteRootCutCensus||f.LocalBody!=nil||f.RootCutLocalIR!=nil{t.Fatal("different sparse source-only report")}
        if !selected{
            if f.Status!="incomplete"||f.Failure!="focused checked source owner index budget exceeded"||f.IndexedOwners!=0||f.IndexedDeclarations!=0||f.VisitedNodes!=0||f.SparseIndex!=nil||f.SelectedLiteral!=nil||f.CompleteSelectedLiteralCutCensus||len(f.Bodies)!=0||len(f.Sites)!=0||len(f.CutDeclarations)!=0{t.Fatalf("default whole-owner cap changed %+v",f)}
            return
        }
        s,r:=f.SparseIndex,f.SelectedLiteral
        if f.Status!="complete_selected_literal_cut_census"||f.Failure!=""||!f.CompleteSelectedLiteralCutCensus||s==nil||r==nil||!r.Complete||r.StorageAuthority||r.EmissionAuthority||
            f.IndexedOwners!=1||f.IndexedDeclarations!=2||s.Owners!=1||s.MaterializedTargets!=2||s.DeclarationProbes<=2||s.DeclarationProbes>typedIRArchiveFocusMaxIndexRows||
            s.FileProbes<=0||s.FileProbes>typedIRArchiveFocusMaxFiles||s.ASTDeclarationProbes<=0||s.ASTDeclarationProbes>typedIRArchiveFocusMaxIndexDecls||
            len(f.Bodies)!=1||f.Bodies[0].ID!=root||len(f.CutDeclarations)!=1||f.CutDeclarations[0].ID!="go.func/v1:example.test/base#Leaf"||len(f.Sites)!=1{
            t.Fatalf("different actual bounded selected sparse index/capture receipt %+v",f)
        }
        if len(r.Literals)!=1||r.Selected!=1||r.Literals[0].Source.Start!=offset||len(r.Captures)!=1||len(r.Uses)!=1||len(r.Demands)!=1||r.Captures[0].Name!="x"||r.Captures[0].Owner!=0||
            r.Uses[0].Variable!=r.Captures[0].ID||r.Demands[0].Variable!=r.Captures[0].ID||!r.Demands[0].Direct||r.Demands[0].Transitive||
            f.Sites[0].Site.Target!=f.CutDeclarations[0].ID||f.Sites[0].Boundary!="nested_closure"{
            t.Fatalf("different actual selected root/cut/checked variable observation %+v",r)
        }
    })}
}

func TestTypedIRArchiveSparseDeclarationProbeBudgetAndDuplicate(t *testing.T){
    // Adjacent contradictory ID rows and exhausted actual probes are
    // refused even when a binary search happens to locate the ID.
    a:=typedIRArchiveDiagnosticSourceDeclaration{ID:"go.func/v1:example.test/base#A"}
    b:=typedIRArchiveDiagnosticSourceDeclaration{ID:"go.func/v1:example.test/base#B"}
    o:=&typedIRArchiveSparseFocusOwner{row:&typedIRArchiveDiagnosticSourcePackage{Declarations:[]typedIRArchiveDiagnosticSourceDeclaration{a,b,b}}}
    s:=&typedIRArchiveSparseFocusIndex{}
    if _,e:=s.row(o,b.ID);e==nil||e.Error()!="different sparse checked declaration ordering/uniqueness"{t.Fatalf("duplicate target row admitted: %v",e)}
    s.work.DeclarationProbes=typedIRArchiveFocusMaxIndexRows
    if _,e:=s.row(o,a.ID);e==nil||e.Error()!="selected literal sparse checked declaration probe budget exceeded"{t.Fatalf("exhausted checked target row probes admitted: %v",e)}
    if s.work.DeclarationProbes!=typedIRArchiveFocusMaxIndexRows{t.Fatal("exhausted sparse work exceeded existing cap")}
}

func TestTypedIRArchiveSparseRootFileProbeBoundary(t *testing.T){
    // Build actual parsed and checked package sources at the exact
    // existing budget, one above it, and a contradictory copied roster.
    for _,n:=range []int{typedIRArchiveFocusMaxFiles,typedIRArchiveFocusMaxFiles+1}{
        t.Run(fmt.Sprintf("files=%d",n),func(t *testing.T){
            fs:=token.NewFileSet()
            const path="example.test/base"
            files:=[]*ast.File{}
            sources:=[]typedIRArchiveDiagnosticSourceFile{}
            physical:=map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{}
            cached:=map[*ast.File]string{}
            var root *ast.FuncDecl
            for i:=0;i<n;i++{
                name:=fmt.Sprintf("f%04d.go",i)
                fn:=fmt.Sprintf("Unused%04d",i)
                if i==n-1{fn="Focus"}
                raw:=[]byte(fmt.Sprintf("package base\nfunc %s(){}\n",fn))
                f,e:=parser.ParseFile(fs,name,raw,parser.AllErrors);if e!=nil{t.Fatal(e)}
                files=append(files,f)
                if i==n-1{root=f.Decls[0].(*ast.FuncDecl)}
                sha:=externalSHA(raw)
                cached[f]=sha
                physical[f]=typedIRArchiveDiagnosticPhysicalFile{logical:name,raw:raw}
                sources=append(sources,typedIRArchiveDiagnosticSourceFile{GoFile:name,SHA256:sha,Bytes:len(raw)})
            }
            info:=&types.Info{Defs:map[*ast.Ident]types.Object{}}
            conf:=types.Config{}
            checked,e:=conf.Check(path,fs,files,info);if e!=nil{t.Fatal(e)}
            if root==nil||!checked.Complete()||checked.Scope().Lookup("Focus")!=info.Defs[root.Name]{t.Fatal("different actual checked root source")}
            p:=&Package{GoPackage:GoPackage{ImportPath:path},Files:files,Type:checked,Info:info,State:2}
            source:=&typedIRArchiveDiagnosticSourcePackage{Package:path,Status:"source_typechecked",Sources:sources}
            decl:=typedIRArchiveDiagnosticSourceDeclaration{GoFile:sources[n-1].GoFile}
            owner:=&typedIRArchiveSparseFocusOwner{p,source}
            fresh:=func()*typedIRArchiveSparseFocusIndex{
                return newTypedIRArchiveSparseFocusIndex(&typedIRLoader{c:&Compiler{fs:fs}},map[string]*typedIRArchiveDiagnosticSourcePackage{path:source},map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{path:physical},cached,path,&typedIRArchiveDiagnosticFocusedCalls{})
            }
            index:=fresh()
            got,err:=index.rootFile(owner,decl)
            if n>typedIRArchiveFocusMaxFiles{
                if got!=nil||err==nil||err.Error()!="selected literal sparse source file probe budget exceeded"||index.work.FileProbes!=typedIRArchiveFocusMaxFiles{t.Fatalf("over-budget root file roster admitted %v %v",got,err)}
                return
            }
            if err!=nil||got==nil||got.owner!=owner||got.file!=files[n-1]||got.token!=fs.File(root.Pos())||got.sha!=sources[n-1].SHA256||index.work.FileProbes!=n{t.Fatalf("different exactly-budgeted checked root file %v %v",got,err)}
            if _,err=index.fileProbe(owner,0);err==nil||err.Error()!="selected literal sparse source file probe budget exceeded"{t.Fatal("additional file probe must still refuse",err)}
            // A copied duplicate source row must not become acceptable
            // merely because a previously inspected match is validated.
            copyRows:=append([]typedIRArchiveDiagnosticSourceFile(nil),sources...)
            copyRows[0]=copyRows[n-1]
            duplicate:=*source;duplicate.Sources=copyRows
            index=fresh()
            if got,err=index.rootFile(&typedIRArchiveSparseFocusOwner{p,&duplicate},decl);got!=nil||err==nil||err.Error()!="ambiguous sparse checked root file"{t.Fatalf("duplicate checked root file admitted %v %v",got,err)}
        })
    }
}
