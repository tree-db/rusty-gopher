package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// A package-owned constant flat slice already has stable backing under the
// read-only global-header policy. Direct cell addresses can name storage in
// that backing without admitting slice header aliases or rebinding.
func (c *Compiler) collectLiveRecordTables() {
	candidates := map[*types.Var]bool{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok || g.Tok != token.VAR {
					continue
				}
				for _, raw := range g.Specs {
					s := raw.(*ast.ValueSpec)
					if !e.staticRecordCollectionDecl(s) {
						continue
					}
					v := p.Info.Defs[s.Names[0]].(*types.Var)
					sl, ok := v.Type().(*types.Slice)
					if !ok || !e.publicFlatRecordTable(sl) {
						continue
					}
					candidates[v] = true
				}
			}
		}
	}
	// Don't expand unrelated populated tables' behavior just because they
	// share a crate. Require an actual typed address of a candidate row.
	if len(candidates) == 0 {
		return
	}
	c.liveRecordTables = map[*types.Var]bool{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if u, ok := n.(*ast.UnaryExpr); ok && u.Op == token.AND {
					if ix, ok := ast.Unparen(u.X).(*ast.IndexExpr); ok {
						if v := e.globalVar(ix.X); candidates[v] {
							c.liveRecordTables[v] = true
						}
					}
				}
				return true
			})
		}
	}

}

func (e Emitter) liveRecordTableIndex(n *ast.IndexExpr, address bool) (string, bool) {
	v := e.globalVar(n.X)
	if !e.c.liveRecordTables[v] {
		return "", false
	}
	method := "get"
	if address {
		method = "row_address"
		e.c.usesPtr = true
		e.c.usesRecordTableAddress = true
	}
	return fmt.Sprintf("{ let _g_record_row = %s; %s.with(|table| table.%s(_g_record_row)) }",
		e.index(n.Index), e.object(v, v.Name()), method), true
}

const liveRecordTablePtrRuntime = `
use std::cell::RefCell;
use std::rc::Rc;
type TableRow<T> = (Rc<RefCell<Vec<T>>>, usize);
#[derive(Debug)] pub struct Ptr<T>(Option<Rc<RefCell<T>>>, Option<TableRow<T>>);
impl<T> Clone for Ptr<T>{fn clone(&self)->Self{Self(self.0.clone(),self.1.clone())}}
impl<T> Default for Ptr<T>{fn default()->Self{Self(None,None)}}
impl<T> Ptr<T>{
 pub fn new(value:T)->Self{Self(Some(Rc::new(RefCell::new(value))),None)}
 pub(crate) fn from_table_row(store: Rc<RefCell<Vec<T>>>, index:usize)->Self{
     Self(None,Some((store,index)))
 }
 pub fn is_nil(&self)->bool{self.0.is_none() && self.1.is_none()}
 pub fn with<R>(&self,f:impl FnOnce(&T)->R)->R{
     if let Some((store,index))=&self.1 { return f(&store.borrow()[*index]); }
     f(&self.0.as_ref().expect("nil Go pointer").borrow())
 }
 pub fn with_mut<R>(&self,f:impl FnOnce(&mut T)->R)->R{
     if let Some((store,index))=&self.1 { return f(&mut store.borrow_mut()[*index]); }
     f(&mut self.0.as_ref().expect("nil Go pointer").borrow_mut())
 }
}
`

const liveRecordTableSliceRuntime = `
impl<T> Slice<T> {
    pub(crate) fn row_address(&self,i:usize)->crate::go_ptr::Ptr<T> {
        assert!(i<self.len, "slice index out of range");
        crate::go_ptr::Ptr::from_table_row(self.store.as_ref().unwrap().clone(), self.off+i)
    }
}
`

// Record row pointers use their allocation and physical row, not record values.
const liveRecordTablePointerIdentity = `
impl<T> Ptr<T> {
    pub(crate) fn same_scalar_slot(&self, other: &Self) -> bool {
        match (&self.1, &other.1) {
            (Some((left, i)), Some((right, j))) => i == j && Rc::ptr_eq(left, right),
            (None, None) => match (&self.0, &other.0) {
                (Some(left), Some(right)) => Rc::ptr_eq(left, right),
                (None, None) => true,
                _ => false,
            },
            _ => false,
        }
    }
}
`
