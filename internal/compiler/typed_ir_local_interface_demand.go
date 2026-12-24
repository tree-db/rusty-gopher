package compiler

import (
    "fmt"
    "go/types"
)

// Demand-only local root discovery from the same actual interface
// inventory's actual direct interface call keys, not all possible\n// formatter/native callback keys. This neither owns native stock initialization nor
// authorizes a dynamic invocation. The final complete method and
// provider transaction must still check every actual demanded method.
func typedIRLocalInterfaceDemandRoots(q *typedIRInterfacePlanner,directKeys map[typedIRMethodID]bool)([]typedIRRoot,error){
    if q==nil||q.program==nil{return nil,fmt.Errorf("missing actual interface demand inventory")}
    p:=q.program
    for key,used:=range directKeys{
        if used&&(key==0||!q.demanded[key]){
            return nil,fmt.Errorf("different actual direct interface demand key")
        }
    }
    var roots []typedIRRoot
    for _,d:=range q.dynamic{
        if d==nil||d.ID==0||int(d.ID)>=len(p.Types)||p.Types[d.ID].Go==nil||
            !types.Identical(p.Types[d.ID].Go,d.Go){return nil,fmt.Errorf("different actual dynamic demand type")}
        if !q.boxed[d.ID]{continue}
        for _,m:=range d.Methods{
            if !directKeys[m.ID]{continue}
            if m.Method==nil||m.Selection==nil||m.Signature==nil||
                m.Selection.Kind()!=types.MethodVal||!types.Identical(m.Selection.Recv(),d.Go)||
                m.Selection.Obj()!=m.Method||
                !types.Identical(typedIRSignatureWithoutReceiver(m.Selection.Type()),m.Signature){
                return nil,fmt.Errorf("different actual demanded method selection")
            }
            root,declaring,path,dynamic,err:=typedIRRootForSelection(m.Selection)
            if err!=nil{return nil,err}
            if len(m.Index)!=len(path)+1||!typedIRSameMethodSitePath(m.Index[:len(path)],path){
                return nil,fmt.Errorf("different actual demanded method projection")
            }
            if dynamic{
                if _,ok:=typedIRRuntimeInterface(declaring);!ok{return nil,fmt.Errorf("different promoted interface method demand")}
                continue
            }
            // These methods are deliberately not admitted by the
            // provisional discovery phase. Their final actual native
            // provider/dispatch ownership must be checked as before.
            if root.Func==nil||root.Func.Pkg()==nil||p.packageIDs[root.Func.Pkg()]==0{continue}
            source:=p.SourcePackage(p.packageIDs[root.Func.Pkg()])
            if source==nil||source.Type!=root.Func.Pkg(){return nil,fmt.Errorf("different actual local method root owner")}
            seen:=false
            for _,old:=range roots{if old.Func==root.Func&&typedIRSameArgs(old.TypeArgs,root.TypeArgs){seen=true;break}}
            if !seen{roots=append(roots,root)}
        }
    }
    return roots,nil
}
