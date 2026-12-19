package compiler

import (
	"go/ast"
	"go/types"
)

// The hint is an already validated length of an ordinary local slice.
// The optional allocation must neither execute extra user code nor reject a
// valid program. Other key types or order-sensitive features keep BTreeMap.
func (e Emitter) canReserveStringMap(m *types.Map, hint ast.Expr) bool {
	if e.test || e.genericName != "" || !types.Identical(m.Key(), types.Typ[types.String]) || !types.Identical(m.Elem(), types.Typ[types.Int]) {
		return false
	}
	call, ok := hint.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok || e.p.Info.ObjectOf(id) != types.Universe.Lookup("len") {
		return false
	}
	v, ok := call.Args[0].(*ast.Ident)
	if !ok {
		return false
	}
	o, ok := e.p.Info.ObjectOf(v).(*types.Var)
	if !ok || o.Pkg() == nil || o.Parent() == o.Pkg().Scope() {
		return false
	}
	_, ok = o.Type().(*types.Slice)
	return ok
}

const goVisibleBytesHash = `
impl std::hash::Hash for Str {
 fn hash<H:std::hash::Hasher>(&self,h:&mut H){std::hash::Hash::hash(self.bytes(),h)}
}
`
const goMapIgnoredHint = `
impl<K:Ord,V:Clone+Default> Map<K,V>{
 pub fn with_slice_len_hint(_:i64)->Self{Self::literal(vec![])}
}
`

// Keep ordinary literal maps on their original BTreeMap. A size hint may
// justify changing storage only after nine genuinely distinct keys exist.
// Equal keys, tiny maps, unused capacity and failed advisory reservations
// never force a large allocation.
const goHintedStringMapRuntime = `
use std::{cell::RefCell, collections::{BTreeMap,HashMap}, rc::Rc, hash::Hash};
#[derive(Clone, Debug)]
enum Store<K,V>{Ordered(BTreeMap<K,V>,usize),Hashed(HashMap<K,V>)}
#[derive(Clone, Debug)]
pub struct Map<K,V>(Option<Rc<RefCell<Store<K,V>>>>);
impl<K,V> Default for Map<K,V>{fn default()->Self{Self(None)}}
impl<K:Eq+Hash+Ord,V:Clone+Default> Map<K,V>{
 fn backed(x:Store<K,V>)->Self{Self(Some(Rc::new(RefCell::new(x))))}
 pub fn literal(items:Vec<(K,V)>)->Self{Self::backed(Store::Ordered(items.into_iter().collect(),0))}
 pub fn with_slice_len_hint(n:i64)->Self{Self::backed(Store::Ordered(BTreeMap::new(),n.clamp(0,4096) as usize))}
 pub fn is_nil(&self)->bool{self.0.is_none()}
 #[inline] pub fn len(&self)->i64{self.0.as_ref().map_or(0,|m|match &*m.borrow(){Store::Ordered(t,_)=>t.len(),Store::Hashed(h)=>h.len()}) as i64}
 pub fn get_ok(&self,k:&K)->(V,bool){if let Some(m)=&self.0{let m=m.borrow();let val=match &*m{Store::Ordered(t,_)=>t.get(k),Store::Hashed(h)=>h.get(k)};if let Some(v)=val{return(v.clone(),true)}}(V::default(),false)}
 pub fn get(&self,k:&K)->V{self.get_ok(k).0}
 pub fn put(&self,k:K,v:V){
  let mut m=self.0.as_ref().expect("assignment to entry in nil map").borrow_mut();
  match &mut *m {
   Store::Hashed(h)=>{h.insert(k,v);},
   Store::Ordered(t,hint)=>{t.insert(k,v);if *hint>8 && t.len()>8 {
    let mut h=HashMap::new();let reserve=*hint;*hint=0;
    if h.try_reserve(reserve).is_ok(){h.extend(std::mem::take(t));*m=Store::Hashed(h)}
   }}
  }
 }
 pub fn delete(&self,k:&K){if let Some(m)=&self.0{match &mut *m.borrow_mut(){Store::Ordered(t,_)=>{t.remove(k);},Store::Hashed(h)=>{h.remove(k);}}}}
 pub fn clear(&self){if let Some(m)=&self.0{match &mut *m.borrow_mut(){Store::Ordered(t,_)=>t.clear(),Store::Hashed(h)=>h.clear()}}}
}
`
