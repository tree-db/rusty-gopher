package compiler

import (
 _ "embed"
 "fmt"
 "strings"
)

// Separate optional process argument runtime. The existing go_memory
// source is an authenticated archive ABI asset and remains byte exact.
//go:embed runtime/go_process_args.rs
var typedIRProcessArgsRuntime []byte

func(u *typedIRProcessExitProvider) appendArgsAsset(s *preparedTypedIRStock,root *strings.Builder,out map[string][]byte)error{
 if u==nil||u.args==nil{return nil}
 if s==nil||u.transaction!=s||s.owner==nil||s.owner.stock!=s||u.args.transaction!=s||root==nil||out==nil||len(typedIRProcessArgsRuntime)==0{
  return fmt.Errorf("different final prepared os.Args runtime asset owner")
 }
 const path="src/go_process_args.rs"
 if _,exists:=out[path];exists{return fmt.Errorf("duplicate ordinary os.Args runtime asset")}
 root.WriteString("mod go_process_args;\n")
 out[path]=append([]byte(nil),typedIRProcessArgsRuntime...)
 return nil
}
