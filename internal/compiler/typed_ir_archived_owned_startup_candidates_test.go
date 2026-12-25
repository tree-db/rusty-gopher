package compiler

import "testing"

func TestTypedIRArchivedOwnedStartupCandidateProjection(t *testing.T){
    // Pure projection controls, not a fabricated actual source grant.
    const pkg="neutral.example/start"
    const file="main.go"
    const sha="same-captured-source"
    const root="go.source-region/v1:"+pkg+"#main.go:10"
    const sentinelRoot="go.source-region/v1:"+pkg+"#main.go:60"
    const entry="go.func/v1:"+pkg+"#main"
    const hand="go.func/v1:"+pkg+"#hand"
    const bodyless="go.func/v1:"+pkg+"#native"
    const first="go.global/v1:"+pkg+"#first"
    const second="go.global/v1:"+pkg+"#second"
    const sentinel="go.global/v1:"+pkg+"#sentinel"
    report:=&typedIRArchiveDiagnosticCheckedSource{Complete:true,
        Packages:[]typedIRArchiveDiagnosticSourcePackage{{Package:pkg,Status:"source_typechecked",
            Sources:[]typedIRArchiveDiagnosticSourceFile{{GoFile:file,SHA256:sha,Bytes:300}},
            Declarations:[]typedIRArchiveDiagnosticSourceDeclaration{
                {ID:entry,Role:"entry",GoFile:file,GoSHA256:sha,Start:100,End:140},
                {ID:hand,Role:"function",GoFile:file,GoSHA256:sha,Start:150,End:180},
                {ID:bodyless,Role:"bodyless",GoFile:file,GoSHA256:sha,Start:200,End:210},
            }}},
        SourceCalls:&typedIRArchiveDiagnosticSourceCalls{Complete:true,Sites:[]typedIRArchiveDiagnosticSourceCall{
            {Owner:root,Kind:"direct_function",Target:bodyless,GoFile:file,GoSHA256:sha,Start:31,End:35},
            {Owner:root,Kind:"opaque_callable",Package:"unknown",Name:"call",GoFile:file,GoSHA256:sha,Start:45,End:49,ClosureDepth:1},
            {Owner:entry,Kind:"direct_function",Target:hand,GoFile:file,GoSHA256:sha,Start:110,End:120},
            {Owner:hand,Kind:"opaque_callable",Package:"unknown",Name:"hidden",GoFile:file,GoSHA256:sha,Start:160,End:165},
        }},
        SourceReferences:&typedIRArchiveDiagnosticSourceReferences{Complete:true,
            Globals:[]typedIRArchiveDiagnosticGlobalDeclaration{
                {ID:first,Package:pkg,Name:"first",Type:"bool",GoFile:file,GoSHA256:sha,Start:10,End:50},
                {ID:second,Package:pkg,Name:"second",Type:"bool",GoFile:file,GoSHA256:sha,Start:10,End:50},
                {ID:sentinel,Package:pkg,Name:"sentinel",Type:"int",GoFile:file,GoSHA256:sha,Start:60,End:80},
            },
            Sites:[]typedIRArchiveDiagnosticSourceReference{
                {Owner:entry,Kind:"global",Target:sentinel,Access:"read",GoFile:file,GoSHA256:sha,Start:123,End:130},
                {Owner:hand,Kind:"global",Target:first,Access:"address",GoFile:file,GoSHA256:sha,Start:170,End:175},
                {Owner:root,Kind:"global",Target:sentinel,Access:"read",GoFile:file,GoSHA256:sha,Start:44,End:49,ClosureDepth:1},
            },
        },
        StartupRoots:&typedIRArchiveDiagnosticStartupRoots{Complete:true,Entry:entry,VariableInitializers:3,CheckerConstantInitializers:1,
            Packages:[]typedIRArchiveDiagnosticInitPackage{
                {Package:"opaque",Index:0,Status:"opaque_startup_unprobed"},
                {Package:pkg,Index:1,Status:"source_startup_checked",Initializers:[]typedIRArchiveDiagnosticInitRoot{
                    {Index:0,Owner:root,GoFile:file,GoSHA256:sha,Start:30,End:40,LHS:[]typedIRArchiveDiagnosticInitVar{{Name:"first",Type:"bool",GoStart:14,GoEnd:19}}},
                    {Index:1,Owner:root,GoFile:file,GoSHA256:sha,Start:41,End:50,LHS:[]typedIRArchiveDiagnosticInitVar{{Name:"second",Type:"bool",GoStart:21,GoEnd:27}}},
                    {Index:2,Owner:sentinelRoot,GoFile:file,GoSHA256:sha,Start:75,End:80,RHSIsCheckerConstant:true,
                        LHS:[]typedIRArchiveDiagnosticInitVar{{Name:"sentinel",Type:"int",GoStart:64,GoEnd:72}}},
                }},
            },
        },
    }
    got,err:=typedIRArchivedOwnedStartupCandidateCensus(report,[]string{hand})
    if err!=nil{t.Fatal(err)}
    if len(got.Roots)!=3||len(got.OpaqueStartupPackages)!=1||len(got.EntryAll.CutCalls)!=1||len(got.EntryAll.Opaque)!=0||
        len(got.Roots[0].DepthZero.Bodyless)!=1||len(got.Roots[0].All.Opaque)!=0||
        len(got.Roots[1].All.Opaque)!=1||len(got.Roots[1].DepthZero.Opaque)!=0||
        len(got.Roots[2].EntryObserved)!=1||len(got.Roots[2].StartupObserved)!=1||
        got.Roots[0].GlobalAddressCount!=1||got.Roots[0].Category!="lexical_zero_bodyless_source_boundary"||
        got.Roots[1].Category!="nested_syntax_boundary_observed"||got.Roots[2].Category!="entry_syntactic_source_global_observer"{
        t.Fatalf("different actual-source projection controls: %+v",got)
    }
    for _,r:=range got.Roots{if r.Disposition!="retained_original_root_effect_ownership_unproved"{t.Fatal("unexpected startup authority")}}
    if _,err=typedIRArchivedOwnedStartupCandidateCensus(report,[]string{bodyless});err==nil{t.Fatal("bodyless cut must not acquire source authority")}
    if _,err=typedIRArchivedOwnedStartupCandidateCensus(report,[]string{entry});err==nil{t.Fatal("entry cut must not acquire source authority")}
    report.SourceReferences.Complete=false
    if _,err=typedIRArchivedOwnedStartupCandidateCensus(report,nil);err==nil{t.Fatal("partial source reference report must not authorize projection")}
}

