package compiler

// Source and existing-process-owner receipt for the restricted writable
// inherited stream flag profile. This is NOT a general File/Writer,
// formatter, allocator, panic, or process startup receipt. In particular,
// closed-pipe EPIPE/SIGPIPE parity is outside the explicit writable
// stdout/stderr contract. The caller must still own the bounded flag
// runtime, actual sentinel/Usage startup and exact output/exit continuation.
import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "reflect"
    "sort"
    "strconv"
    "strings"
)

type typedIRFlagWritableEffects struct {
    plan *typedIRFlagBoolSourcePlan
    generic *flagCommandSourcePlan
    streams *typedIRProcessStreams // separately authenticated nonescaping user inherited stream role, if any
    logContact *typedIRFlagLogSelectedStderrContact // one actual selected logger constructor contact only
    stderr *types.Var
    fmtPkg,errorsPkg,ioPkg *types.Package
    flagInventory *typedIRStockInventoryReceipt
    streamCensus string
}

type typedIRFlagEffectCall struct{
    line int
    caller,pkg,callee string
    arity int
}

// The independently pinned original body is authoritative, including
// the non-selected alternatives (duplicate registration, arbitrary
// Flag.Value callbacks, non-bool values, custom Usage and output).
// This table is a typed source-object join, not a name-only grant.
var typedIRFlagEffectCalls=[]typedIRFlagEffectCall{
    {101,"","errors","New",1},
    {105,"","errors","New",1},
    {109,"","errors","New",1},
    {311,"newTextValue","fmt","Sprintf",3},
    {516,"set","fmt","Sprintf",3},
    {611,"PrintDefaults","fmt","Fprintf",3},
    {635,"PrintDefaults","fmt","Fprintf",3},
    {637,"PrintDefaults","fmt","Fprintf",3},
    {640,"PrintDefaults","fmt","Fprint",3},
    {646,"PrintDefaults","fmt","Fprintln",1},
    {648,"PrintDefaults","fmt","Fprintln",2},
    {686,"defaultUsage","fmt","Fprintf",2},
    {688,"defaultUsage","fmt","Fprintf",3},
    {707,"","fmt","Fprintf",3},
    {1031,"Var","fmt","Sprintf",3},
    {1051,"sprintf","fmt","Sprintf",2},
    {1052,"sprintf","fmt","Fprintln",2},
    {1061,"failf","errors","New",1},
    {1169,"Parse","os","Exit",1},
    {1171,"Parse","os","Exit",1},
}

