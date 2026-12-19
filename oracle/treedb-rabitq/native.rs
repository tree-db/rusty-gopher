use go2rust_output::{go_error::{error_text, is_error, error_eq, unwrap_error, GoError}, go_ptr::Ptr, go_slice::Slice, PACKAGE as rg};
fn check(e:GoError) { if e.is_some() { panic!("{:?}",error_text(&e).bytes()) } }
fn hex(v:&[u8])->String {
    const H:&[u8]=b"0123456789abcdef";
    let mut o=Vec::with_capacity(v.len()*2);
    for b in v {o.push(H[(b>>4) as usize]);o.push(H[(b&15) as usize]);}
    String::from_utf8(o).unwrap()
}
fn vector(n:i64,k:i64,mode:i64)->Slice<f32>{
    Slice::literal((0..n).map(|i|{
        let x=((i+1)*(k+11)*(mode+7)+n*19+mode*k*3)%141-70;
        let x=if i==0&&x==0 {1}else{x};
        (x as f32)/13.0f32
    }).collect())
}
fn show(tag:&str,e:GoError,target:GoError){
    println!("err {tag} {} {} {}",is_error(&e,&target),error_eq(&unwrap_error(&e),&target),hex(error_text(&e).bytes()));
}
fn last(s:&Slice<f64>)->f64 { if s.len()==0 {0.0}else{s.get(s.len() as usize-1)} }
fn main() {
    let c=rg::g_DefaultConfig();
    let a=rg::g_Config::g_CanonicalBytes(c.clone());
    let b=rg::g_Config::g_CanonicalBytes(c.clone());
    let clean=a.view(Some(a.len() as usize),Some(a.cap() as usize),None).to_vec().iter().all(|&x|x==0);
    a.set(0,b'Z');
    println!("config {:x} {} {} {} {} {}",rg::g_Config::g_Hash64(c.clone()),a.len(),a.cap(),clean,b.get(0)==b'c',hex(&b.to_vec()));
    for n in [1,2,3,7,8,9,17,31,32,33,63,64,65,127,128,129,257] {
        for k in 0i64..32 {
            let mut cfg=c.clone();
            cfg.g_Seed^=(k as u64).wrapping_mul(0x9e3779b97f4a7c15);
            let(p,e)=rg::g_NewPlan(n,cfg);check(e);
            let d=Slice::make(1,Some(rg::g_Plan::g_BytesPerCode(p.clone()) as usize+7));d.set(0,255);
            let w=Ptr::new(rg::g_Workspace::default());
            let qw=Ptr::new(rg::g_Workspace::default());
            let (enc,e)=rg::g_Plan::g_Encode(p.clone(),d.clone(),vector(n,k,0),w);check(e);
            let (q,e)=rg::g_Plan::g_EncodeQuery(p.clone(),vector(n,k,1),qw.clone());check(e);
            let (score,e)=rg::g_Plan::g_ScoreEncoded(p.clone(),q.clone(),enc.clone());check(e);
            let (tbl,sum,ok)=rg::g_PrepareQueryByteMismatchWeights(q.clone(),qw.clone());
            let (prior,sum2,ok2)=rg::g_PrepareQueryByteMismatchWeights(q.clone(),qw);
            let (tv,pc)=(last(&tbl),last(&prior));
            println!("vec {} {} {} {} {} {:08x} {} {:08x} {:016x} {} {} {} {} {:016x} {:016x} {}",
                n,k,rg::g_Plan::g_CodeDimensions(p),hex(&enc.g_Code.to_vec()),enc.g_CodeCount,enc.g_QuantizedDotProductInv.to_bits(),
                hex(&q.g_SignBits.to_vec()),q.g_WeightSum.to_bits(),score.to_bits(),enc.g_Code.cap(),d.get(0)==enc.g_Code.get(0),
                ok&&ok2,tbl.len(),sum.to_bits(),tv.to_bits(),sum.to_bits()==sum2.to_bits()&&tv.to_bits()==pc.to_bits());
        }
    }
    let deg=rg::g_ErrDegenerateVector.with(Clone::clone);
    let dim=rg::g_ErrDimensionMismatch.with(Clone::clone);
    let cfg=rg::g_ErrInvalidConfig.with(Clone::clone);
    let(p,e)=rg::g_NewPlan(3,c.clone());check(e);
    for (i,u) in [0,0x80000000,0x7f800000,0xff800000,0x7fc00000,0x00000001,0x3f8ccccd,0x40000000,0x3f800000].into_iter().enumerate() {
        show(&format!("inv{i}"),rg::g_Plan::g_ValidateQuantizedDotProductInv(p.clone(),f32::from_bits(u)),deg.clone());
    }
    show("pad",rg::g_Plan::g_ValidateCode(p.clone(),Slice::literal(vec![0xf0]),0),dim.clone());
    show("short",rg::g_Plan::g_ValidateCode(p.clone(),Slice::default(),0),dim.clone());
    let(_,e)=rg::g_NewPlan(0,c);show("zero-dim",e,cfg);
    let(mut q,e)=rg::g_Plan::g_EncodeQuery(p.clone(),vector(3,5,1),Ptr::default());check(e);
    q.g_WeightSum*=2.0;
    show("weight",rg::g_Plan::g_ValidateQuery(p,q),dim);
}
