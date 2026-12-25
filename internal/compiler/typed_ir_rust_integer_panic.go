package compiler

import (
	"fmt"
	"go/types"
	"os"
)

// Go's panic preprint step can dispatch Error or String before rendering
// the dynamic payload. This small ordinary fatal seam admits only real
// checked integer values with a known callback-free dynamic identity.
// No general interface payload, pointer, recover or traceback owner.
func typedIRPlainIntegerPanicLabel(p *IRProgram, t types.Type) (string, string, bool, error) {
	if t == nil { return "", "", false, nil }
	t = types.Unalias(t)
	b, ok := t.Underlying().(*types.Basic)
	if !ok || b.Info()&types.IsInteger == 0 { return "", "", false, nil }
	rust := ""
	switch b.Kind() {
	case types.Int, types.UntypedInt: rust = "i64"
	case types.Int8: rust = "i8"
	case types.Int16: rust = "i16"
	case types.Int32, types.UntypedRune: rust = "i32"
	case types.Int64: rust = "i64"
	case types.Uint: rust = "u64"
	case types.Uint8: rust = "u8"
	case types.Uint16: rust = "u16"
	case types.Uint32: rust = "u32"
	case types.Uint64: rust = "u64"
	default: return "", "", true, fmt.Errorf("builtin integer panic requires checked decimal integer representation")
	}
	if p == nil || p.StockProfile == nil || p.GoSizes == nil || p.IntBits != 64 ||
		p.GoSizes.Sizeof(types.Typ[types.Int]) != 8 {
		return "", "", true, fmt.Errorf("builtin integer panic requires default Go 1.26.3 Linux/amd64 target")
	}
	s := p.StockProfile
	if s.GoVersion != "go1.26.3" || s.GoOS != "linux" || s.GoArch != "amd64" ||
		s.GoFlags != "" || s.GoAMD64 != "v1" || s.GoExperiment != "" ||
		os.Getenv("GOCOMPILEDEBUG") != "" || os.Getenv("GOEXPERIMENT") != "" {
		return "", "", true, fmt.Errorf("builtin integer panic requires default Go 1.26.3 Linux/amd64 target")
	}
	switch value := t.(type) {
	case *types.Basic:
		// Untyped integers/runes in panic's interface parameter are
		// represented using their checked default scalar type.
		return "", rust, true, nil
	case *types.Named:
		obj := value.Obj()
		if obj == nil || obj.Pkg() == nil || obj.Pkg().Scope().Lookup(obj.Name()) != obj ||
			obj.Type() != value || value.Origin() != value ||
			value.TypeParams().Len() != 0 || value.TypeArgs().Len() != 0 {
			return "", "", true, fmt.Errorf("builtin integer panic requires a checked package-scope nongeneric named integer")
		}
		if len(p.Packages) < 2 { return "", "", true, fmt.Errorf("builtin integer panic requires the complete checked source package graph") }
		owned := false
		for _, owner := range p.Packages[1:] {
			if owner.Source != nil && owner.Source.Type == obj.Pkg() { owned = true; break }
		}
		if !owned || !obj.Pkg().Complete() || obj.Pkg().Name() == "" {
			return "", "", true, fmt.Errorf("builtin integer panic requires a checked generated named integer owner")
		}
		// The dynamic value in the panic interface is a value, not
		// its address. Only its actual value method set can be used
		// by Go's preprintpanics. Be conservative for even wrong
		// signatures of these two method names.
		set := types.NewMethodSet(value)
		for n := 0; n < set.Len(); n++ {
			method := set.At(n).Obj()
			if method.Name() == "String" || method.Name() == "Error" {
				return "", "", true, fmt.Errorf("builtin integer panic with possible String/Error callback requires the unwind owner")
			}
		}
		return obj.Pkg().Name()+"."+obj.Name(), rust, true, nil
	default:
		return "", "", true, fmt.Errorf("builtin integer panic requires exact checked integer identity")
	}
}

func (e irRustEmitter) plainIntegerPanicOperand(id IRTypeID, t types.Type, v string) (string, bool, error) {
	label, expected, handled, err := typedIRPlainIntegerPanicLabel(e.p, t)
	if err != nil || !handled { return "", handled, err }
	actual, err := e.rustType(id)
	if err != nil || actual != expected {
		return "", true, fmt.Errorf("builtin integer panic has unsupported checked scalar Rust representation")
	}
	prefix, suffix := "panic: ", "\n"
	if label != "" { prefix += label+"("; suffix = ")\n" }
	// All supported Rust physical primitives use the same signed or
	// unsigned decimal Display as Go's actual printpanicval for this
	// pinned operand family; uintptr's hexadecimal form is excluded.
	return "{ let mut go_panic_message = "+irByteString(prefix)+".to_vec();\n"+
		"go_panic_message.extend_from_slice("+v+".to_string().as_bytes());\n"+
		"go_panic_message.extend_from_slice(&("+irByteString(suffix)+"));\n"+
		"crate::typed_ir_runtime::write_bytes(&go_panic_message);\nstd::process::exit(2);\n}\n", true, nil
}