func typedIRFlagWritableStockCensus(p *IRProgram) (string,error){
 return typedIRFlagWritableStockCensusWithLog(p,nil)
}
func typedIRFlagWritableStockCensusWithLog(p *IRProgram,contact *typedIRFlagLogSelectedStderrContact) (string,error){
    bad:=func(path string)(string,error){return "",fmt.Errorf("unproved actual selected flag stderr stock observation %s",path)}
    profile:=p.StockProfile
    if contact!=nil{
        current,e:=prepareTypedIRFlagLogSelectedStderrContact(contact.generic,contact.streams)
        if e!=nil||current==nil||contact.generic.p!=p||!contact.same(current){return bad("different actual selected logger stderr contact")}
    }
    // Same complete physical inventory envelope as ordinary process Args
    // and Exit; no synthetic alternate checker or stock package waiver.
    paths:=[]string{}
    for path,meta:=range profile.packages{
        if !meta.Standard||!meta.Goroot{return bad(path)}
        if path!="unsafe"{paths=append(paths,path)}
    }
    sort.Strings(paths)
    hash:=sha256.New()
    foundFlag,foundOS,foundLog:=false,false,false
    for _,path:=range paths{
        meta:=profile.packages[path]
        actual,err:=typedIRPrivateInitActualStockMetadata(profile,path,meta.Name)
        if err!=nil{return "",err}
        for _,name:=range append(append([]string{},actual.GoFiles...),actual.SFiles...){
            raw,err:=typedIRProcessExitReadFile(actual.Dir,name)
            if err!=nil{return "",err}
            member:=path+"/"+name
            switch member{
            case "flag/flag.go":
                if foundFlag||externalSHA(raw)!=typedIRFlagBoolStockDigest{return bad(member)}
                foundFlag=true
            case "log/log.go":
                if contact!=nil{
                    if foundLog||externalSHA(raw)!="57ac96bed54d29c3ed472f6af3001a6258021d123363068d3630875b7704ecf0"{return bad(member)}
                    foundLog=true
                }
            case "os/file.go":
                if foundOS||externalSHA(raw)!="85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"{return bad(member)}
                foundOS=true
            }
            if strings.HasSuffix(name,".go"){
                f,err:=parser.ParseFile(token.NewFileSet(),name,raw,parser.ParseComments|parser.SkipObjectResolution)
                if err!=nil{return "",err}
                aliases:=map[string]bool{}
                for _,spec:=range f.Imports{
                    dep,err:=strconv.Unquote(spec.Path.Value)
                    if err!=nil{return "",err}
                    if dep!="os"{continue}
                    alias:="os"
                    if spec.Name!=nil{alias=spec.Name.Name}
                    if alias=="."||alias=="_"{return bad(member)}
                    aliases[alias]=true
                }
                invalid:=false
                count:=0
                ast.Inspect(f,func(n ast.Node)bool{
                    if invalid{return false}
                    if path=="os"{
                        if id,ok:=n.(*ast.Ident);ok&&id.Name=="Stderr"{
                            // Only the exact pinned declaration and its
                            // syscall.Stderr initializer contact.
                            if member!="os/file.go"{invalid=true}else{count++}
                        }
                    }
                    if sel,ok:=n.(*ast.SelectorExpr);ok&&sel.Sel.Name=="Stderr"{
                        if id,ok:=sel.X.(*ast.Ident);ok&&aliases[id.Name]{
                            // Exact checked canonical Output return below.
                            if member=="flag/flag.go"{count++}else if member=="log/log.go"&&contact!=nil&&int(sel.Pos()-f.Pos())==contact.start&&int(sel.End()-f.Pos())==contact.end{count++}else{invalid=true}
                        }
                    }
                    return !invalid
                })
                for _,group:=range f.Comments{for _,comment:=range group.List{
                    if strings.HasPrefix(comment.Text,"//go:linkname")&&strings.Contains(comment.Text,"os.Stderr"){invalid=true}
                }}
                if invalid||member=="flag/flag.go"&&count!=1||member=="os/file.go"&&count!=2||member=="log/log.go"&&contact!=nil&&count!=1{return bad(member)}
            }else if strings.Contains(string(raw),"os.Stderr")||strings.Contains(string(raw),"os·Stderr"){return bad(member)}
            fmt.Fprintf(hash,"%s\x00%x\n",member,sha256.Sum256(raw))
        }
    }
    if !foundFlag||!foundOS||contact!=nil&&!foundLog{return bad("missing exact flag/os or paired logger source")}
    return fmt.Sprintf("%x",hash.Sum(nil)),nil
}

func prepareTypedIRFlagWritableEffects(plan *typedIRFlagBoolSourcePlan)(*typedIRFlagWritableEffects,error){
    if plan==nil{return nil,fmt.Errorf("unproved ordinary flag writable effects: missing actual flag source/IR nomination")}
    if err:=plan.revalidate();err!=nil{return nil,err}
    r,err:=prepareTypedIRFlagWritableEffectsSource(plan.p,plan.canonical,plan.os,plan.console,plan.stock.inventory,nil)
    if err!=nil{return nil,err}
    r.plan=plan
    return r,nil
}

func prepareTypedIRFlagGenericWritableEffects(g *flagCommandSourcePlan,streams *typedIRProcessStreams)(*typedIRFlagWritableEffects,error){
    if g==nil{return nil,fmt.Errorf("missing actual generic flag source/IR nomination")}
    if err:=g.revalidate();err!=nil{return nil,err}
    if streams!=nil&&(g.usage==nil||streams.b!=g.b){return nil,fmt.Errorf("different actual generic Usage writable stream role")}
    contact,err:=prepareTypedIRFlagLogSelectedStderrContact(g,streams);if err!=nil{return nil,err}
    r,err:=prepareTypedIRFlagWritableEffectsSourceWithLog(g.p,g.canonical,g.os,g.console,g.stock.inventory,streams,contact)
    if err!=nil{return nil,err}
    r.generic=g
    return r,nil
}

