package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"sort"
	"strings"
)

// Reuse one Rust type for structurally identical Go records. Field names
// include their package identity when unexported, as in Go assignability.
func (e Emitter) anonRecord(r *types.Struct, n ast.Node) string {
	type fieldSig struct{ ID, GoType string }
	keys := make([]fieldSig, 0, r.NumFields())
	var body strings.Builder
	hasSlice := false
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" {
			e.reject(n, "anonymous records support only plain scalar fields")
		}
		var rt string
		if e.test && testStringSlice(f.Type()) {
			hasSlice = true
			rt = e.valueType(f.Type(), n)
		} else if name, ok := f.Type().(*types.Named); e.test && ok && e.c.checkPlainRecord(name, false) {
			// A named flat value record contributes its exact Go identity,
			// not the spelling or structural hash of a substitute record.
			rt = e.valueType(name, n)
		} else {
			rt = e.basic(f.Type(), n)
		}
		// Go type identity treats byte/uint8 and rune/int32 as identical.
		// Preserve named types, but give basic aliases a canonical spelling.
		ft := f.Type()
		if b, ok := ft.(*types.Basic); ok {
			ft = types.Typ[b.Kind()]
		}
		keys = append(keys, fieldSig{types.Id(f.Pkg(), f.Name()), types.TypeString(ft, func(p *types.Package) string { return p.Path() })})
		fmt.Fprintf(&body, "pub %s: %s,\n", name(f.Name()), rt)
	}
	key, err := json.Marshal(keys)
	if err != nil {
		e.reject(n, "cannot encode anonymous record type")
	}
	id := fmt.Sprintf("Anon_%x", sha256.Sum256(key))
	traits := "Clone, Debug, Default, PartialEq"
	if hasSlice {
		// A Go record with a slice is not comparable.
		traits = "Clone, Debug, Default"
	} else if !hasFloatField(r) {
		traits += ", Eq"
	}
	if e.c.anonRecords == nil {
		e.c.anonRecords = map[string]string{}
	}
	if e.production() {
		if e.c.anonProduction == nil {
			e.c.anonProduction = map[string]bool{}
		}
		e.c.anonProduction[id] = true
	}
	e.c.anonRecords[id] = fmt.Sprintf("#[allow(non_camel_case_types)]\n#[derive(%s)]\npub struct %s {\n%s}\n", traits, id, body.String())
	return "crate::go_records::" + id
}
func (c *Compiler) emitAnonRecords() string {
	keys := make([]string, 0, len(c.anonRecords))
	for k := range c.anonRecords {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out strings.Builder
	out.WriteString("// Generated anonymous scalar records. Do not edit.\n")
	for _, k := range keys {
		if !c.anonProduction[k] {
			out.WriteString("#[cfg(test)]\n")
		}
		out.WriteString(c.anonRecords[k])
	}
	return out.String()
}

// Go permits assignment or equality between an unnamed record and a distinct
// named record with the same fields. Our generated Rust records are nominal;
// reject those mixed forms before emitting invalid Rust.
func mixedRecordTypes(a, b types.Type) bool {
	if a == nil || b == nil || types.Identical(a, b) {
		return false
	}
	_, x := a.Underlying().(*types.Struct)
	_, y := b.Underlying().(*types.Struct)
	return x && y
}
