package compiler

import (
	"fmt"
	"go/types"
	"sort"
	"strconv"
)

// typedIRReadableLocalNames is a per-emitted-function plan, not a new symbol
// identity, visibility rule, ABI, or Rust layout.  It is deliberately not
// connected to emission yet. Callers must supply the complete set of bare
// Rust identifiers their emitter owns in the function, including helpers,
// constructors, patterns and any unqualified references. Reserving identifiers
// here is not a proof that the caller supplied a complete census.
func typedIRReadableLocalNames(p *IRProgram, fn *IRFunction, reserved []string) (map[IRSymbolID]string, error) {
	return typedIRReadableLocalNamesWithStatics(p,fn,reserved,nil)
}

// The module static set is an immutable shared reservation established
// once for the actual package. Never copy it into each local name plan.
func typedIRReadableLocalNamesWithStatics(p *IRProgram, fn *IRFunction, reserved []string, statics map[string]bool) (map[IRSymbolID]string, error) {
	if p == nil || fn == nil {
		return nil, fmt.Errorf("readable local plan requires an actual function")
	}
	used := map[string]bool{"pc": true, "go_deferred": true, "go_recovery": true}
	callerReserved := make(map[string]bool,len(reserved))
	for _, n := range reserved {
		used[n] = true
		callerReserved[n] = true
	}
	for _, v := range fn.Values {
		used[fmt.Sprintf("t_%d", v.ID)] = true
	}
	isUsed:=func(n string)bool{return used[n]||statics[n]}
	type candidate struct {
		id IRSymbolID
		path string
		start, end, role, ordinal int
		base string
	}
	var candidates []candidate
	result := make(map[IRSymbolID]string)
	seen := make(map[IRSymbolID]bool)
	bindings := [][]IRSymbolID{fn.Captures, {fn.Receiver}, fn.Params, fn.Results, fn.Locals}
	for role, group := range bindings {
		for ordinal, id := range group {
			if id == 0 && role == 1 { // absent receiver; not a declaration
				continue
			}
			if id == 0 || int(id) >= len(p.Symbols) || p.Symbols[id].ID != id {
				return nil, fmt.Errorf("invalid readable local binding %d", id)
			}
			if seen[id] {
				continue // exactly the emitter's once-per-symbol declaration
			}
			seen[id] = true
			s := p.Symbols[id]
			if s.Kind != IRSymbolVar || s.Global || s.External {
				return nil, fmt.Errorf("nonlocal readable binding %d", id)
			}
			// Even a source-backed slot's old spelling is reserved: helper
			// callers may still refer to it until a full name census exists.
			fallback := fmt.Sprintf("v_%d_%s", id, name(s.Name))
			used[fallback] = true
			result[id] = fallback

			// Only exact checked source variable names are promoted. Blank,
			// anonymous/synthetic and source-less bindings retain their
			// established spelling rather than manufacturing source names.
			obj, ok := s.Object.(*types.Var)
			sp := s.Span
			if !ok || obj == nil || obj.Name() == "" || obj.Name() == "_" || obj.Name() != s.Name ||
				p.Compiler == nil || p.Compiler.fs == nil || sp.File == 0 ||
				int(sp.File) >= len(p.Files) || sp.Start < 0 ||
				sp.End < sp.Start || !obj.Pos().IsValid() {
				continue
			}
			file := p.Files[sp.File]
			if file.ID != sp.File || file.Path == "" || file.AST == nil || sp.End > len(file.Source) ||
				string(file.Source[sp.Start:sp.End]) != s.Name {
				continue
			}
			// Authenticate the actual source object against the exact file and
			// byte interval; never infer identity from spelling alone.
			physical := p.Compiler.fs.File(file.AST.Pos())
			if physical == nil || p.Compiler.fs.File(obj.Pos()) != physical ||
				physical.Offset(obj.Pos()) != sp.Start {
				continue
			}
			base := readableSnake(obj.Name())
			if readableRustKeyword(base) {
				base += "_"
			}
			candidates = append(candidates, candidate{id, file.Path, sp.Start, sp.End, role, ordinal, base})
		}
	}
	// Order follows physical source declaration identity, then actual
	// function binding role/order for exact source ties (e.g. instantiated
	// rows). It never depends on map iteration or global symbol numbering.
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.path != b.path { return a.path < b.path }
		if a.start != b.start { return a.start < b.start }
		if a.end != b.end { return a.end < b.end }
		if a.role != b.role { return a.role < b.role }
		return a.ordinal < b.ordinal
	})
	// Give every available preferred base its plain spelling before
	// allocating any suffix. Thus a shadowed "n" cannot steal the plain
	// name of an independently declared "n_2".
	preferred := make(map[string]bool)
	for _, c := range candidates {
		preferred[c.base] = true
	}
	var collisions []candidate
	for _, c := range candidates {
		if isUsed(c.base) {
			collisions = append(collisions, c)
			continue
		}
		result[c.id] = c.base
		used[c.base] = true
	}
	next := make(map[string]int)
	for _, c := range collisions {
		n := next[c.base]
		if n < 2 { n = 2 }
		for {
			spelling := c.base + "_" + strconv.Itoa(n)
			n++
			if isUsed(spelling) || preferred[spelling] || readableRustKeyword(spelling) {
				continue
			}
			result[c.id] = spelling
			used[spelling] = true
			next[c.base] = n
			break
		}
	}
	// Readable candidates avoid the reserved set above, but an unnamed,
	// synthetic or otherwise retained slot must keep its exact fallback.
	// Report an explicit caller collision instead of silently returning
	// a conflicting identifier. Walk actual bindings in fixed order.
	for _,group:=range bindings{
		for _,id:=range group{
			if n,ok:=result[id];ok&&(callerReserved[n]||statics[n]){
				return nil,fmt.Errorf("readable local retained fallback %q conflicts with caller reservation (binding %d)",n,id)
			}
		}
	}
	return result, nil
}
