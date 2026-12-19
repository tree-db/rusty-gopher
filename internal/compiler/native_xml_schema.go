package compiler

import (
	"go/ast"
	"go/types"
	"reflect"
	"strings"
)

type closedXMLFlat struct {
	name                             *types.Named
	root, attribute, child, repeated string
	xmlName, id, text, texts         *types.Var
}
type closedXMLWrapper struct {
	root    string
	path    []string
	wrapped *types.Var
	schema  *closedXMLFlat
}

func closedXMLTagName(s string) bool {
	if len(s) == 0 || len(s) > 48 || strings.EqualFold(s, "xmlns") {
		return false
	}
	for i, x := range []byte(s) {
		if (x >= 'a' && x <= 'z') || (x >= 'A' && x <= 'Z') || x == '_' {
			continue
		}
		if i > 0 && ((x >= '0' && x <= '9') || x == '-' || x == '.') {
			continue
		}
		return false
	}
	return true
}

func closedXMLName(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil || n.Obj().Name() != "Name" || n.Obj().Pkg().Path() != "encoding/xml" {
		return false
	}
	return n.Obj().Pkg().Scope().Lookup("Name") == n.Obj()
}

func closedXMLPlainFields(s *types.Struct) bool {
	for i := 0; i < s.NumFields(); i++ {
		f := s.Field(i)
		if !f.Exported() || f.Embedded() || f.Pkg() == nil {
			return false
		}
	}
	return true
}

// Do not treat XML or text marshal hooks as the closed reflection path.
func closedXMLNoHooks(t *types.Named) bool {
	ms := types.NewMethodSet(types.NewPointer(t))
	for i := 0; i < ms.Len(); i++ {
		switch ms.At(i).Obj().Name() {
		case "MarshalXML", "MarshalXMLAttr", "UnmarshalXML", "UnmarshalXMLAttr", "MarshalText", "UnmarshalText":
			return false
		}
	}
	return true
}

func proveClosedXMLFlat(t *types.Named) *closedXMLFlat {
	if t == nil || t.TypeParams().Len() != 0 || !closedXMLNoHooks(t) {
		return nil
	}
	s, ok := t.Underlying().(*types.Struct)
	if !ok || s.NumFields() != 4 || !closedXMLPlainFields(s) {
		return nil
	}
	// Initial closed form uses declaration order: XMLName, attribute,
	// one ordinary string leaf, then an ordinary repeated []string leaf.
	a, b, c, d := s.Field(0), s.Field(1), s.Field(2), s.Field(3)
	if a.Name() != "XMLName" || !closedXMLName(a.Type()) || !types.Identical(b.Type(), types.Typ[types.Int]) ||
		!types.Identical(c.Type(), types.Typ[types.String]) || !types.Identical(d.Type(), types.NewSlice(types.Typ[types.String])) {
		return nil
	}
	root, rok := reflect.StructTag(s.Tag(0)).Lookup("xml")
	raw, aok := reflect.StructTag(s.Tag(1)).Lookup("xml")
	attr, marked := strings.CutSuffix(raw, ",attr")
	child, cok := reflect.StructTag(s.Tag(2)).Lookup("xml")
	repeated, dok := reflect.StructTag(s.Tag(3)).Lookup("xml")
	if !rok || !aok || !cok || !dok || !marked || child == repeated ||
		!closedXMLTagName(root) || !closedXMLTagName(attr) || !closedXMLTagName(child) || !closedXMLTagName(repeated) {
		return nil
	}
	return &closedXMLFlat{name: t, root: root, attribute: attr, child: child, repeated: repeated,
		xmlName: a, id: b, text: c, texts: d}
}

func proveClosedXMLWrapper(t *types.Named, known map[*types.Named]*closedXMLFlat) *closedXMLWrapper {
	if t == nil || t.TypeParams().Len() != 0 || !closedXMLNoHooks(t) {
		return nil
	}
	s, ok := t.Underlying().(*types.Struct)
	if !ok || s.NumFields() != 2 || !closedXMLPlainFields(s) || s.Field(0).Name() != "XMLName" ||
		!closedXMLName(s.Field(0).Type()) {
		return nil
	}
	list, ok := types.Unalias(s.Field(1).Type()).(*types.Slice)
	if !ok {
		return nil
	}
	ptr, ok := types.Unalias(list.Elem()).(*types.Pointer)
	if !ok {
		return nil
	}
	typ, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok {
		return nil
	}
	flat := known[typ]
	if flat == nil {
		return nil
	}
	root, rok := reflect.StructTag(s.Tag(0)).Lookup("xml")
	raw, xok := reflect.StructTag(s.Tag(1)).Lookup("xml")
	path := strings.Split(raw, ">")
	if !rok || !xok || !closedXMLTagName(root) || len(path) < 2 || len(path) > 5 || path[len(path)-1] != flat.root {
		return nil
	}
	for _, tag := range path {
		if !closedXMLTagName(tag) {
			return nil
		}
	}
	return &closedXMLWrapper{root: root, path: path[:len(path)-1], wrapped: s.Field(1), schema: flat}
}

func closedXMLTypeSpec(p *Package, ts *ast.TypeSpec) *types.Named {
	if ts.Assign.IsValid() || ts.TypeParams != nil {
		return nil
	}
	name, ok := p.Info.Defs[ts.Name].(*types.TypeName)
	if !ok {
		return nil
	}
	t, _ := types.Unalias(name.Type()).(*types.Named)
	return t
}
