#!/usr/bin/env python3
"""Distinct grouped known-flag conversion cases; exact original declaration
sources and independent split original/authored coverage. No old native or
1792-row grouped driver replay."""
import argparse,hashlib,sys
from pathlib import Path
BASE_BLOB="50856cd4dc31d8ab6099c295ac7fd3daf1ce19c1"
PIN_DRIVER={"bytes":1858,"sha256":"cfd3ed8f7b14eff81b94381779b2d97dd40e3e7cf1af340242519f5afdcf9103"}
EXPECTED={"bytes":6810,"sha256":"810b659c1dfc786bcd6467f16fa84c6634f26b2dfea01e6535c4f6c112196d3b","rows":20}
def need(ok,why):
 if not ok:raise ValueError(why)
def blob(b):return hashlib.sha1(("blob %d\0"%len(b)).encode()+b).hexdigest()
def replace(s,a,b,n=1):
 need(s.count(a)==n,"different exact prior selected source definition seam: "+a[:96])
 return s.replace(a,b)
def oracle():
 subs=[0,15,16,31,32,63,64,127,128,255]
 hints=[0,0xffffffff]
 ids=[0,1,0x7fffffff,0x80000000,0xffffffff]
 pos=(26,27,28,29,31,24,25,23)
 def enc(h,i):return h%2**23+2**30+sum(2**bit for j,bit in enumerate(pos) if (i//2**j)%2)
 def line(*args):return " ".join("true" if x is True else "false" if x is False else str(x) for x in args)+"\n"
 lines=[]
 for i,sub in enumerate(subs):
  for j,hint in enumerate(hints):
   stale=sub^0xa5;fid=ids[(i+j)%5];file=fid|2**31;offset=0x0fedcba987654321+sub*256+j
   length=hint%2**23;raw=enc(hint,sub)
   lines.append(line("gk",i,j,sub,hint,raw,stale,fid,enc(hint,stale),
    sub|0x200,False,sub|0x300,True,sub|0x200,False,length,length,length,True,True,True,
    sub,sub,sub,file,file,file,length,sub,True,False,True,length==0,raw|2**31,
    fid>=2**31,file,fid%2**31,offset,raw,file,offset,raw,file,offset,raw,file))
 raw="".join(lines).encode("ascii")
 need({"bytes":len(raw),"sha256":hashlib.sha256(raw).hexdigest(),"rows":len(lines)}==EXPECTED,"different independently fixed new grouped known-flag oracle")
 return raw

def new_definitions(path):
 need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different physical prior definitions")
 raw=path.read_bytes();need(blob(raw)==BASE_BLOB,"different authenticated exact original selected definitions")
 s=raw.decode()
 s=replace(s,"rg-leafptr-probe","rg-leafptr-known-flag-probe",3)
 s=replace(s,' proof=coverage(src,out,decls,counterparts,ranges,ownership["files"])',''' original=[d for d in decls if d["go_package"]==PACKAGE and d["go_file"]!=COMMAND]
 authored=[d for d in decls if d["go_package"]==COMMAND_PACKAGE and d["go_file"]==COMMAND]
 need(len(original)+len(authored)==len(decls) and CounterKind(original)=={"type":3,"method":7,"function":10} and len(authored)==1 and authored[0]["id"]=="go.func/v1:"+COMMAND_PACKAGE+"#main" and authored[0]["kind"]=="function","different exact original vs authored source declaration roster")
 proof=coverage(src,out,original,counterparts,ranges,ownership["files"])
 authored_proof=coverage(src,out,authored,counterparts,ranges,ownership["files"])''')
 s=replace(s,' need(proof["status_counts"]=={"source_type_metadata_only":3,"generated_body":18} and proof["original_callable_declarations"]==proof["original_covered_callable_declarations"]==18 and not proof["additional_mapped_declarations_not_counted"],"different exact 17 original callable and one authored driver physical emitted bodies")',''' need(proof["status_counts"]=={"source_type_metadata_only":3,"generated_body":17} and proof["original_callable_declarations"]==proof["original_covered_callable_declarations"]==17 and proof["additional_mapped_declarations_not_counted"]==[authored[0]["id"]],"different exact 17 original callable physical emitted bodies")
 need(authored_proof["status_counts"]=={"generated_body":1} and authored_proof["original_callable_declarations"]==authored_proof["original_covered_callable_declarations"]==1 and authored_proof["additional_mapped_declarations_not_counted"]==sorted(d["id"] for d in original if d["kind"]!="type"),"different exact separately checked authored command body")
 authored_receipt={"schema":"rg-independent-authored-command-physical-coverage/v1","authored_declarations":authored_proof["original_declarations"],"status_counts":authored_proof["status_counts"],"authored_callable_declarations":1,"authored_covered_callable_declarations":1,"additional_original_mapped_declarations_not_counted":authored_proof["additional_mapped_declarations_not_counted"],"source_or_provider_grant":False,"runtime_or_reachability_claim":False}''')
 s=replace(s,'try:coverage(src,out,decls,counterparts,bad,ownership["files"])','try:coverage(src,out,original,counterparts,bad,ownership["files"])')
 s=replace(s,'  controls[k]=True\n need(physical(out/"Cargo.toml")','''  controls[k]=True
 bad=copy.deepcopy(ranges)
 exact=next(x for f in bad for x in f["ranges"] if x["declaration_id"]==authored[0]["id"])
 exact["go_start"]+=1
 try:coverage(src,out,authored,counterparts,bad,ownership["files"])
 except ValueError as e:need(str(e)=="different exact original declaration range for stable mapped owner","different independent copied authored coverage refusal")
 else:raise ValueError("accepted copied inconsistent authored physical source map")
 controls["changed_authored_span"]=True
 need(physical(out/"Cargo.toml")''')
 s=replace(s,'return {"physical_declaration_coverage":proof,"copied_controls":controls','return {"physical_declaration_coverage":proof,"authored_body_coverage":authored_receipt,"copied_controls":controls')
 s=replace(s,'"schema":"rg-ordinary-original-page-logrecordref-valueptr/v1"','"schema":"rg-ordinary-original-grouped-known-flag-valueptr/v1"')
 s=replace(s,'"outcome":"actual_selected_original_page_declarations_native_Rust_debug_release"','"outcome":"actual_distinct_grouped_known_flag_valueptr_native_Rust_debug_release"')
 s=replace(s,'"grouped_cases":1792,"ungrouped_cases":9,"file_id_cases":5','"grouped_known_flag_conversion_cases":20,"historical_grouped_rows_reexecuted":0')
 s=replace(s,'"coverage_counts":coverage["physical_declaration_coverage"]["status_counts"],"copied_controls"','"original_coverage_counts":coverage["physical_declaration_coverage"]["status_counts"],"authored_coverage_counts":coverage["authored_body_coverage"]["status_counts"],"copied_controls"')
 ns={"__name__":"authenticated_old_source_definitions_only","__file__":str(path)}
 exec(compile(s,str(path),"exec"),ns,ns)
 ns.update(DRIVER_PIN=PIN_DRIVER,EXPECTED=EXPECTED,oracle=oracle)
 return ns
def main():
 p=argparse.ArgumentParser()
 p.add_argument("--prior",type=Path,required=True)
 for k in ("original","compiler","go","rustc","driver","out"):p.add_argument("--"+k,type=Path,required=True)
 a=p.parse_args()
 ns=new_definitions(a.prior)
 sys.argv=[sys.argv[0]]+[v for k in ("original","compiler","go","rustc","driver","out") for v in ("--"+k,str(getattr(a,k)))]
 return ns["main"]()
if __name__=="__main__":sys.exit(main())
