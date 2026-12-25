package compiler

// First ordinary explicit source ownership receipt. It describes a
// checked original foreign declaration that was not entered; it is
// never a Rust implementation, a native symbol provider or a startup
// omission. Ordinary translation's default output remains unchanged.

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
)

func typedIRSelectedSourceOutput(root,out string)(string,error){
    if !filepath.IsAbs(root){return "",fmt.Errorf("missing canonical selected source root")}
    actualRoot,err:=filepath.EvalSymlinks(root)
    if err!=nil||actualRoot!=root{return "",fmt.Errorf("selected source root changed")}
    abs,err:=filepath.Abs(out);if err!=nil{return "",err}
    parent,err:=filepath.EvalSymlinks(filepath.Dir(abs))
    if err!=nil{return "",fmt.Errorf("selected source output needs an existing canonical parent: %w",err)}
    dst:=filepath.Join(parent,filepath.Base(abs))
    if in(root,dst)||in(dst,root){return "",fmt.Errorf("selected source output must be disjoint from original source")}
    if _,err=os.Lstat(dst);!os.IsNotExist(err){return "",fmt.Errorf("selected source output must remain a fresh directory")}
    return dst,nil
}

func(p *IRProgram) appendSelectedSourceDispositionsReceipt()error{
    if p==nil||p.Compiler==nil||p.selectedSourceDispositions==nil||p.selectedSourceUse==nil{
        return fmt.Errorf("missing completed actual selected source disposition transaction")
    }
    if err:=p.checkSourceSnapshot();err!=nil{return err}
    if err:=p.selectedSourceUse.revalidate();err!=nil{return err}
    source,err:=p.selectedSourceDispositions.receipt();if err!=nil{return err}
    proof,err:=p.selectedSourceUse.receipt();if err!=nil{return err}
    if source==nil||proof==nil{return fmt.Errorf("missing actual checked selected source receipt")}
    schema:="go2rust-source-dispositions-receipt/v1"
    if len(p.selectedSourceUse.checked.AdaptedBodyless)!=0{schema="go2rust-source-dispositions-receipt/v2"}
    raw,err:=json.MarshalIndent(map[string]any{
        "schema":schema,
        "source":source,"proof":proof,
        "unentered_assembly":true,"whole_init_order_preserved":true,
        "foreign_implementation_generated":false,"provider_grant":false,
    },"","  ")
    if err!=nil{return err}
    name:="go2rust-source-dispositions.json"
    if p.Compiler.files==nil{return fmt.Errorf("missing actual generated output transaction")}
    if _,exists:=p.Compiler.files[name];exists{return fmt.Errorf("duplicate actual selected source disposition receipt")}
    p.Compiler.files[name]=append(raw,'\n')
    return nil
}
