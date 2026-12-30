package compiler

import "testing"

func TestTypedIRStringUnitRepeatConservativeBoundPrivate(t *testing.T){
    const max=int64(1<<63-1)
    for _,row:=range []struct{name string;count int64;known bool;input int64;ok,knownOut bool;output int64}{
        {"negative-empty",-1,true,0,false,false,0},
        {"negative-dynamic",-1,false,0,false,false,0},
        {"zero-dynamic",0,false,0,true,true,0},
        {"one-dynamic",1,false,0,true,false,0},
        {"one-known",1,true,5,true,true,5},
        {"empty-max",max,true,0,true,true,0},
        {"bounded-raw",2049,true,5,true,true,10245},
        {"million-bytes",1000000,true,1,true,true,1000000},
        {"exact-bound",typedIRStringUnitRepeatMaximumOutput/2,true,2,true,true,typedIRStringUnitRepeatMaximumOutput},
        {"outside-bound",typedIRStringUnitRepeatMaximumOutput/2+1,true,2,false,false,0},
        {"signed-overflow",max,true,4,false,false,0},
        {"unknown-multiply",2,false,0,false,false,0},
        {"impossible-length",1,true,-1,false,false,0},
        {"unbound-length",1,false,1,false,false,0},
    }{
        t.Run(row.name,func(t *testing.T){
            got,ok:=typedIRStringUnitRepeatBound(row.count,row.known,row.input)
            if ok!=row.ok||ok&&(got.count!=row.count||got.inputBytes!=row.input||got.knownInput!=row.known||
                got.knownOutput!=row.knownOut||got.outputBytes!=row.output){t.Fatal("different conservative checked unit Repeat bound",got,ok)}
        })
    }
}
