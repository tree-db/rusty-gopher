package compiler

// Explicit manual resource input, separate from ordinary local function-body
// adapters. This is source selection and handwritten-byte custody only; the
// actual checked opaque type, direct-call/borrow/lifetime proofs and source
// effect projection must all separately bind before rendering any bridge.

import (
    "encoding/json"
    "fmt"
    "go/token"
    "os"
    "path/filepath"
)

type typedIRManualResourceOperationSpec struct {
    Role string `json:"role"`
    Function string `json:"function"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256"`
    RustFile string `json:"rust_file"`
    RustSHA256 string `json:"rust_sha256"`
}

type typedIRManualResourceErrorRootSpec struct {
    Role string `json:"role"`
    Variable string `json:"variable"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    RHSSHA256 string `json:"rhs_sha256"`
}

type typedIRManualResourceSpec struct {
    Package string `json:"package"`
    Type string `json:"type"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    TypeSHA256 string `json:"type_sha256"`
    Operations []typedIRManualResourceOperationSpec `json:"operations"`
    ErrorRoots []typedIRManualResourceErrorRootSpec `json:"error_roots"`
    ViewCarrierMode string `json:"view_carrier_mode,omitempty"` // explicit v4 local record readonly carrier proof, never a provider grant
    ViewCopyOutMode string `json:"view_copy_out_mode,omitempty"` // explicit v5 separately proven readonly no-growth copy-out only
}

var typedIRManualResourceRoles = []string{"open", "set_verify", "count", "get", "close"}

func typedIRManualResourceDecodeRows(raw json.RawMessage)error {
    return typedIRManualResourceDecodeRowsVersion(raw,false)
}

func typedIRManualResourceDecodeRowsVersion(raw json.RawMessage,subsetSchema bool)error {
    return typedIRManualResourceDecodeRowsProfile(raw,subsetSchema,false)
}

func typedIRManualResourceDecodeRowsProfile(raw json.RawMessage,subsetSchema,localResourceSchema bool)error{
    if subsetSchema&&localResourceSchema{return fmt.Errorf("different explicit resource source profile")}
    var rows []json.RawMessage
    if err:=json.Unmarshal(raw,&rows);err!=nil||rows==nil||len(rows)!=1 {
        return fmt.Errorf("explicit resource v1 requires exactly one selected resource owner")
    }
    for _,row:=range rows {
        keys:=[]string{"package","type","go_file","go_sha256","type_sha256","operations","error_roots"}
        if subsetSchema||localResourceSchema{keys=append(keys,"view_carrier_mode")}
        if localResourceSchema{keys=append(keys,"view_copy_out_mode")}
        fields,err:=typedIRDependencyCapsuleKeys(row,keys...)
        if err!=nil{return err}
        if err=typedIRDependencyCapsuleArray(fields["operations"],"role","function","go_file","go_sha256","declaration_sha256","body_sha256","rust_file","rust_sha256");err!=nil{return err}
        if err=typedIRDependencyCapsuleArray(fields["error_roots"],"role","variable","go_file","go_sha256","declaration_sha256","rhs_sha256");err!=nil{return err}
    }
    var specs []typedIRManualResourceSpec
    if err:=json.Unmarshal(raw,&specs);err!=nil{return err}
    return typedIRValidateManualResourceSpecsProfile(specs,subsetSchema,localResourceSchema)
}

func typedIRValidateManualResourceSpecs(specs []typedIRManualResourceSpec)error {
    return typedIRValidateManualResourceSpecsVersion(specs,false)
}

func typedIRValidateManualResourceSpecsVersion(specs []typedIRManualResourceSpec,subsetSchema bool)error {
    return typedIRValidateManualResourceSpecsProfile(specs,subsetSchema,false)
}

