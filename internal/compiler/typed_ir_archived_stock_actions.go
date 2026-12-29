package compiler

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// A concrete stock action is identified by its already authenticated
// canonical owner. dueFor is a dependency/consumer constraint, not a
// schedule proxy: an independent generated initializer may lie between
// that stock package's actual native node and its first dueFor owner.
type typedIRArchivedActionBinding struct{
	owner string
	due []IRPackageID
}
type typedIRArchivedActionStep struct{
	Kind,Owner string
	NativeIndex int
	Source IRPackageID
	ActionIndex int
}

func typedIRArchivedProjectActions(order []string,sources map[string]IRPackageID,actions []typedIRArchivedActionBinding)([]typedIRArchivedActionStep,error){
	ranks:=map[string]int{}
	for i,path:=range order{
		if path==""{return nil,fmt.Errorf("missing actual archived startup node")}
		if _,exists:=ranks[path];exists{return nil,fmt.Errorf("duplicate actual archived startup node: %s",path)}
		ranks[path]=i
	}
	ownerByID:=map[IRPackageID]string{}
	for path,id:=range sources{
		if _,exists:=ranks[path];!exists||id==0||ownerByID[id]!=""{
			return nil,fmt.Errorf("different actual archived startup source node: %s",path)
		}
		ownerByID[id]=path
	}
	actionByOwner:=map[string]int{}
	for j,action:=range actions{
		rank,exists:=ranks[action.owner]
		if !exists||sources[action.owner]!=0||len(action.due)==0{
			return nil,fmt.Errorf("unbound actual archived stock startup action: %s",action.owner)
		}
		if _,exists:=actionByOwner[action.owner];exists{return nil,fmt.Errorf("duplicate actual archived stock startup action: %s",action.owner)}
		actionByOwner[action.owner]=j
		seen:=map[IRPackageID]bool{}
		for _,id:=range action.due{
			path:=ownerByID[id]
			if path==""||seen[id]||ranks[path]<=rank{
				return nil,fmt.Errorf("different actual archived stock action consumer order: %s -> %s",action.owner,path)
			}
			seen[id]=true
		}
	}
	out:=make([]typedIRArchivedActionStep,0,len(sources)+len(actions))
	for i,path:=range order{
		if id:=sources[path];id!=0{
			out=append(out,typedIRArchivedActionStep{"source",path,i,id,-1})
		}
		if j,exists:=actionByOwner[path];exists{
			out=append(out,typedIRArchivedActionStep{"stock-action",path,i,0,j})
		}
	}
	if len(out)!=len(sources)+len(actions){return nil,fmt.Errorf("incomplete actual archived source/action startup projection")}
	return out,nil
}

func(s *typedIROrdinaryArchivedSource) preparedStockActionProjection(p *IRProgram,q *typedIRInterfacePlanner,actions []typedIRStockStartupAction)([]string,[]typedIRArchivedActionStep,error){
	if s==nil||p==nil||q==nil||p.archiveSource!=s||s.graph==nil||
		s.graph.runtimeRoots==nil||q.stock==nil||!q.stock.matches(p,q){
		return nil,nil,fmt.Errorf("missing actual archived stock action plan")
	}
	expectedActions:=q.stock.initializationActions()
	if len(actions)!=len(expectedActions){return nil,nil,fmt.Errorf("different prepared archived stock action set")}
	// Recompute from the same authenticated selected rows. Neither the
	// provider's due list nor an arbitrary source path determines order.
	order,err:=s.startupOrder()
	if err!=nil||!slices.Equal(order,s.graph.runtimeRoots.EffectiveOrder){return nil,nil,fmt.Errorf("different actual native archived stock action order")}
	sources:=map[string]IRPackageID{}
	for _,pkg:=range p.Packages[1:]{
		if pkg.ID==0||pkg.Source==nil||pkg.Source.Type==nil||p.packageIDs[pkg.Source.Type]!=pkg.ID||
			pkg.Source.Type.Path()!=pkg.Path||sources[pkg.Path]!=0{
			return nil,nil,fmt.Errorf("different actual archived stock action source owner")
		}
		sources[pkg.Path]=pkg.ID
	}
	selected:=map[string]typedIRSelectedListPackage{}
	for _,row:=range s.rows{selected[row.ImportPath]=row}
	var bindings []typedIRArchivedActionBinding
	for j,action:=range actions{
		actual,expected:=reflect.ValueOf(action),reflect.ValueOf(expectedActions[j])
		if !actual.IsValid()||!expected.IsValid()||actual.Kind()!=reflect.Pointer||
			expected.Kind()!=reflect.Pointer||actual.IsNil()||expected.IsNil()||
			actual.Type()!=expected.Type()||actual.Pointer()!=expected.Pointer(){
			return nil,nil,fmt.Errorf("different exact prepared archived stock action")
		}
		owner,err:=action.startupOwner(p,q)
		if err!=nil{return nil,nil,err}
		if owner==nil||!owner.Complete()||p.packageIDs[owner]!=0||!p.StockPaths[owner.Path()]||!typedIRArchivedStockActionOwner(owner.Path()){
			return nil,nil,fmt.Errorf("missing actual canonical archived stock action owner")
		}
		row:=selected[owner.Path()]
		stock:=q.stock.profile.packages[owner.Path()]
		if row.ImportPath!=owner.Path()||row.Name!=owner.Name()||!row.Standard||!row.Goroot||
			!row.DepOnly||row.ForTest!=""||!reflect.DeepEqual(row.GoPackage,stock){
			return nil,nil,fmt.Errorf("different actual selected archived stock action owner: %s",owner.Path())
		}
		binding:=typedIRArchivedActionBinding{owner:owner.Path()}
		for _,id:=range p.InitPackages{
			if action.dueFor(id){binding.due=append(binding.due,id)}
		}
		bindings=append(bindings,binding)
	}
	steps,err:=typedIRArchivedProjectActions(order,sources,bindings)
	if err!=nil{return nil,nil,err}
	var sourceProjection []IRPackageID
	for _,step:=range steps{if step.Kind=="source"{sourceProjection=append(sourceProjection,step.Source)}}
	if !slices.Equal(sourceProjection,p.InitPackages){return nil,nil,fmt.Errorf("different actual source projection of archived stock action plan")}
	return order,steps,nil
}