// One actual selected writable effect source proof for the two
// independently authenticated source nomination variants.
func prepareTypedIRFlagWritableEffectsSource(p *IRProgram,flagPkg,osPkg,console *types.Package,stock *typedIRStockInventoryReceipt,streams *typedIRProcessStreams)(*typedIRFlagWritableEffects,error){
 return prepareTypedIRFlagWritableEffectsSourceWithLog(p,flagPkg,osPkg,console,stock,streams,nil)
}
func prepareTypedIRFlagWritableEffectsSourceWithLog(p *IRProgram,flagPkg,osPkg,console *types.Package,stock *typedIRStockInventoryReceipt,streams *typedIRProcessStreams,contact *typedIRFlagLogSelectedStderrContact)(*typedIRFlagWritableEffects,error){
    bad:=func(detail string)(*typedIRFlagWritableEffects,error){return nil,fmt.Errorf("unproved ordinary flag writable effects: %s",detail)}
    if p==nil||flagPkg==nil||osPkg==nil||console==nil||stock==nil{return bad("missing actual selected effect source owner")}
    for path,want:=range map[string]*types.Package{"flag":flagPkg,"os":osPkg,"fmt":console}{
        canon,err:=typedIRFlagBoundaryCanonicalStock(p,path)
        if err!=nil||canon!=want{return bad("different canonical "+path+" owner")}
    }
    ep,err:=typedIRFlagBoundaryCanonicalStock(p,"errors");if err!=nil{return nil,err}
    ioPkg,err:=typedIRFlagBoundaryCanonicalStock(p,"io");if err!=nil{return nil,err}
    std,_:=osPkg.Scope().Lookup("Stderr").(*types.Var)
    file,_:=osPkg.Scope().Lookup("File").(*types.TypeName)
    writer,_:=ioPkg.Scope().Lookup("Writer").(*types.TypeName)
    if std==nil||file==nil||writer==nil||std.Pkg()!=osPkg||file.Pkg()!=osPkg||writer.Pkg()!=ioPkg||
        !types.Identical(std.Type(),types.NewPointer(file.Type())){return bad("canonical *os.File stderr identity")}
    wi,ok:=writer.Type().Underlying().(*types.Interface)
    if !ok||!types.Implements(std.Type(),wi){return bad("canonical io.Writer membership")}
    // Legacy/private-only profiles permit no user stderr use. A
    // separately prepared inherited-stream plan may own only its exact
    // original, nonescaping direct discarded Fprintf source identifier.
    // The mutable handle itself never becomes general writer authority.
    allowed:=map[*ast.Ident]*Package{}
    if streams!=nil{
        if streams.self!=streams||streams.q==nil||streams.q.program!=p||streams.q.processStreams!=streams||
            streams.b==nil||streams.b.Program!=p||streams.os!=osPkg||streams.fmt!=console||len(streams.sites)==0{return bad("different actual inherited writable stream role")}
        if err:=streams.revalidateGeometry();err!=nil{return nil,err}
        for _,site:=range streams.sites{
            if site.source.variable!=std{continue}
            src:=site.source.source
            if src==nil||src.Type==nil||src.Info==nil||site.source.stream==nil||site.format==nil||
                src.Info.Uses[site.source.stream.Sel]!=std||!streams.allowed[site.source.stream.Sel]||
                allowed[site.source.stream.Sel]!=nil{return bad("different actual independently admitted stderr occurrence")}
            allowed[site.source.stream.Sel]=src
        }
    }
    seenStreamRoles:=map[*ast.Ident]bool{}
    for _,row:=range p.Packages[1:]{
        src:=row.Source
        if src==nil||src.Type==nil||src.Info==nil||p.SourcePackage(row.ID)!=src||len(row.Files)!=len(src.Files){return bad("missing actual local source owner")}
        for id,obj:=range src.Info.Uses{
            if obj!=std{continue}
            if id==nil||allowed[id]!=src||seenStreamRoles[id]{return bad("additional actual source stderr observer")}
            seenStreamRoles[id]=true
        }
    }
    if len(seenStreamRoles)!=len(allowed){return bad("different actual complete independently admitted stderr roster")}
    spec:=typedIRStockInventorySpec{path:"flag",name:"flag",selected:[]string{"flag.go"},sources:map[string]string{"flag.go":typedIRFlagBoolStockDigest}}
    inv,err:=authenticateTypedIRStockInventory(p.StockProfile,spec)
    if err!=nil{return nil,err}
    if !inv.same(stock){return bad("different actual flag stock inventory")}
    fs,files,err:=typedIRPrivateInitParseSelected(p.StockProfile,spec,inv)
    if err!=nil{return nil,err}
    if len(files)!=1{return bad("different selected flag source member")}
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},Implicits:map[ast.Node]types.Object{}}
    config:=types.Config{Importer:p.Compiler.ext,GoVersion:p.StockProfile.GoVersion,Sizes:p.GoSizes}
    checked,err:=config.Check("flag",fs,files,info)
    if err!=nil{return nil,err}
    if checked==nil||!checked.Complete()||checked==flagPkg{return bad("missing independent stock source checker")}
    importOwners:=map[string]*types.Package{"fmt":console,"errors":ep,"os":osPkg,"io":ioPkg}
    parents:=parentNodes(files[0])
    var seen []typedIRFlagEffectCall
    var stderrUses,usageCalls,failCalls,outputCalls int
    var invalid bool
    ast.Inspect(files[0],func(node ast.Node)bool{
        if invalid{return false}
        sel,ok:=node.(*ast.SelectorExpr);if !ok{return true}
        obj:=info.Uses[sel.Sel]
        if obj==nil{return true}
        var enclosing *ast.FuncDecl
        for x:=ast.Node(sel);x!=nil;x=parents[x]{
            if fn,ok:=x.(*ast.FuncDecl);ok{enclosing=fn;break}
        }
        caller:=""
        if enclosing!=nil{caller=enclosing.Name.Name}
        if obj==std{
            call,ok:=parents[sel].(*ast.ReturnStmt)
            if !ok||len(call.Results)!=1||caller!="Output"||enclosing.Recv==nil||fs.Position(sel.Pos()).Line!=433||info.Selections[sel]!=nil{
                invalid=true;return false
            }
            id,ok:=sel.X.(*ast.Ident);if !ok{invalid=true;return false}
            pn,ok:=info.Uses[id].(*types.PkgName)
            if !ok||pn.Imported()!=osPkg{invalid=true;return false}
            stderrUses++;return true
        }
        fn,ok:=obj.(*types.Func);if !ok||fn.Pkg()==nil{return true}
        if fn.Pkg()==checked{
            switch fn.Name(){
            case "usage","failf","Output":
                if s:=info.Selections[sel];s==nil||s.Obj()!=fn{return true}
                call,ok:=parents[sel].(*ast.CallExpr)
                if !ok||call.Fun!=sel{invalid=true;return false}
                switch fn.Name(){case "usage":usageCalls++;case "failf":failCalls++;case "Output":outputCalls++}
            }
            return true
        }
        path:=fn.Pkg().Path()
        target:=path=="fmt"&&(fn.Name()=="Fprint"||fn.Name()=="Fprintf"||fn.Name()=="Fprintln"||fn.Name()=="Sprintf")||
            path=="errors"&&fn.Name()=="New"||path=="os"&&fn.Name()=="Exit"
        if !target{return true}
        canon:=importOwners[path]
        id,ok:=sel.X.(*ast.Ident);if !ok{invalid=true;return false}
        pn,ok:=info.Uses[id].(*types.PkgName)
        call,called:=parents[sel].(*ast.CallExpr)
        if canon==nil||canon!=fn.Pkg()||canon.Scope().Lookup(fn.Name())!=fn||!ok||pn.Imported()!=canon||
            info.Selections[sel]!=nil||!called||call.Fun!=sel{
            invalid=true;return false
        }
        seen=append(seen,typedIRFlagEffectCall{fs.Position(sel.Pos()).Line,caller,path,fn.Name(),len(call.Args)})
        return true
    })
    if invalid||stderrUses!=1||usageCalls!=2||failCalls!=6||outputCalls!=7||!reflect.DeepEqual(seen,typedIRFlagEffectCalls){
        return bad("different canonical typed formatter/error/Usage/source-call roster")
    }
    // Pin the previous established process exit hook/source envelope
    // independently of the new flag-owned runtime callback. No selected
    // new output descriptor, user callback, closed pipe or allocation
    // observer is admitted by this receipt.
    census,err:=typedIRFlagWritableStockCensusWithLog(p,contact)
    if err!=nil{return nil,err}
    return &typedIRFlagWritableEffects{stderr:std,fmtPkg:console,errorsPkg:ep,ioPkg:ioPkg,flagInventory:inv,streamCensus:census,streams:streams,logContact:contact},nil
}

