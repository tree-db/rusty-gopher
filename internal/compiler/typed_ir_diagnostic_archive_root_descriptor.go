package compiler

// Operation-oriented no-cut descriptor source credential. It is not a
// method-name or whole-body template: each supported source expression,
// field write, conditional and return is independently checked. This
// proof gives only private checked IR evidence, not emitter authority.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

type typedIRArchiveRootDescriptorSource struct{
    root *typedIRArchiveFocusDecl
    sig *types.Signature
    roles map[ast.Expr]string
    stores map[*ast.AssignStmt]*ast.SelectorExpr
    conditions map[*ast.IfStmt]bool
    returns map[*ast.ReturnStmt]bool
}
type typedIRArchiveRootDescriptorRow struct{
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Role string `json:"role"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Value IRValueID `json:"value,omitempty"`
    Place IRPlaceID `json:"place,omitempty"`
}
type typedIRArchiveRootDescriptorReport struct{
    Rows []typedIRArchiveRootDescriptorRow `json:"rows"`
    SourceOperations int `json:"source_operations"`
    DescriptorStores int `json:"descriptor_stores"`
    Conditions int `json:"conditions"`
    Returns int `json:"returns"`
    EmissionAuthority bool `json:"emission_authority"`
}

func typedIRArchiveRootDescriptorSlice(t types.Type)bool{
    if t==nil{return false}
    x,ok:=types.Unalias(t).(*types.Slice);if !ok{return false}
    b,ok:=types.Unalias(x.Elem()).(*types.Basic);return ok&&b.Info()&types.IsInteger!=0&&!irIsUntyped(x.Elem())
}

func typedIRArchiveRootDescriptorSourcePlan(l *typedIRLoader,root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,
    sig *types.Signature,owner *types.Named,plan *typedIRArchiveFocusRootCutPlan,budget *typedIRArchiveFocusBudget)(*typedIRArchiveRootDescriptorSource,error){
    fail:=func(reason string)(*typedIRArchiveRootDescriptorSource,error){return nil,fmt.Errorf("focused no-cut receiver descriptor source: %s",reason)}
    if l==nil||root==nil||root.owner==nil||root.owner.Info==nil||sig==nil||owner==nil||sig.Recv()==nil||plan==nil||budget==nil||
        sig.Params().Len()==0||sig.Params().Len()>8||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||
        !typedIRArchiveRootDescriptorSlice(sig.Results().At(0).Type())||len(focus.CutDeclarations)!=0||len(focus.Sites)>32{return fail("exact bounded primitive slice result and checked no-cut root")}
    formals:=map[*types.Var]bool{}
    for i:=0;i<sig.Params().Len();i++{
        v:=sig.Params().At(i)
        if v.Name()==""||v.Name()=="_"||!types.Identical(v.Type(),types.Typ[types.Int]){return fail("exact checked integer size formals")}
        formals[v]=true
    }
    src:=&typedIRArchiveRootDescriptorSource{root:root,sig:sig,roles:map[ast.Expr]string{},stores:map[*ast.AssignStmt]*ast.SelectorExpr{},conditions:map[*ast.IfStmt]bool{},returns:map[*ast.ReturnStmt]bool{}}
    info:=root.owner.Info
    tf:=l.c.fs.File(root.file.Pos());if tf==nil||tf.Size()!=len(root.raw.raw){return fail("different actual checked source file")}
    sites:=map[[2]int]typedIRArchiveDiagnosticFocusedCall{}
    for _,row:=range focus.Sites{
        s:=row.Site;k:=[2]int{s.Start,s.End}
        if s.Owner!=root.row.ID||s.GoFile!=root.row.GoFile||s.GoSHA256!=root.fileSHA||s.Kind!="builtin"||s.Invocation!="call"||
            s.Start<root.row.Start||s.End<=s.Start||s.End>root.row.End||s.Generic||s.ClosureDepth!=0||s.Target!=""||row.Boundary!=""||sites[k].Site.Owner!=""{return fail("different exact checked builtin-only source roster")}
        sites[k]=row
    }
    matchedSites:=map[[2]int]bool{}
    take:=func(x ast.Expr,role string)bool{
        if x==nil||src.roles[x]!=""||len(src.roles)>=256{return false}
        src.roles[x]=role;return true
    }
    field:=func(raw ast.Expr,want types.Type,role string)(*ast.SelectorExpr,*types.Var,bool){
        x,ok:=ast.Unparen(raw).(*ast.SelectorExpr);if !ok{return nil,nil,false}
        fs,e:=typedIRArchiveCheckedDirectReceiverFieldSource(root,x)
        if e!=nil||fs==nil||fs.field.Embedded()||want==nil||!types.Identical(fs.field.Type(),want)||!take(x,role){return nil,nil,false}
        plan.fields[x]=typedIRArchiveRootCutField{expr:x,field:fs.field,ordinal:fs.ordinal,receiver:fs,base:owner}
        return x,fs.field,true
    }
    call:=func(x *ast.CallExpr,name string,arity int,role string)bool{
        id,ok:=ast.Unparen(x.Fun).(*ast.Ident)
        if !ok||info.Uses[id]!=types.Universe.Lookup(name)||x.Ellipsis.IsValid()||len(x.Args)!=arity||!take(x,role){return false}
        if l.c.fs.File(x.Pos())!=tf||l.c.fs.File(x.End())!=tf{return false}
        a,b:=tf.Offset(x.Pos()),tf.Offset(x.End());key:=[2]int{a,b};row,ok:=sites[key]
        if !ok||matchedSites[key]||row.Site.Name!=name||a<0||b<=a||b>len(root.raw.raw)||budget.spendHash(b-a)!=nil||externalSHA(root.raw.raw[a:b])!=row.Site.SHA256{return false}
        matchedSites[key]=true;plan.calls[x]=typedIRArchiveRootCutCall{call:x,site:row};return true
    }
    integer:=func(raw ast.Expr)bool{
        x:=ast.Unparen(raw)
        switch v:=x.(type){
        case *ast.Ident:
            obj,ok:=info.Uses[v].(*types.Var)
            return ok&&formals[obj]&&types.Identical(info.TypeOf(v),types.Typ[types.Int])&&take(v,"size_formal")
        case *ast.BasicLit:
            row:=info.Types[v]
            return v.Kind==token.INT&&row.Value!=nil&&typedIRArchiveRootCutInteger(info.TypeOf(v))&&take(v,"integer_constant")
        case *ast.CallExpr:
            if len(v.Args)!=1||!types.Identical(info.TypeOf(v),types.Typ[types.Int])||!call(v,"cap",1,"descriptor_capacity"){return false}
            t:=info.TypeOf(v.Args[0]);if !typedIRArchiveRootDescriptorSlice(t){return false}
            _,_,ok:=field(v.Args[0],t,"field_read")
            return ok
        }
        return false
    }
    boolExpr:=func(raw ast.Expr)bool{
        x:=ast.Unparen(raw)
        if !types.Identical(info.TypeOf(x),types.Typ[types.Bool])&&!types.Identical(info.TypeOf(x),types.Typ[types.UntypedBool]){return false}
        switch v:=x.(type){
        case *ast.SelectorExpr:
            _,_,ok:=field(v,types.Typ[types.Bool],"field_read");return ok
        case *ast.BinaryExpr:
            switch v.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return false}
            return take(v,"integer_comparison")&&integer(v.X)&&integer(v.Y)
        }
        return false
    }
    sliceExpr:=func(raw ast.Expr,want types.Type,destination *types.Var)bool{
        x:=ast.Unparen(raw)
        if !typedIRArchiveRootDescriptorSlice(want){return false}
        switch v:=x.(type){
        case *ast.Ident:
            return destination==nil&&info.Uses[v]==types.Universe.Lookup("nil")&&take(v,"nil_descriptor")
        case *ast.CompositeLit:
            return destination==nil&&len(v.Elts)==0&&types.Identical(info.TypeOf(v),want)&&take(v,"allocated_empty_descriptor")
        case *ast.SelectorExpr:
            if destination!=nil{return false}
            _,_,ok:=field(v,want,"field_read");return ok
        case *ast.CallExpr:
            if destination==nil||len(v.Args)!=2||!types.Identical(info.TypeOf(v),want)||!types.Identical(info.TypeOf(v.Args[0]),want)||
                !call(v,"make",2,"allocate_descriptor"){return false}
            tv:=info.Types[v.Args[0]];return tv.IsType()&&integer(v.Args[1])
        case *ast.SliceExpr:
            if destination==nil||v.Slice3||v.Low!=nil||v.High==nil||v.Max!=nil||!types.Identical(info.TypeOf(v),want)||!take(v,"resize_descriptor"){return false}
            _,obj,ok:=field(v.X,want,"field_read")
            return ok&&obj==destination&&integer(v.High)
        }
        return false
    }
    var stmts func([]ast.Stmt,int)bool
    stmts=func(list []ast.Stmt,depth int)bool{
        if depth>8||len(list)>32{return false}
        for _,n:=range list{
            switch x:=n.(type){
            case *ast.IfStmt:
                if x.Init!=nil||x.Body==nil||src.conditions[x]||!boolExpr(x.Cond){return false}
                src.conditions[x]=true
                if !stmts(x.Body.List,depth+1){return false}
                if x.Else!=nil{
                    b,ok:=x.Else.(*ast.BlockStmt);if !ok||!stmts(b.List,depth+1){return false}
                }
            case *ast.AssignStmt:
                if x.Tok!=token.ASSIGN||len(x.Lhs)!=1||len(x.Rhs)!=1||src.stores[x]!=nil{return false}
                t:=info.TypeOf(x.Lhs[0]);if !typedIRArchiveRootDescriptorSlice(t){return false}
                lhs,obj,ok:=field(x.Lhs[0],t,"field_write")
                if !ok||!sliceExpr(x.Rhs[0],t,obj){return false}
                src.stores[x]=lhs
            case *ast.ReturnStmt:
                if len(x.Results)!=1||src.returns[x]||!sliceExpr(x.Results[0],sig.Results().At(0).Type(),nil){return false}
                src.returns[x]=true
            default:return false
            }
        }
        return true
    }
    if !stmts(root.decl.Body.List,0)||len(src.stores)==0||len(src.returns)==0||len(src.conditions)==0||len(matchedSites)!=len(sites){return fail("unproved individual checked descriptor/control operation")}
    if e:=typedIRArchiveRootCutTypeExtent([]types.Type{sig});e!=nil{return nil,e}
    return src,nil
}

 // Rejoin operation-by-operation source roles to the actual lowered
 // SSA, typed places, source-ordered samples, and explicit CFG. Each
 // field write consumes precisely its checked descriptor expression.
 func (s *typedIRArchiveRootDescriptorSource) physical(p *IRProgram,f *IRFunction,
    points map[IRValueID]typedIRArchiveRootCutProducer,fields map[IRPlaceID]typedIRArchiveRootCutField,budget *typedIRArchiveFocusBudget)(*typedIRArchiveRootDescriptorReport,error){
    fail:=func(reason string)(*typedIRArchiveRootDescriptorReport,error){return nil,fmt.Errorf("focused no-cut receiver descriptor physical IR: %s",reason)}
    if s==nil||s.root==nil||p==nil||f==nil||budget==nil||f.Decl!=s.root.decl||f.Body!=s.root.decl.Body||f.Receiver==0||
        len(f.Locals)!=0||len(f.Captures)!=0||len(f.Params)!=s.sig.Params().Len()||len(f.Results)!=1||f.Entry==0{return fail("exact checked no-cut receiver and unnamed slice result")}
    info:=s.root.owner.Info
    out:=&typedIRArchiveRootDescriptorReport{Rows:[]typedIRArchiveRootDescriptorRow{},SourceOperations:len(s.roles),DescriptorStores:len(s.stores),Conditions:len(s.conditions),Returns:len(s.returns)}
    markedExpr:=map[ast.Expr]bool{}
    markedValues:=map[IRValueID]bool{}
    markedStores:=map[[2]int]bool{}
    markedBlocks:=map[IRBlockID]bool{}
    stores,conditions,returns:=0,0,0
    goType:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values){return nil};t:=f.Values[id].Type;if t==0||int(t)>=len(p.Types){return nil};return p.Types[t].Go}
    note:=func(n ast.Node,role string,b IRBlockID,at int,v IRValueID,place IRPlaceID)bool{
        sp:=p.SpanNode(n)
        if sp.File!=f.File||sp.End<=sp.Start||budget.spendReceipt(3,role)!=nil{return false}
        out.Rows=append(out.Rows,typedIRArchiveRootDescriptorRow{Source:typedIRArchiveLocalIRSpan{Known:true,Start:sp.Start,End:sp.End},Role:role,Block:b,Instruction:at,Value:v,Place:place});return true
    }
    mark:=func(id IRValueID)bool{if id==0||markedValues[id]||points[id].op.Results==nil{return false};markedValues[id]=true;return true}
    receiverSample:=func(fieldID IRPlaceID,block IRBlockID,after,before int)(int,bool){
        if fieldID==0||int(fieldID)>=len(f.Places)||fields[fieldID].receiver==nil{return -1,false}
        pl:=f.Places[fieldID]
        if pl.Parent==0||int(pl.Parent)>=len(f.Places){return -1,false}
        recv:=f.Places[pl.Parent].Base;point,ok:=points[recv]
        if !ok||point.block!=block||point.index<=after||point.index>=before||!mark(recv){return -1,false}
        return point.index,true
    }
    var walk func(ast.Expr,IRValueID,IRBlockID,int,int)(int,bool)
    walk=func(raw ast.Expr,id IRValueID,block IRBlockID,after,before int)(int,bool){
        x:=ast.Unparen(raw);role:=s.roles[x]
        point,ok:=points[id];typ:=goType(id);sp:=p.SpanNode(x)
        if !ok||role==""||markedExpr[x]||typ==nil||point.block!=block||point.index<=after||point.index>=before||point.op.Span!=sp||
            f.Values[id].Span!=sp||len(point.op.Results)!=1||point.op.Results[0]!=id||!mark(id){return -1,false}
        markedExpr[x]=true;op:=point.op
        exact:=types.Identical(typ,info.TypeOf(x))
        place:=IRPlaceID(0)
        switch role{
        case "size_formal","integer_constant","field_read":
            if _,e:=typedIRArchiveRootCutArgument(p,f,info,x,id,points,fields,block,after,before);e!=nil{return -1,false}
            if role=="field_read"{
                place=op.Places[0]
                if _,ok:=receiverSample(place,block,after,point.index);!ok{return -1,false}
            }
            if role=="integer_constant"&&op.Op==IRConvert{
                if len(op.Inputs)!=1||!mark(op.Inputs[0]){return -1,false}
            }
        case "descriptor_capacity","allocate_descriptor":
            call,ok:=x.(*ast.CallExpr)
            kind:=IRCap;builtin:="cap";arg:=0
            if role=="allocate_descriptor"{kind=IRMake;builtin="make";arg=1}
            if !ok||!exact||op.Op!=kind||len(op.Inputs)!=1||len(op.Places)!=0||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||
                p.Symbols[op.Symbol].Object!=types.Universe.Lookup(builtin)||op.Spread||op.Callee!=0{return -1,false}
            if _,ok:=walk(call.Args[arg],op.Inputs[0],block,after,point.index);!ok{return -1,false}
        case "resize_descriptor":
            slice,ok:=x.(*ast.SliceExpr)
            if !ok||!exact||op.Op!=IRSliceView||op.BoundMask!=2||len(op.Inputs)!=2||len(op.Places)!=0{return -1,false}
            first,ok:=walk(slice.X,op.Inputs[0],block,after,point.index);if !ok{return -1,false}
            if _,ok:=walk(slice.High,op.Inputs[1],block,first,point.index);!ok{return -1,false}
        case "integer_comparison":
            expr,ok:=x.(*ast.BinaryExpr)
            if !ok||!types.Identical(typ,types.Typ[types.Bool])&&!types.Identical(typ,types.Typ[types.UntypedBool])||
                op.Op!=IRBinary||op.Token!=expr.Op||len(op.Inputs)!=2||len(op.Places)!=0{return -1,false}
            first,ok:=walk(expr.X,op.Inputs[0],block,after,point.index);if !ok{return -1,false}
            if _,ok:=walk(expr.Y,op.Inputs[1],block,first,point.index);!ok{return -1,false}
        case "nil_descriptor":
            if !types.Identical(typ,s.sig.Results().At(0).Type())||op.Op!=IRZero||op.Symbol!=0||op.Callee!=0||len(op.Inputs)!=0||len(op.Places)!=0{return -1,false}
        case "allocated_empty_descriptor":
            if !exact||op.Op!=IRComposite||op.Index!=0||len(op.Inputs)!=0||len(op.Places)!=0||len(op.CompositeKeys)!=0{return -1,false}
        default:return -1,false
        }
        if !note(x,role,block,point.index,id,place){return -1,false};return point.index,true
    }
    enter:=func(id IRBlockID)bool{
        if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id||markedBlocks[id]{return false}
        markedBlocks[id]=true;return true
    }
    var seq func([]ast.Stmt,IRBlockID,int)(IRBlockID,int,bool)
    seq=func(list []ast.Stmt,b IRBlockID,after int)(IRBlockID,int,bool){
        for _,n:=range list{
            if b==0||int(b)>=len(f.Blocks){return 0,-1,false}
            block:=&f.Blocks[b]
            switch x:=n.(type){
            case *ast.AssignStmt:
                lhs:=s.stores[x];if lhs==nil||markedExpr[lhs]{return 0,-1,false}
                found:=-1
                for i,op:=range block.Instrs{
                    if op.Op==IRStore&&op.Span==p.SpanNode(x){if found>=0{return 0,-1,false};found=i}
                }
                if found<=after||found<0{return 0,-1,false}
                op:=block.Instrs[found]
                if len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0||fields[op.Places[0]].expr!=lhs{return 0,-1,false}
                sampled,ok:=receiverSample(op.Places[0],b,after,found);if !ok{return 0,-1,false}
                if _,ok:=walk(x.Rhs[0],op.Inputs[0],b,sampled,found);!ok{return 0,-1,false}
                markedExpr[lhs]=true;markedStores[[2]int{int(b),found}]=true;stores++
                if !note(lhs,"field_write",b,found,op.Inputs[0],op.Places[0]){return 0,-1,false};after=found
            case *ast.IfStmt:
                term:=block.Term
                if !s.conditions[x]||term.Kind!=IRBranch||term.Span!=p.SpanNode(x)||len(term.Inputs)!=1||len(term.Targets)!=2||
                    !enter(term.Targets[0])||!enter(term.Targets[1]){return 0,-1,false}
                if _,ok:=walk(x.Cond,term.Inputs[0],b,after,len(block.Instrs));!ok{return 0,-1,false}
                conditions++;if !note(x,"conditional_branch",b,len(block.Instrs),term.Inputs[0],0){return 0,-1,false}
                yes,_,ok:=seq(x.Body.List,term.Targets[0],-1);if !ok{return 0,-1,false}
                no:=term.Targets[1]
                if x.Else!=nil{var ok bool;no,_,ok=seq(x.Else.(*ast.BlockStmt).List,no,-1);if !ok{return 0,-1,false}}
                done:=IRBlockID(0)
                for _,exit:=range []IRBlockID{yes,no}{
                    if exit==0{continue}
                    t:=f.Blocks[exit].Term
                    if t.Kind!=IRJump||t.Span!=term.Span||len(t.Inputs)!=0||len(t.Targets)!=1||t.Targets[0]==0||done!=0&&done!=t.Targets[0]{return 0,-1,false}
                    done=t.Targets[0]
                }
                if !enter(done){return 0,-1,false};b=done;after=-1
            case *ast.ReturnStmt:
                term:=block.Term
                if !s.returns[x]||term.Kind!=IRReturn||term.UseResultSlots||term.Span!=p.SpanNode(x)||len(term.Inputs)!=1||len(term.Targets)!=0{return 0,-1,false}
                if _,ok:=walk(x.Results[0],term.Inputs[0],b,after,len(block.Instrs));!ok{return 0,-1,false}
                returns++;if !note(x,"return_descriptor",b,len(block.Instrs),term.Inputs[0],0){return 0,-1,false};b=0
            default:return 0,-1,false
            }
        }
        return b,after,true
    }
    if !enter(f.Entry){return fail("exact actual root entry")}
    b,_,ok:=seq(f.Body.List,f.Entry,-1)
    if !ok||b!=0||len(markedBlocks)!=len(f.Blocks)-1||len(markedExpr)!=len(s.roles)||len(markedValues)!=len(f.Values)-1||
        stores!=len(s.stores)||conditions!=len(s.conditions)||returns!=len(s.returns){return fail("complete checked descriptor operation/CFG/sample census")}
    for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
        if len(op.Results)==0{
            if op.Op!=IRStore||!markedStores[[2]int{int(block.ID),at}]{return fail("unproved actual descriptor side effect")}
        }else if len(op.Results)!=1||!markedValues[op.Results[0]]{return fail("unproved actual descriptor value operation")}
    }}
    return out,nil
}