func TestTypedIRArchivedOwnedStartupProposedCutSourcePins(t *testing.T){
    op:=typedIROwnedV11AdapterSpec{Owner:"parent",ID:"go.func/v1:neutral.example/start#hand",Function:"hand",
        Mode:"construct_owned_projected",GoFile:"main.go",GoSHA256:"file",DeclarationSHA256:"decl",BodySHA256:"body",ABISHA256:"abi"}
    generated:=op;generated.Function="generated";generated.ID="generated";generated.Mode="generated_method"
    refused:=op;refused.Function="unbound";refused.ID="unbound"
    manifest:=&typedIROwnedV11Manifest{Schema:typedIROwnedV11Schema,SourcePolicy:typedIROwnedV11SourcePolicy,
        Adapters:[]typedIROwnedV11AdapterSpec{op,generated,refused}}
    observation:=typedIROwnedV11OperationObservation{Owner:op.Owner,Function:op.Function,ID:op.ID,
        Status:"checked_source_abi_shape_only",ABISHA256:op.ABISHA256,Source:&typedIRDiagnosticDeclaration{
            ID:op.ID,GoFile:op.GoFile,GoSHA256:op.GoSHA256,DeclarationSHA256:op.DeclarationSHA256,BodySHA256:op.BodySHA256}}
    report:=&typedIROwnedV11AuthorReport{Operations:[]typedIROwnedV11OperationObservation{
        observation,{Owner:generated.Owner,Function:generated.Function,ID:generated.ID,Status:"checked_source_abi_shape_only"},
        {Owner:refused.Owner,Function:refused.Function,ID:refused.ID,Status:"refused"},
    }}
    got,err:=typedIRArchivedOwnedStartupProposedCut(manifest,report)
    if err!=nil||len(got)!=1||got[0]!=op.ID{t.Fatalf("different explicit source-only cut candidate: %v %v",got,err)}
    report.Operations[0].Source.GoSHA256="changed"
    if _,err=typedIRArchivedOwnedStartupProposedCut(manifest,report);err==nil{t.Fatal("changed actual source pin accepted")}
}
