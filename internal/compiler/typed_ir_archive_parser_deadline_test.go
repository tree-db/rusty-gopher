package compiler

import (
	"strings"
	"testing"
	"time"
)

// Deterministic source-level boundary controls. No sleeping, subprocess,
// archive source access or runtime execution is necessary to distinguish
// completed validation from a timely command exit.
func TestTypedIRExpandedArchiveParserCompletionDeadline(t *testing.T) {
	started:=time.Unix(100,0)
	for _,tc:=range []struct{name string; elapsed time.Duration; successful bool; wantError bool; remaining time.Duration}{
		{"early_success",79*time.Second,true,false,time.Second},
		{"at_deadline_success",80*time.Second,true,true,0},
		{"late_success",81*time.Second,true,true,0},
		{"failed_early_attempt",79*time.Second,false,false,time.Second},
		{"failed_late_attempt",81*time.Second,false,false,0},
		{"invalid_elapsed_success",-time.Second,true,true,0},
	}{
		t.Run(tc.name,func(t *testing.T){
			work:=newTypedIRArchiveWorkBudget(24)
			deadline:=started.Add(work.parserRemaining)
			err:=typedIRArchiveCompleteParserAttempt(work,started,deadline,started.Add(tc.elapsed),tc.successful)
			if (err!=nil)!=tc.wantError||err!=nil&&!strings.Contains(err.Error(),"aggregate donor parser time budget")||work.parserRemaining!=tc.remaining{
				t.Fatalf("different expanded parser result/debit: %v remaining=%v",err,work.parserRemaining)
			}
		})
	}
	// A later donor shares the original transaction's spent budget.
	work:=newTypedIRArchiveWorkBudget(32)
	if err:=typedIRArchiveCompleteParserAttempt(work,started,started.Add(work.parserRemaining),started.Add(79*time.Second),true);err!=nil{t.Fatal(err)}
	next:=started.Add(100*time.Second)
	if err:=typedIRArchiveCompleteParserAttempt(work,next,next.Add(work.parserRemaining),next.Add(time.Second),true);err==nil||work.parserRemaining!=0{t.Fatal("later donor exceeded or reset aggregate completion deadline")}
	if err:=typedIRArchiveCompleteParserAttempt(nil,started,started,started.Add(100*time.Second),true);err!=nil{t.Fatal("default parser acquired an expanded completion deadline")}
}