func(r *typedIRFlagWritableEffects) revalidate(plan *typedIRFlagBoolSourcePlan)error{
    if r==nil||r.generic!=nil||r.streams!=nil||r.logContact!=nil||r.plan!=plan{return fmt.Errorf("different actual flag writable effect nomination")}
    n,err:=prepareTypedIRFlagWritableEffects(plan)
    if err!=nil{return err}
    if n.stderr!=r.stderr||n.fmtPkg!=r.fmtPkg||n.errorsPkg!=r.errorsPkg||n.ioPkg!=r.ioPkg||
        !n.flagInventory.same(r.flagInventory)||n.streamCensus!=r.streamCensus{return fmt.Errorf("different actual flag writable effect source receipt")}
    return nil
}

func(r *typedIRFlagWritableEffects) revalidateFinal(s *preparedTypedIRStock,plan *typedIRFlagBoolSourcePlan)error{
    if err:=r.revalidate(plan);err!=nil{return err}
    if s==nil||!s.matches(plan.p,s.owner)||s.bindings!=plan.b||s.flagBool==nil||s.flagBool.plan!=plan||s.flagBool.effects!=r||
        s.processExit==nil||!s.processExit.exit||s.processExit.transaction!=s||s.processExit.os!=plan.os||s.processExit.console!=plan.console||
        s.processExit.args==nil||s.processExit.args.flagObserver!=s.flagBool||s.processExit.args.variable!=plan.stock.osArgs||
        !s.owner.ownsStandardImport(plan.p.SourcePackage(plan.entry.Package).Type,plan.console){
        return fmt.Errorf("missing independent existing flag writable-stream / process-exit owner")
    }
    proof,err:=authenticateTypedIRProcessExitSource(s.profile)
    if err!=nil||proof!=s.processExit.sourceProof{return fmt.Errorf("different actual flag process-exit source/hook proof")}
    return nil
}

