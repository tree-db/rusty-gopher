use go2rust_output::{go_error::Value, go_ptr::Ptr, go_slice::Slice,go_string::Str,PACKAGE as dg};
use std::io::{self,BufRead};
use std::fmt::Write;

fn decode(s:&str)->Vec<u8>{
 assert_eq!(s.len()%2,0);
 (0..s.len()).step_by(2).map(|i|u8::from_str_radix(&s[i..i+2],16).unwrap()).collect()
}
fn hex(v:&[u8])->String{
 let mut out=String::new();
 for b in v{write!(&mut out,"{b:02x}").unwrap();}
 out
}
fn encode(labels:&[Str])->String{
 labels.iter().map(|s|hex(s.bytes())).collect::<Vec<_>>().join(",")
}
fn nodes(g:&Ptr<dg::g_Graph>)->Slice<Str>{g.with(|g|g.g_Nodes.clone())}
fn snap(stage:&str, graph:&Ptr<dg::g_Graph>){
 let all=nodes(graph);
 let ns=all.to_vec();
 let mut rows=Vec::new();
 for node in &ns{
  let edge=dg::g_Graph::g_Edges(graph.clone(),node.clone());
  assert!(!edge.is_nil(),"nil Edges result");
  let edge=edge.to_vec();
  rows.push(encode(&edge));
  for target in &ns {
   assert_eq!(edge.contains(target),dg::g_Graph::g_HasEdge(graph.clone(),node.clone(),target.clone()),"inconsistent API");
  }
 }
 let topo=dg::g_Graph::g_Topo(graph.clone());
 assert!(!topo.is_nil(),"nil Topo result");
 println!("{stage}\t{}\t{}\t{}\t{}",u8::from(all.is_nil()),encode(&ns),rows.join("/"),encode(&topo.to_vec()));
}
fn parse(s:&Str)->Ptr<dg::g_Graph>{
 let (g,e)=dg::g_Parse(s.clone());
 assert!(e.is_none(),"{e:?}");
 g
}
fn main(){
 for row in io::stdin().lock().lines(){
  let row=row.unwrap();
  let (kind,bytes)=row.split_once('\t').unwrap();
  let s=Str::new(&decode(bytes));
  if kind=="bad"{
   let(g,e)=dg::g_Parse(s);
   assert!(g.is_nil());
   let err=e.unwrap();
   let kind=match &err{
    Value::NamedStr{..}=>"dag.syntaxError",
    Value::Text(_)=>"*errors.errorString",
    _=>panic!("wrong dynamic type"),
   };
   println!("error\t{kind}\t{}",hex(err.text().bytes()));
   continue;
  }
  let g=parse(&s);snap("original",&g);
  let other=parse(&s);dg::g_Graph::g_Transpose(other.clone());snap("transpose",&other);
  dg::g_Graph::g_TransitiveReduction(other.clone());snap("reversed-minimal",&other);
  let other=parse(&s);dg::g_Graph::g_TransitiveReduction(other.clone());snap("reduction",&other);
  let ns=nodes(&g).to_vec();
  if ns.len()>1{
   let a=ns[0].clone();let b=ns.last().unwrap().clone();
   let before=dg::g_Graph::g_HasEdge(g.clone(),a.clone(),b.clone());
   dg::g_Graph::g_AddEdge(g.clone(),a.clone(),b.clone());
   let after=dg::g_Graph::g_HasEdge(g.clone(),a.clone(),b.clone());
   dg::g_Graph::g_DelEdge(g.clone(),a.clone(),b.clone());
   let end=dg::g_Graph::g_HasEdge(g.clone(),a.clone(),b.clone());
   println!("edit\t{}\t{}\t{}",u8::from(before),u8::from(after),u8::from(end));
  }
 }
}