func typedIRValidateManualResourceSpecsProfile(specs []typedIRManualResourceSpec,subsetSchema,localResourceSchema bool)error{
    if subsetSchema&&localResourceSchema{return fmt.Errorf("different explicit resource source profile")}
    if len(specs)!=1{return fmt.Errorf("explicit resource v1 requires exactly one selected resource owner")}
    spec:=specs[0]
    if subsetSchema&&spec.ViewCarrierMode!="local_record_field_readonly"||!subsetSchema&&spec.ViewCarrierMode!=""{
        return fmt.Errorf("different explicit resource readonly view carrier schema scope")
    }
    if localResourceSchema&&spec.ViewCopyOutMode!="bounded_spread_append_no_growth"||
        !localResourceSchema&&spec.ViewCopyOutMode!=""{
        return fmt.Errorf("different explicit resource readonly view copy-out schema scope")
    }
    if !typedIRExternalPackagePath(spec.Package)||!token.IsIdentifier(spec.Type)||spec.Type=="_"||
        !typedIRManualRelative(spec.GoFile,".go")||!typedIRManualCanonicalDigest(spec.GoSHA256)||
        !typedIRManualCanonicalDigest(spec.TypeSHA256)||len(spec.Operations)!=len(typedIRManualResourceRoles) {
        return fmt.Errorf("invalid explicit manual resource type source")
    }
    roles,functions,assets:=map[string]bool{},map[string]bool{},map[string]bool{}
    for _,role:=range typedIRManualResourceRoles{roles[role]=true}
    for _,op:=range spec.Operations {
        if !roles[op.Role]||!token.IsIdentifier(op.Function)||op.Function=="_"||op.Function=="init"||
            functions[op.Function]||assets[op.RustFile]||!typedIRManualRelative(op.GoFile,".go")||
            !typedIRManualCanonicalDigest(op.GoSHA256)||!typedIRManualCanonicalDigest(op.DeclarationSHA256)||
            !typedIRManualCanonicalDigest(op.BodySHA256)||!typedIRManualRelative(op.RustFile,".rs")||
            !typedIRManualCanonicalDigest(op.RustSHA256) {
            return fmt.Errorf("invalid or repeated explicit manual resource operation: %s",op.Role)
        }
        delete(roles,op.Role);functions[op.Function]=true;assets[op.RustFile]=true
    }
    if len(roles)!=0{return fmt.Errorf("incomplete explicit manual resource operation roles")}
    roots:=map[string]bool{"file_size":true,"out_of_bounds":true}
    vars:=map[string]bool{}
    if len(spec.ErrorRoots)!=len(roots){return fmt.Errorf("incomplete explicit manual resource error-root roles")}
    for _,root:=range spec.ErrorRoots{
        if !roots[root.Role]||!token.IsIdentifier(root.Variable)||root.Variable=="_"||vars[root.Variable]||
            !typedIRManualRelative(root.GoFile,".go")||!typedIRManualCanonicalDigest(root.GoSHA256)||
            !typedIRManualCanonicalDigest(root.DeclarationSHA256)||!typedIRManualCanonicalDigest(root.RHSSHA256){
            return fmt.Errorf("invalid explicit manual resource error-root source")
        }
        delete(roots,root.Role);vars[root.Variable]=true
    }
    if len(roots)!=0{return fmt.Errorf("incomplete explicit manual resource error-root roles")}
    return nil
}

type typedIRManualResourceHandInput struct {
    spec typedIRManualResourceOperationSpec
    physical string
    raw []byte
}

func typedIRReadManualResourceHandInputs(plan *typedIRDependencyCapsulePlan,spec typedIRManualResourceSpec)(map[string]*typedIRManualResourceHandInput,error) {
    if plan==nil||spec.Package==""||plan.path==""||plan.root==""{return nil,fmt.Errorf("missing explicit resource hand input owner")}
    if err:=typedIRValidateManualResourceSpecsProfile([]typedIRManualResourceSpec{spec},plan.localV4(),plan.localV5());err!=nil{return nil,err}
    dir:=filepath.Dir(plan.path)
    out:=map[string]*typedIRManualResourceHandInput{}
    for _,op:=range spec.Operations {
        physical:=filepath.Join(dir,filepath.FromSlash(op.RustFile))
        actual,err:=filepath.EvalSymlinks(physical)
        if err!=nil||actual!=physical||!in(dir,actual)||!in(plan.root,actual) {
            return nil,fmt.Errorf("noncanonical explicit manual resource source: %s",op.RustFile)
        }
        info,err:=os.Lstat(actual)
        if err!=nil||!info.Mode().IsRegular(){return nil,fmt.Errorf("nonregular explicit manual resource source: %s",op.RustFile)}
        raw,err:=os.ReadFile(actual);if err!=nil{return nil,err}
        if len(raw)==0||typedIRManualDigest(raw)!=op.RustSHA256{return nil,fmt.Errorf("changed explicit manual resource source: %s",op.RustFile)}
        out[op.Role]=&typedIRManualResourceHandInput{spec:op,physical:actual,raw:append([]byte(nil),raw...)}
    }
    if len(out)!=len(typedIRManualResourceRoles){return nil,fmt.Errorf("incomplete explicit manual resource handwritten source")}
    return out,nil
}
