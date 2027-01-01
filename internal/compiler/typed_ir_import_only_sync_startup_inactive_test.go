package compiler

import (
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// A represented ordinary sync startup action adds neither a provider
// nor an initialization effect to the fixed dependency capsule.
func TestTypedIRImportOnlyRepresentedSyncStartupMustBeInactive(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    s:=&preparedTypedIRStock{program:p,owner:q}
    q.stock=s
    rows,err:=typedIRImportOnlyKnownProviders(p,q)
    if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||
        rows[1].role!="stock"||rows[1].owner!=s{
        t.Fatalf("different fixed capsule inactive sync startup action census: %v %v",rows,err)
    }
    s.syncStartup=&typedIRSyncStartup{}
    if rows,err=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||
        !strings.Contains(err.Error(),"represented sync startup action is outside dependency capsule scope"){
        t.Fatalf("active ordinary sync startup action was not refused: %v %v",rows,err)
    }
    s.syncStartup=nil
    if rows,err=typedIRImportOnlyKnownProviders(p,q);err!=nil||len(rows)!=2||
        rows[0].role!="interface"||rows[0].owner!=q||rows[1].role!="stock"||rows[1].owner!=s{
        t.Fatalf("different restored fixed capsule census: %v %v",rows,err)
    }
}

func TestTypedIRStockRepresentedSyncFlagStartupDisjoint(t *testing.T) {
    iter:=&typedIRIterStartup{}
    flag:=&typedIRFlagBoolProvider{}
    sync:=&typedIRSyncStartup{}
    stock:=&preparedTypedIRStock{iterStartup:iter,flagBool:flag}
    actions:=stock.initializationActions()
    if len(actions)!=1||actions[0]!=iter||stock.checkIndependentSyncFlagStartup()!=nil{
        t.Fatal("different pre-registration iter action order")
    }
    flag.ready=true
    actions=stock.initializationActions()
    if len(actions)!=2||actions[0]!=iter||actions[1]!=flag||stock.checkIndependentSyncFlagStartup()!=nil{
        t.Fatal("different existing final iter/flag owner order")
    }
    stock.flagBool=nil;stock.syncStartup=sync
    actions=stock.initializationActions()
    if len(actions)!=2||actions[0]!=iter||actions[1]!=sync||stock.checkIndependentSyncFlagStartup()!=nil{
        t.Fatal("different independent iter/sync owner order")
    }
    stock.flagBool=flag
    if err:=stock.checkIndependentSyncFlagStartup();err==nil{
        t.Fatal("copied combined startup profile acquired authority")
    }
    stock.waitGroup=&typedIRWaitGroupProvider{}
    if owner,err:=prepareTypedIRSyncStartup(stock);owner!=nil||err==nil{
        t.Fatal("combined caller passed the represented sync startup recheck")
    }
    stock.flagBool=nil;stock.waitGroup=nil
    if stock.checkIndependentSyncFlagStartup()!=nil{t.Fatal("independent startup profile not restored")}
}

// The source is a valid Go program, but a simultaneous additional flag
// importer is deliberately not admitted by the sole sync owner profile.
// The existing flag provider's independent iter-before-flag receipt is
// not authority to waive the extra selected sync importer effects.
func TestTypedIRRepresentedSyncFlagMixedSourceRemainsHeld(t *testing.T){
    t.Setenv("CGO_ENABLED","0")
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
    const importAnchor="import \"sync\""
    const mainAnchor="func main(){\n"
    if strings.Count(typedIRLocalWaitGroupFreshSource,importAnchor)!=1||strings.Count(typedIRLocalWaitGroupFreshSource,mainAnchor)!=1{t.Fatal("missing exact mixed source adverse anchors")}
    src:=strings.Replace(typedIRLocalWaitGroupFreshSource,importAnchor,"import (\n \"sync\"\n \"flag\"\n)",1)
    src=strings.Replace(src,mainAnchor,"func main(){\n flag.Bool(\"extra\",false,\"extra\")\n flag.Parse()\n",1)
    dir:=t.TempDir()
    for name,body:=range map[string]string{"go.mod":"module example.test/held-sync-flag\n\ngo 1.26.0\n","main.go":src}{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Logf("actual earlier mixed source refusal: %v",err);return}
    if p==nil{t.Fatal("missing actual mixed source program")}
    f:=p.Function(p.Entry)
    if f==nil||p.SourcePackage(f.Package)==nil||p.SourcePackage(f.Package).Type==nil{t.Fatal("missing actual mixed source owner")}
    if err=typedIRWaitGroupSourceProfile(p.StockProfile,p.SourcePackage(f.Package).Type.Path());err==nil||
       !strings.Contains(err.Error(),"unproved selected sync startup observer:"){
        t.Fatalf("different actual extra stock sync importer refusal: %v",err)
    }
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err==nil&&q!=nil{err=emitTypedIR(p,q)}
    if err==nil{t.Fatal("combined actual flag and sync source unexpectedly emitted")}
}
