package compiler

import (
    _ "embed"
    "fmt"
    "go/types"
)

//go:embed runtime/go_sync_startup.rs
var typedIRSyncStartupRust []byte

// Initial represented caller contract: the existing independently checked
// WaitGroup owner. Do not admit Mutex, Pool, Once, or any stock importer
// merely because the selected sync initialization source has been pinned.
type typedIRSyncStartup struct {
    stock *preparedTypedIRStock
    caller *typedIRWaitGroupProvider
    due IRPackageID
    sourceSize, runtimeSize int64
}

func typedIRSyncNotifyListSizes() (int64,int64) {
    // These are independent layout representations of the exact pinned
    // sync/runtime2.go and runtime/sema.go definitions. The latter includes
    // the separately pinned non-ranking lock and internal atomic Uint32.
    sizes:=types.SizesFor("gc","amd64")
    if sizes==nil{return -1,-1}
    record:=func(ts ...types.Type)*types.Struct{
        fields:=make([]*types.Var,len(ts))
        for i,t:=range ts{fields[i]=types.NewField(0,nil,fmt.Sprintf("field%d",i),t,false)}
        return types.NewStruct(fields,nil)
    }
    u32,word,ptr:=types.Typ[types.Uint32],types.Typ[types.Uintptr],types.Typ[types.UnsafePointer]
    source:=record(u32,u32,word,ptr,ptr)
    runtimeWait:=record(record(),u32) // noCopy empty record, value uint32
    runtimeMutex:=record(record(),word) // lockRankStruct empty, key uintptr
    runtimePtr:=types.NewPointer(types.Typ[types.Uint8]) // pointee does not affect pointer layout
    runtime:=record(runtimeWait,u32,runtimeMutex,runtimePtr,runtimePtr)
    return sizes.Sizeof(source),sizes.Sizeof(runtime)
}

func prepareTypedIRSyncStartup(s *preparedTypedIRStock)(*typedIRSyncStartup,error){
    if s==nil||s.waitGroup==nil{return nil,nil}
    bad:=func()(*typedIRSyncStartup,error){return nil,fmt.Errorf("unproved represented ordinary sync startup owner")}
    if s.flagBool!=nil{return bad()} // no combined ordinary caller/startup grant
    w,p:=s.waitGroup,s.program
    if p==nil||s.owner==nil||s.profile==nil||s.owner.program!=p||(s.owner.stock!=nil&&s.owner.stock!=s)||w.transaction!=s||
        w.stock==nil||w.source==nil||p.packageIDs[w.stock]!=0||p.archiveSource!=nil||
        p.dependencyCapsuleInput!=nil||p.Entry==0||len(p.TestRoots)!=0||len(p.Packages)!=2||
        p.IntBits!=64||len(p.InitPackages)!=1{return bad()}
    actual,err:=s.owner.actualStockPackage("sync")
    if err!=nil{return nil,err}
    due:=p.packageIDs[w.source]
    if actual!=w.stock||due==0||p.InitPackages[0]!=due||p.SourcePackage(due)==nil||
        p.SourcePackage(due).Type!=w.source{return bad()}
    // The actual existing full checked WaitGroup source/physical proof
    // is the caller authority and is freshly revalidated. Its exact
    // selected-source profile refuses every other sync importer.
    if err=w.revalidate(s);err!=nil{return nil,err}
    if err=typedIRWaitGroupSourceProfile(s.profile,w.source.Path());err!=nil{return nil,err}
    // Runtime wait is a separately pinned internal atomic value, not
    // the public sync/atomic Uint32 or host Rust struct.
    if _,err=typedIRProcessExitPinned(s.profile,typedIRProcessExitSourcePin{
        "internal/runtime/atomic","atomic","types.go","5296242a02223a60f714e9358ea58aae52dbef7a4fdf1f90cd479b86360d0c70",false,
    });err!=nil{return nil,err}
    sourceSize,runtimeSize:=typedIRSyncNotifyListSizes()
    if sourceSize!=32||runtimeSize!=32{return bad()}
    return &typedIRSyncStartup{stock:s,caller:w,due:due,sourceSize:sourceSize,runtimeSize:runtimeSize},nil
}

func(r *typedIRSyncStartup) revalidate()error{
    if r==nil||r.stock==nil||r.stock.waitGroup!=r.caller{return fmt.Errorf("different actual sync startup caller")}
    now,err:=prepareTypedIRSyncStartup(r.stock)
    if err!=nil{return err}
    if now==nil||*now!=*r{return fmt.Errorf("different actual prepared sync startup action")}
    return nil
}
func(r *typedIRSyncStartup) startupOwner(p *IRProgram,q *typedIRInterfacePlanner)(*types.Package,error){
    if r==nil||r.stock==nil||r.caller==nil||!r.stock.matches(p,q){return nil,fmt.Errorf("different actual sync startup owner")}
    if err:=r.revalidate();err!=nil{return nil,err}
    return r.caller.stock,nil
}
func(r *typedIRSyncStartup) dueFor(id IRPackageID)bool{return r!=nil&&id!=0&&id==r.due}
func(r *typedIRSyncStartup) startupCode(e irRustEmitter)(string,error){
    if _,err:=r.startupOwner(e.p,e.interfaces);err!=nil{return "",err}
    return fmt.Sprintf("    crate::go_sync_startup::ordinary_sync_startup().start(%d, %d).expect(\"invalid checked sync startup\");\n",r.sourceSize,r.runtimeSize),nil
}
