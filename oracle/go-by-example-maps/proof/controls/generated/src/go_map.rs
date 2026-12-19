
use std::cell::RefCell;
use std::collections::BTreeMap;
use std::rc::Rc;
#[derive(Clone, Debug)]
pub struct Map<K,V>(Option<Rc<RefCell<BTreeMap<K,V>>>>);
impl<K,V> Default for Map<K,V> { fn default()->Self { Self(None) } }
impl<K:Ord,V:Clone+Default> Map<K,V> {
 pub fn literal(items:Vec<(K,V)>)->Self { Self(Some(Rc::new(RefCell::new(items.into_iter().collect())))) }
 pub fn is_nil(&self)->bool{self.0.is_none()}
 pub fn len(&self)->i64{self.0.as_ref().map_or(0,|m|m.borrow().len() as i64)}
 pub fn get_ok(&self,k:&K)->(V,bool){if let Some(m)=&self.0{if let Some(v)=m.borrow().get(k){return(v.clone(),true)}} (V::default(),false)}
 pub fn get(&self,k:&K)->V{self.get_ok(k).0}
 pub fn put(&self,k:K,v:V){self.0.as_ref().expect("assignment to entry in nil map").borrow_mut().insert(k,v);}
 pub fn delete(&self,k:&K){if let Some(m)=&self.0{m.borrow_mut().remove(k);}}
 pub fn clear(&self){if let Some(m)=&self.0{m.borrow_mut().clear();}}
}

impl<K:Ord,V:Clone+Default> Map<K,V>{
 pub fn with_slice_len_hint(_:i64)->Self{Self::literal(vec![])}
}

impl<K: Ord, V: PartialEq> Map<K, V> {
    pub(crate) fn equal_contents(&self, other: &Self) -> bool {
        match (&self.0, &other.0) {
            (Some(left), Some(right)) => &*left.borrow() == &*right.borrow(),
            (Some(map), None) | (None, Some(map)) => map.borrow().is_empty(),
            (None, None) => true,
        }
    }
}

impl Map<crate::go_string::Str, i64> {
    pub(crate) fn append_print_map(&self, out: &mut Vec<u8>) {
        out.extend_from_slice(b"map[");
        if let Some(inner) = &self.0 {
            // Str's Ord compares visible raw bytes, and BTreeMap iterates
            // in that order. No transient sorted copy or UTF-8 conversion.
            for (i, (key, value)) in inner.borrow().iter().enumerate() {
                if i != 0 { out.push(b' '); }
                out.extend_from_slice(key.bytes());
                out.push(b':');
                out.extend_from_slice(value.to_string().as_bytes());
            }
        }
        out.push(b']');
    }
}