func(r *typedIRFlagWritableEffects) revalidateGeneric(g *flagCommandSourcePlan)error{
    if r==nil||r.plan!=nil||r.generic!=g{return fmt.Errorf("different actual generic flag writable effect nomination")}
    n,err:=prepareTypedIRFlagGenericWritableEffects(g,r.streams)
    if err!=nil{return err}
    if n.generic!=g||n.streams!=r.streams||!n.logContact.same(r.logContact)||n.stderr!=r.stderr||n.fmtPkg!=r.fmtPkg||n.errorsPkg!=r.errorsPkg||n.ioPkg!=r.ioPkg||
        !n.flagInventory.same(r.flagInventory)||n.streamCensus!=r.streamCensus{return fmt.Errorf("different actual generic flag writable effect source receipt")}
    return nil
}

// The same selected Parse ExitOnError source/effect proof applies,
// without forging a user os.Exit operation. Only the exact private
// backing and actual independently admitted formatter can be consumed.
func(r *typedIRFlagWritableEffects) revalidateFinalGeneric(s *preparedTypedIRStock,g *flagCommandSourcePlan)error{
    if err:=r.revalidateGeneric(g);err!=nil{return err}
    if s==nil||!s.matches(g.p,s.owner)||s.bindings!=g.b||s.flagBool==nil||s.flagBool.plan!=nil||s.flagBool.generic!=g||s.flagBool.effects!=r||
        s.processExit==nil||s.processExit.exit!=typedIRFlagLogPairedExit(s,g)||s.processExit.internalFlag!=g||
        s.processExit.transaction!=s||s.processExit.os!=g.os||s.processExit.console!=g.console||
        s.processExit.args==nil||s.processExit.args.flagObserver!=s.flagBool||s.processExit.args.internalFlag!=g||
        s.processExit.args.variable!=g.stock.osArgs||g.source==nil||!s.owner.ownsStandardImport(g.source.Type,g.console){
        return fmt.Errorf("missing exact private generic flag writable process/Args owner")
    }
    role,err:=typedIRFlagGenericDirectStreamRole(s,g);if err!=nil{return err};if role!=s.processExit.streams||role!=r.streams{return fmt.Errorf("different actual generic flag writable stream role")}
    proof,err:=authenticateTypedIRProcessExitSource(s.profile)
    if err!=nil||proof!=s.processExit.sourceProof{return fmt.Errorf("different actual generic flag private process-exit effect proof")}
    return nil
}
