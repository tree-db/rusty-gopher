// Pure retained-source dispatch and operand proof for the exact selected
// Set map witness. No compiler, native or Rust execution. A caller supplies
// a SHA-256 function and the authenticated source/physical evidence objects.
"use strict";
function requireExact(ok, reason) { if (!ok) throw new Error(reason); }
function same(a,b) { return JSON.stringify(a)===JSON.stringify(b); }
function verifyExactDispatch(source, entry, expected) {
    const marker=/^let mut pc: u32 = ([1-9][0-9]*);\nloop \{\nmatch pc \{\n/gm;
    const hits=[...source.matchAll(marker)];
    requireExact(hits.length===1 && Number(hits[0][1])===entry,"different emitted checked dispatch entry");
    const pre=source.slice(0,hits[0].index);
    const lines=pre.split("\n").filter(x=>x.trim()!=="");
    requireExact(lines.length>0 && lines[0].startsWith("pub fn ") && !/\bpc\b/.test(pre) &&
      lines.slice(1).every(x=>/^let mut [A-Za-z0-9_]+(?:\s*: [^;]+)? = [^;]+;$/.test(x)),
      "different bounded ordinary private dispatch prelude");
    const rest=source.slice(hits[0].index+hits[0][0].length);
    const tail='_ => unreachable!("invalid Go IR program counter"),\n}\n}\n}\n';
    requireExact(rest.endsWith(tail),"different emitted default dispatch terminator");
    const body=rest.slice(0,-tail.length);
    const roles=[...body.matchAll(/^([1-9][0-9]*) => \{\n/gm)];
    const ordered=Object.keys(expected).map(Number);
    requireExact(roles.length===ordered.length && roles[0].index===0 &&
      same(roles.map(m=>Number(m[1])),ordered),"different complete emitted physical block dispatch roster");
    for(let i=0;i<roles.length;i++){
        const m=roles[i],id=Number(m[1]),end=i+1<roles.length?roles[i+1].index:body.length;
        const region=body.slice(m.index+m[0].length,end);
        requireExact(region.endsWith("}\n"),"different exact emitted block boundary");
        const actual=region.slice(0,-2).split("\n").filter(x=>x.trim()!=="").map(x=>x.trim());
        requireExact(same(actual,expected[id]),"different exact emitted producer/effect/terminator block "+id);
    }
    return {entry,blocks:ordered,terminators:ordered.map(id=>({block:id,statement:expected[id][expected[id].length-1]}))};
}
function verifyRetainedSet(source, fragment, evidence, sourcePin, sha256) {
    requireExact(typeof sha256==="function" && typeof source==="string" &&
      source===fragment.rust_fragment && sha256(source)===fragment.rust_sha256 &&
      sourcePin.sha256===fragment.rust_sha256 &&
      sourcePin.bytes===source.length && /^[\x00-\x7f]+$/.test(source),
      "different exact retained public emitted source bytes/digest");
    const m=evidence.physical_map,cut=evidence.physical_cut,f=evidence.formal_rows,
       fields=evidence.fields,ret=evidence.returns,counts=evidence.counts,rt=evidence.runtime_map;
    requireExact(same(m,fragment.selected_map_error_abi.selected_map_source) &&
      same([counts.type_rows,counts.blocks,counts.instructions,counts.values,counts.places],[557,7,25,23,17]) &&
      same(counts.operations,rt.operations) && same(rt.exact_call,[7,5]) &&
      same(rt.ordered_nil_targets,m.nil_targets) && same(rt.ordered_absent_targets,m.absent_targets) &&
      same(rt.actual_emitted_jumps,[[3,4],[6,7]]),"different exact earlier checked physical map/effect receipt");
    requireExact(same([m.nil_guard,m.nil_return,m.lookup,m.absent_guard,m.absent_return,m.cut_return,
      m.nil_targets,m.absent_targets],[1,2,4,4,5,7,[2,3],[5,6]]) &&
      same([m.map_value,m.key_value,m.element,m.ok,m.element_local,m.ok_local,
        m.caller_error_load,m.fresh_error_record,m.fresh_error_box,m.fresh_error_inputs,m.fresh_error_keys],
        [6,7,8,9,9,10,4,15,16,[13,14],[[0],[1]]]),
      "different actual bounded selected-map producer and control roles");
    // The prior compiler path proof joins f.Entry to the nil guard and
    // forbids overlapping exclusive continuation paths. Its report does
    // not serialize Entry separately. The seven disjoint checked roles
    // exhaust this exact root, so the entry is derived as nil guard 1;
    // no independent raw Entry-row or general CFG-equivalence claim.
    const exclusive=[m.nil_guard,m.nil_return,m.nil_targets[1],m.absent_guard,
      m.absent_return,m.absent_targets[1],m.cut_return];
    requireExact(same([...new Set(exclusive)].sort((a,b)=>a-b),Array.from({length:counts.blocks},(_,i)=>i+1)),
      "different exhaustive checked role census for entry/jump derivation");
    requireExact(same(f.map(x=>[x.symbol,x.name]),[[2,"s"],[3,"ptr"],[4,"verifyCRC"],[5,"dst"]]) &&
      same(fields.map(x=>[x.name,x.ordinal,x.place]),[["Files",3,7],["FileID",2,9],["FileID",2,13]]) &&
      same(ret.map(x=>[x.block,x.inputs]),[[2,[3,4]],[5,[12,16]],[7,[22,23]]]) &&
      same([cut.block,cut.instruction,cut.receiver_value,cut.method_value,cut.inputs,cut.results,cut.instance,cut.symbol],
        [7,5,17,18,[19,20,21],[22,23],2,11]),"different exact retained formals/field/return/call roles");
    const records=fragment.records;
    const record=name=>{const q=records.filter(x=>x.go_type===name);
      requireExact(q.length===1,"different actual emitted nominal record");return "crate::go_memory_types::"+q[0].rust_name;};
    const errRecord=record("treedb.dev/internal/valuelog.fileNotFoundError");
    const filePtr=fragment.cuts[0].receiver.rust_type, cutName=fragment.cuts[0].rust_name;
    requireExact(filePtr==="crate::go_memory::Ptr<"+record("treedb.dev/internal/valuelog.File")+">" &&
      cutName==="cut_selected_213e9cfaf4fb02d5" && fragment.cuts[0].instance===cut.instance &&
      fragment.cuts[0].symbol===cut.symbol && fragment.selected_map_error_abi.caller_read_trait_method==="read_caller_error" &&
      fragment.selected_map_error_abi.box_record_trait_method==="box_checked_error_record","different retained typed caller cut ABI");
    const keyOps="crate::go_map::KeyOps::new(|_: &u32| {}, |a: &u32, b: &u32| (a == b))";
    const args=fragment.params.map(x=>x.rust_type);
    const expected={
      1:["t_1 = (v_2_g_s).load();","t_2 = (t_1).is_nil();","pc = if t_2 { 2 } else { 3 };"],
      2:["t_3 = false;","t_4 = Cut::read_caller_error();","return (t_3.clone(), t_4.clone());"],
      3:["pc = 4;"],
      4:["t_5 = (v_2_g_s).load();",
         "t_6 = (((t_5).deref_place()).field(3, |v| &v.f_3_g_Files, |v| &mut v.f_3_g_Files)).load();",
         "t_7 = ((v_3_g_ptr).field(2, |v| &v.f_2_g_FileID, |v| &mut v.f_2_g_FileID)).load();",
         "{ let (__rg_value, __rg_ok) = (t_6).lookup(&(t_7), &("+keyOps+")); t_8 = __rg_value; t_9 = __rg_ok; }",
         "v_9_g_f = crate::go_memory::Place::new(<"+filePtr+">::default());",
         "v_10_g_ok = crate::go_memory::Place::new(<bool>::default());",
         "(v_9_g_f).store((t_8).clone());","(v_10_g_ok).store((t_9).clone());",
         "t_10 = (v_10_g_ok).load();","t_11 = !t_10;","pc = if t_11 { 5 } else { 6 };"],
      5:["t_12 = false;","t_13 = ((v_3_g_ptr).field(2, |v| &v.f_2_g_FileID, |v| &mut v.f_2_g_FileID)).load();",
         "t_14 = true;","t_15 = { let mut __rg_composite: "+errRecord+" = Default::default(); __rg_composite.f_0_g_id = (t_13).clone(); __rg_composite.f_1_g_inSnapshot = (t_14).clone(); crate::go_memory::Ptr::new(__rg_composite) };",
         "t_16 = Cut::box_checked_error_record(t_15.clone());","return (t_12.clone(), t_16.clone());"],
      6:["pc = 7;"],
      7:["t_17 = (v_9_g_f).load();",
         "t_18 = { let _g_receiver = t_17.clone(); crate::go_callable::Func::new(move |(_g_arg_0, _g_arg_1, _g_arg_2): ("+args.join(", ")+")| Cut::"+cutName+"(_g_receiver.clone(), _g_arg_0, _g_arg_1, _g_arg_2)) };",
         "t_19 = (v_3_g_ptr).load();","t_20 = (v_4_g_verifyCRC).load();","t_21 = (v_5_g_dst).load();",
         "{ let (_g_call_result_0, _g_call_result_1) = t_18.call_or((t_19.clone(), t_20.clone(), t_21.clone()), crate::go_callable::nil_call);",
         "t_22 = _g_call_result_0;","t_23 = _g_call_result_1;","}","return (t_22.clone(), t_23.clone());"],
    };
    const proof=verifyExactDispatch(source,m.nil_guard,expected);
    const scalarValues=[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23];
    requireExact(scalarValues.every(i=>Object.values(expected).flat().some(x=>new RegExp("\\bt_"+i+"\\b").test(x))),
      "different exact complete retained SSA marker roster");
    return {...proof,actual_source_pin:sourcePin,physical_instruction_census:counts.instructions,
      checked_emitted_ssa_marker_count:scalarValues.length,checked_entry_is_derived_from_exclusive_paths_not_serialized:true,
      all_emitted_block_statements_and_terminators_exact:true,source_only:true};
}
function copiedProducerControls(source,fragment,evidence,pin,sha256){
    verifyRetainedSet(source,fragment,evidence,pin,sha256);
    const controls={
      entry:["let mut pc: u32 = 1;","let mut pc: u32 = 7;"],
      jump_nil:["pc = 4;","pc = 5;"],
      jump_present:["pc = 7;","pc = 2;"],
      nil_receiver_producer:["t_1 = (v_2_g_s).load();","t_1 = Default::default();"],
      nil_predicate:["t_2 = (t_1).is_nil();","t_2 = false;"],
      map_producer:["t_6 = (((t_5).deref_place()).field(3, |v| &v.f_3_g_Files, |v| &mut v.f_3_g_Files)).load();","t_6 = Default::default();"],
      key_producer:["t_7 = ((v_3_g_ptr).field(2, |v| &v.f_2_g_FileID, |v| &mut v.f_2_g_FileID)).load();","t_7 = 0u32;"],
      absent_predicate:["t_11 = !t_10;","t_11 = false;"],
      early_nil_false:["t_3 = false;","t_3 = true;"],
      early_absent_false:["t_12 = false;","t_12 = true;"],
      fresh_key:["t_13 = ((v_3_g_ptr).field(2, |v| &v.f_2_g_FileID, |v| &mut v.f_2_g_FileID)).load();","t_13 = 0u32;"],
      fresh_snapshot_bool:["t_14 = true;","t_14 = false;"],
    };
    const result={};
    for(const [name,[old,want]] of Object.entries(controls)){
      requireExact(source.split(old).length===2,"different exact copied producer control site "+name);
      const changed=source.replace(old,want),digest=sha256(changed);
      requireExact(digest!==pin.sha256,"different copied source mutation digest");
      const counterfeit={...fragment,rust_fragment:changed,rust_sha256:digest};
      let rejected=false;
      try{verifyRetainedSet(changed,counterfeit,evidence,{bytes:changed.length,sha256:digest},sha256);}
      catch(e){requireExact(/^different emitted checked dispatch entry$|^different exact emitted producer\/effect\/terminator block [1-7]$/.test(e.message),"different copied semantic control rejection "+name+": "+e.message);rejected=true;}
      requireExact(rejected,"accepted copied changed producer/entry/jump "+name);
      result[name]={rejected:true,changed_sha256:digest};
    }
    return result;
}
if(typeof module!=="undefined")module.exports={verifyExactDispatch,verifyRetainedSet,copiedProducerControls};