// Local to one actual emitter invocation. Never attach a mutable trace
// to the shared archive source snapshot or a diagnostic scratch owner.
type typedIRArchivedStartupTraceRow struct{
	typedIRArchivedActionStep
	Start,End int
	SHA256 string
}
type typedIRArchivedStartupCapture struct{
	program *IRProgram
	planner *typedIRInterfacePlanner
	order []string
	start,end int
	rows []typedIRArchivedStartupTraceRow
}

func (s *typedIROrdinaryArchivedSource) matchesEntry(p *IRProgram) bool {
	if s.unit != nil {
		return p.Entry == 0 && len(p.TestRoots) != 0
	}
	return p.Entry != 0 && len(p.TestRoots) == 0
}

func(e irRustEmitter) writeArchivedStockActionInitializers(root *strings.Builder,actions []typedIRStockStartupAction,capture *typedIRArchivedStartupCapture)error{
	if e.p==nil||e.p.archiveSource==nil||root==nil||capture==nil||capture.program!=nil||
		!e.p.archiveSource.matchesEntry(e.p){
		return fmt.Errorf("different actual archived stock action emission capture")
	}
	order,steps,err:=e.p.archiveSource.preparedStockActionProjection(e.p,e.interfaces,actions)
	if err!=nil{return err}
	capture.program,capture.planner,capture.order=e.p,e.interfaces,order
	capture.start=root.Len()
	for _,step:=range steps{
		start:=root.Len()
		switch step.Kind{
		case "source":
			if err:=e.writeSourcePackageInitializer(root,step.Source);err!=nil{return err}
		case "stock-action":
			if step.ActionIndex<0||step.ActionIndex>=len(actions){return fmt.Errorf("missing actual archived stock action index")}
			code,err:=actions[step.ActionIndex].startupCode(e)
			if err!=nil{return err}
			if strings.TrimSpace(code)==""||!strings.HasSuffix(code,"\n"){return fmt.Errorf("malformed prepared archived stock initialization statement")}
			root.WriteString(code)
		default:return fmt.Errorf("unknown actual archived startup emission step")
		}
		end:=root.Len()
		capture.rows=append(capture.rows,typedIRArchivedStartupTraceRow{step,start,end,externalSHA([]byte(root.String()[start:end]))})
	}
	capture.end=root.Len()
	return nil
}

func(c *typedIRArchivedStartupCapture) appendReceipt(e irRustEmitter,rootPath string,out map[string][]byte)error{
	if c==nil||c.program!=e.p||c.planner!=e.interfaces||e.p.archiveSource==nil||out==nil||
		!e.p.archiveSource.matchesEntry(e.p)||
		(e.p.archiveSource.unit==nil && rootPath!="src/main.rs")||
		(e.p.archiveSource.unit!=nil && rootPath!="src/go_test_main.rs"){
		return fmt.Errorf("different actual archived startup physical receipt")
	}
	order,steps,err:=e.p.archiveSource.preparedStockActionProjection(e.p,e.interfaces,e.interfaces.stock.initializationActions())
	if err!=nil||!slices.Equal(order,c.order)||len(steps)!=len(c.rows){
		return fmt.Errorf("different final archived startup action plan")
	}
	root,ok:=out[rootPath]
	if !ok||c.start<0||c.end<c.start||c.end>len(root){return fmt.Errorf("missing actual archived startup Rust root")}
	at:=c.start
	for j,row:=range c.rows{
		if row.typedIRArchivedActionStep!=steps[j]||row.Start!=at||row.End<row.Start||row.End>c.end||
			row.Kind=="stock-action"&&row.End==row.Start||externalSHA(root[row.Start:row.End])!=row.SHA256{
			return fmt.Errorf("different actual archived stock/source startup emitted span")
		}
		at=row.End
	}
	if at!=c.end{return fmt.Errorf("incomplete archived startup Rust spans")}
	receipt,err:=json.MarshalIndent(struct{
		Schema,Root,RustSHA256 string
		EffectiveNativeOrder []string
		Start,End int
		Steps []typedIRArchivedStartupTraceRow
	}{"go2rust-ordinary-archive-stock-actions/v1",rootPath,externalSHA(root),c.order,c.start,c.end,c.rows},"","  ")
	if err!=nil{return err}
	path:="go2rust-ordinary-archive-stock-actions.json"
	if _,exists:=out[path];exists{return fmt.Errorf("duplicate archived stock action physical receipt")}
	out[path]=append(receipt,'\n')
	return nil
}
