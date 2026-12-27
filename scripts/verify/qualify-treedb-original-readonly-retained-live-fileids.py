# Draft only. Exact original writer provenance and immutable restore; never run
# old source, native binary/storage writer, or earlier Rust.
import ast, errno, hashlib, io, json, os, stat, struct, zipfile
from pathlib import Path, PurePosixPath
def need(ok,why):
    if not ok:raise ValueError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def git_blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
WRITER=(17790590179,23347868,"90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6")
FREEZE=(3291,"c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005")
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
SOURCE_PINS={
 "engine/db/db.go":"37772b97289aee6030cc6ccb61895fc3e8a92eb5",
 "engine/db/open_readonly.go":"2e37bdfdc3069a051d6b6fef8dbb04d4211be7d2",
 "engine/db/maintenance_reachability.go":"bc282aef646e51a73cbfed5f787d8fa6ae37e5e3",
 "engine/db/maintenance_roots.go":"e9089f240a3d4b15830c21d0d81c8acd5ad65736",
 "engine/db/leaf_generation_manifest.go":"ed2dfe8d79349fcd3d42c7cdd7f91852afd4b0f8",
 "engine/db/durable_primary_runtime_v5.go":"9b0c977d5fcf122bf239cc2d7ca2432d8048e161",
 "internal/lockfile/lockfile.go":"932664fc861cd6303448f2a3595eb17720479349",
 "internal/valuelog/vptr_summary.go":"0b2720966b72bc39300b9f573d246348a455c1a4",
 "internal/valuelog/errors.go":"a00f686c58a5a464158109f92e87cf5ef696860e",
}
def regular(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical regular path")
    return p.read_bytes()
def prior_constant(repo,path,expected_sha,name):
    raw=regular(repo/path);need((sha(raw) if len(expected_sha)==64 else git_blob(raw))==expected_sha,"different exact prior proof source")
    ast_root=ast.parse(raw);rows=[n.value for n in ast_root.body if isinstance(n,ast.Assign) and len(n.targets)==1 and isinstance(n.targets[0],ast.Name) and n.targets[0].id==name]
    need(len(rows)==1,"different exact static custody constant")
    return ast.literal_eval(rows[0])
def exact_writer_roster(repo):
    root_path="scripts/verify/capture-treedb-root-record-native-baseline.py"
    root_sha="02c04efd98f28af77364cbf524fe9bb7904830524b5156fe9b6c50c334ed55ce"
    full_path="scripts/verify/capture-treedb-original597-full-readonly-native.py"
    FULL_SHA="a8b594fd781bad939a1a7baef6a7ea90dde18294"
    pins=prior_constant(repo,full_path,FULL_SHA,"DB_PINS")
    dirs=prior_constant(repo,full_path,FULL_SHA,"DB_DIRS")
    members=prior_constant(repo,root_path,root_sha,"WRITER_MEMBERS")
    need(len(pins)==11 and dirs==["column_assets","leaf_vlog","value_vlog","wal"] and len(members)==59,"different exact prior complete writer roster controls")
    return pins,dirs,members
def checked_permissions():
    caps=[s.split()[1] for s in Path("/proc/self/status").read_text().splitlines() if s.startswith("CapEff:")]
    need(len(caps)==1 and os.getuid()>0 and os.geteuid()==os.getuid() and int(caps[0],16)&((1<<1)|(1<<2))==0,
         "native execution requires actual unprivileged physical permission checks")
    return {"uid":os.getuid(),"euid":os.geteuid(),"cap_eff":caps[0],"dac_override":False,"dac_read_search":False}
def exact_physical_census(root,db_pins,dirs):
    out={};found_dirs=[]
    for p in root.rglob("*"):
        n=p.relative_to(root).as_posix();st=p.lstat()
        if stat.S_ISDIR(st.st_mode):
            need(n in dirs and stat.S_IMODE(st.st_mode)==0o500 and st.st_uid==os.getuid(),"different exact readonly directory")
            found_dirs.append(n)
        else:
            need(n in db_pins and stat.S_ISREG(st.st_mode) and st.st_nlink==1 and st.st_uid==os.getuid(),"different exact readonly regular file")
            raw=regular(p);expected=db_pins[n]
            need((len(raw),sha(raw),stat.S_IMODE(st.st_mode))==tuple(expected),"different exact retained physical file")
            out[n]={"bytes":len(raw),"sha256":sha(raw),"mode":stat.S_IMODE(st.st_mode)}
    need(set(out)==set(db_pins) and sorted(found_dirs)==dirs and stat.S_IMODE(root.lstat().st_mode)==0o500,"different complete immutable fixture")
    return {"files":out,"directories":sorted(found_dirs),"root_mode":0o500}
def restore_fixture(repo,writer,private):
    raw=regular(writer);need((len(raw),sha(raw))==WRITER[1:],"different exact prior writer ZIP")
    db_pins,dirs,members=exact_writer_roster(repo)
    root=private/"database";root.mkdir(mode=0o700)
    for n in dirs:(root/n).mkdir(mode=0o700)
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows={}
        for i in z.infolist():
            n=i.filename
            need(n and n==i.orig_filename and n not in rows and not PurePosixPath(n).is_absolute() and ".." not in PurePosixPath(n).parts and "\\" not in n and not i.flag_bits&1 and not i.is_dir() and stat.S_IFMT(i.external_attr>>16) in (0,stat.S_IFREG),"different exact writer regular archive path")
            rows[n]=i
        need(set(rows)==set(members) and sum(i.file_size for i in rows.values())==sum(v[0] for v in members.values()),"different exact old archive member roster/expanded size")
        def take(name,p):
            i=rows[name];need(i.file_size==p[0],"different retained member extent")
            b=z.read(i);need((len(b),sha(b))==tuple(p[:2]),"different retained member bytes")
            return b
        fr=take("FROZEN-ORIGINAL-597.json",FREEZE);freeze=json.loads(fr)
        need(freeze["schema"]=="treedb-original-597-frozen-writer/v1" and freeze["original_commit"]==ORIGINAL and freeze["original_tree"]==ORIGINAL_TREE and freeze["actual_database_directories"]==dirs and freeze["actual_database"]=={n:{"bytes":p[0],"sha256":p[1]} for n,p in db_pins.items()} and freeze["one_targeted_native_writer"] is True and freeze["native_reader_execution"] is False,"different original freeze closure")
        need(json.loads(take("run-native-writer.status.json",members["run-native-writer.status.json"]))["exit"]==0,"different actual historical writer success status")
        for n,p in db_pins.items():
            b=take("database/"+n,p)
            q=root/n
            need(stat.S_IFMT(rows["database/"+n].external_attr>>16)==stat.S_IFREG and stat.S_IMODE(rows["database/"+n].external_attr>>16)==p[2],"different original archived file mode")
            with q.open("xb") as f:f.write(b)
            q.chmod(p[2])
    for n in dirs:(root/n).chmod(0o500)
    root.chmod(0o500)
    before=exact_physical_census(root,db_pins,dirs)
    return root,before,db_pins,dirs
def scratch_write_refusal(private):
    scratch=private/"separate-permission-control";scratch.mkdir(mode=0o700)
    control=scratch/"readonly";control.write_bytes(b"immutable-control");control.chmod(0o400)
    scratch.chmod(0o500);before=pin(regular(control))
    for fn in (lambda:os.open(control,os.O_WRONLY),lambda:os.open(scratch/"new",os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)):
        try:
            fd=fn()
        except PermissionError as e:
            need(e.errno in (errno.EACCES,errno.EPERM),"different isolated access rejection")
        else:
            os.close(fd);raise ValueError("isolated permissions do not prevent write access")
    need(pin(regular(control))==before and not (scratch/"new").exists(),"different separate refusal control contents")
    return {"existing_file_write_rejected":True,"new_file_create_rejected":True}
ROOT_PROOF=(17850994220,278433,"835787b7e776a5e4728588337599e40b7aba2f56cf5d0783f0cf5025f80c4a4c")
def retained_selected_root(path):
    raw=regular(path);need((len(raw),sha(raw))==ROOT_PROOF[1:],"different actual earlier selected-root proof")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows={};total=0
        for i in z.infolist():
            n=i.filename;need(n==i.orig_filename and n not in rows and not PurePosixPath(n).is_absolute() and ".." not in PurePosixPath(n).parts and "\\" not in n and not i.flag_bits&1,"different retained selected-root member")
            need(stat.S_IFMT(i.external_attr>>16) in ((0,stat.S_IFDIR) if i.is_dir() else (0,stat.S_IFREG)),"different retained selected-root physical member")
            rows[n]=i;total+=i.file_size;need(len(rows)<=128 and total<=16<<20,"different retained selected-root bound")
        def data(n):
            i=rows[n];need(not i.is_dir() and i.file_size<=2<<20,"different retained selected-root member extent")
            return z.read(i)
        b=data("RESULT.json");r=json.loads(b)
        need(r["schema"]=="original597-actual-selected-root-stored-pointer-scans/v1" and r["status"]=="PASS" and r["root_selection"] is True and r["root_prior_authenticated_v1_closure"] is True and r["database_open"] is False and r["native_execution"] is False,"different exact prior selected-root result")
        p=r["profiles"];need([x["mode"] for x in p]==["debug","release"],"different exact prior selected-root profiles")
        streams=[]
        for x in p:
            a=data(x["mode"]+"-actual-selected-root-scans.stdout")
            e=data(x["mode"]+"-actual-selected-root-scans.stderr")
            need(pin(a)==x["actual_output"] and e==b"root selected scans 2388 stored leaf reads 16 stored value reads 1192\n" and x["actual_logical_scan_rows"]==2388 and x["actual_leaf_ptr_reads"]==16 and x["actual_stored_value_ptr_reads"]==1192 and x["checksum_settings"]==[True,False],"different actual retained profile output")
            streams.append(a)
        need(streams[0]==streams[1],"different retained selected-root debug/release result")
    stream=streams[0].splitlines();row=stream[0].split(b"\t")
    need(row[0]==b"root" and len(row)==9 and list(map(int,row[1:6]))==[1,2,11,9,3],"different actual selected V1 roots")
    child=[]
    for line in stream[1:5]:
        p=line.split(b"\t");need(p[0]==b"child" and len(p)==7,"different actual selected child row")
        fid,off,hint,sub,length=map(int,p[1:6]);child.append({"file_id":fid,"offset":off,"hint":hint,"sub":sub,"length":length,"key_hex":p[6].decode("ascii")})
    need([(x["file_id"],x["offset"],x["hint"],x["sub"]) for x in child]==[(0xff800001,4,0x40000e02,0),(0xff800001,3594,0x40000c02,0),(0xff800001,6672,0x40000bef,0),(0xff800001,9731,0x4000090e,0)],"different actual stored child pointers")
    need(len(stream)==2393,"different complete retained root logical stream")
    return {"result":pin(b),"actual_prior_stream":pin(streams[0]),"root":list(map(int,row[1:])), "children":child}

# Draft native runner. Parent final exact evidence pins later.
import argparse, subprocess, tempfile, types, zlib
NATIVE_SCRIPT="scripts/verify/qualify-treedb-valuelog-file-summary-read-native-reference.py"
NATIVE_BLOB="eb8510a12a3491d13abec4197e02d6cea8a43c8a"
HYBRID_SCRIPT="scripts/verify/qualify-treedb-valuelog-file-summary-read-hybrid-runtime.py"
HYBRID_BLOB="aa9971d9db6748df6a3e01b47a62b9cec6afa095"
COMMAND="cmd/rg-original-readonly-reachability-probe/main.go"
GO_SOURCE="package main\n\nimport (\n    \"context\"\n    \"encoding/json\"\n    \"errors\"\n    \"fmt\"\n    \"os\"\n    \"sort\"\n    \"time\"\n\n    engine \"treedb.dev/engine/db\"\n    \"treedb.dev/engine/page\"\n    \"treedb.dev/internal/valuelog\"\n)\n\ntype setRow struct {\n    Role string\n    Found bool\n    ErrorType, ErrorText string\n    CorruptIdentity, FileNotFoundIdentity, FileNotFoundMatch, DistinctFresh bool\n}\ntype reachRow struct {\n    Mode string\n    Opened, Closed bool\n    IDs []uint32\n    Stats engine.RetainedValueLogLiveIDScanStats\n    Error string\n}\nfunc main() {\n    if len(os.Args)!=2 { panic(\"need exact one immutable input directory\") }\n    enc:=json.NewEncoder(os.Stdout);enc.SetEscapeHTML(false)\n    // These controls do not open or mutate a database or invoke a successful\n    // File reader. They distinguish actual nil receiver, map miss, and a\n    // present map key whose value is the nil File.\n    id:=uint32(0xff800001)\n    ptr:=page.ValuePtr{Offset:4,Length:page.ValuePtrMarkGrouped(3586,0),FileID:id}\n    var nilSet *valuelog.Set\n    emptySet:=&valuelog.Set{Files:map[uint32]*valuelog.File{}}\n    presentNil:=&valuelog.Set{Files:map[uint32]*valuelog.File{id:nil}}\n    for _,c:=range []struct{role string;s *valuelog.Set}{{\"nil-set\",nilSet},{\"missing-key\",emptySet},{\"present-nil-file\",presentNil}} {\n        dst:=&valuelog.LeafFrameValuePtrSummary{K:19}\n        found,err:=c.s.ReadLeafFrameValuePtrSummary(ptr,true,dst)\n        found2,err2:=c.s.ReadLeafFrameValuePtrSummary(ptr,true,dst)\n        if found||found2||err==nil||err2==nil||dst.K!=19 { panic(\"different actual Set control state\") }\n        row:=setRow{Role:c.role,Found:found,ErrorType:fmt.Sprintf(\"%T\",err),ErrorText:err.Error(),\n            CorruptIdentity:err==valuelog.ErrCorrupt,FileNotFoundIdentity:err==valuelog.ErrFileNotFound,\n            FileNotFoundMatch:errors.Is(err,valuelog.ErrFileNotFound),DistinctFresh:err!=err2}\n        if e:=enc.Encode(row);e!=nil {panic(e)}\n        switch c.role{\n        case \"nil-set\": if !row.CorruptIdentity||row.FileNotFoundMatch||row.DistinctFresh {panic(\"different nil Set singleton\")}\n        case \"missing-key\": if row.CorruptIdentity||row.FileNotFoundIdentity||!row.FileNotFoundMatch||!row.DistinctFresh||row.ErrorText!=\"valuelog file 4286578689 not found in snapshot\" {panic(\"different missing Set map key\")}\n        case \"present-nil-file\": if row.CorruptIdentity||row.FileNotFoundMatch||!row.DistinctFresh||row.ErrorText!=\"valuelog: nil file\" {panic(\"different present nil File\")}\n        }\n    }\n    for _,p:=range []struct{name string; integrity engine.IntegrityMode}{\n        {\"verify\",engine.IntegrityVerify},{\"skip-value-log-checksums\",engine.IntegritySkipChecksums},\n    } {\n        row:=reachRow{Mode:p.name,IDs:[]uint32{}}\n        db,err:=engine.Open(engine.Options{Dir:os.Args[1],ReadOnly:true,VerifyOnRead:true,\n            ValueLog:engine.ValueLogOptions{ReadIntegrity:p.integrity}})\n        if err!=nil {row.Error=err.Error();_ = enc.Encode(row);panic(err)}\n        row.Opened=true\n        ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second)\n        ids,stats,scanErr:=db.CollectRetainedValueLogLiveIDs(ctx,nil)\n        cancel()\n        closeErr:=db.Close()\n        row.Closed=closeErr==nil\n        row.Stats=stats\n        if scanErr!=nil||closeErr!=nil {row.Error=errors.Join(scanErr,closeErr).Error();_ = enc.Encode(row);panic(row.Error)}\n        for id:=range ids {row.IDs=append(row.IDs,id)}\n        sort.Slice(row.IDs,func(i,j int)bool{return row.IDs[i]<row.IDs[j]})\n        if e:=enc.Encode(row);e!=nil {panic(e)}\n    }\n}\n".encode()
def write(p,b):
    with p.open("xb") as f:f.write(b)
def definitions(repo,p,pin):
    raw=regular(repo/p);need(git_blob(raw)==pin,"different exact authenticated prior definitions")
    ns={"__name__":"retained_source_definitions_only","__file__":str(repo/p)}
    exec(compile(raw,str(repo/p),"exec"),ns,ns)
    return ns
def execute(stage,name,argv,cwd,env,timeout):
    command=[str(x) for x in argv];write(stage/(name+".request.json"),(json.dumps({"argv":command,"cwd":str(cwd),"timeout":timeout},sort_keys=True)+"\n").encode())
    try:r=subprocess.run(command,cwd=cwd,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout,check=False)
    except subprocess.TimeoutExpired as e:
        out=e.output or b"";err=e.stderr or b""
        write(stage/(name+".stdout"),out);write(stage/(name+".stderr"),err)
        write(stage/(name+".status.json"),(json.dumps({"timed_out":True,"stdout":pin(out),"stderr":pin(err)},sort_keys=True)+"\n").encode())
        raise
    write(stage/(name+".stdout"),r.stdout);write(stage/(name+".stderr"),r.stderr)
    write(stage/(name+".status.json"),(json.dumps({"status":r.returncode,"stdout":pin(r.stdout),"stderr":pin(r.stderr)},sort_keys=True)+"\n").encode())
    return r
def build_native(stage,private,source,go,old,source_receipt):
    work=private/"work";work.mkdir()
    for n in ("home","gopath","gocache","gomodcache","tmp"):(work/n).mkdir()
    env={"PATH":os.environ["PATH"],"HOME":str(work/"home"),"GOPATH":str(work/"gopath"),"GOCACHE":str(work/"gocache"),"GOMODCACHE":str(work/"gomodcache"),"TMPDIR":str(work/"tmp"),"GOTMPDIR":str(work/"tmp"),
       "GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOTELEMETRY":"off",
       "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"","LC_ALL":"C","TZ":"UTC"}
    keys=["GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOTOOLCHAIN","GOPROXY","GOSUMDB","GOWORK","GOENV"]
    profile=execute(stage,"profile",[go,"env","-json",*keys],source,env,120)
    expected={"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOPROXY":"off","GOSUMDB":"off","GOWORK":"off","GOENV":""}
    need(profile.returncode==0 and not profile.stderr and json.loads(profile.stdout)==expected,"different exact authorized native profile")
    setup=dict(env,GOPROXY="https://proxy.golang.org",GOSUMDB="sum.golang.org")
    downloaded=execute(stage,"cache",[go,"mod","download","-json"],source,setup,900)
    need(downloaded.returncode==0,"different pinned Go module download")
    pins={tuple(s.split()) for s in regular(source/"go.sum").decode().splitlines()};rows=[]
    for x in old["stream_json"](downloaded.stdout):
        path,v=x.get("Path"),x.get("Version")
        need(isinstance(path,str) and isinstance(v,str) and not x.get("Error"),"different actual module pin")
        for f,k,ver in (("Zip","Sum",v),("GoMod","GoModSum",v+"/go.mod")):
            d=x.get(k)
            if x.get(f) or d:need(isinstance(d,str) and (path,ver,d) in pins,"actual module receipt absent original go.sum")
        rows.append({"path":path,"version":v,"sum":x.get("Sum",""),"go_mod_sum":x.get("GoModSum","")})
    old["full_custody"](source,source_receipt)
    exe=work/"native-original-readonly-reachability"
    b=execute(stage,"native-build",[go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",exe,"./cmd/rg-original-readonly-reachability-probe"],source,env,1200)
    need(b.returncode==0 and exe.is_file(),"actual original read-only API native build refused")
    old["full_custody"](source,source_receipt)
    return exe,env,{"profile":expected,"cache_modules":rows,"binary":pin(regular(exe))}
def predict_native(repo,root,writer,selected):
    old=definitions(repo,NATIVE_SCRIPT,NATIVE_BLOB)
    # Prior definitions only parse exact writer artifact/CRC; no native execution.
    leaf,physical=old["writer_records"](writer)
    need(leaf==regular(root/"leaf_vlog/value-l255-000001.log"),"different actual selected source leaf bytes")
    h=definitions(repo,HYBRID_SCRIPT,HYBRID_BLOB)
    logical=[h["actual_trailer_logical"](leaf,x) for x in physical]
    need([len(x["Arena"]) for x in logical]==[79,80,79,60] and all(x["K"]==1 and len(x["Entries"])==len(x["IDs"])==1 and x["Entries"][0]["SubIndex"]==0 for x in logical),"different actual authentic selected summary census")
    actual_ids=sorted({p["FileID"] for x in logical for p in x["Arena"]})
    need(actual_ids==[0x80000001],"different actual ordinary summary file IDs")
    index=regular(root/"index.db")
    def valid_page(b,id):
        return len(b)==4096 and struct.unpack_from("<Q",b)[0]==id and zlib.crc32(b[:8]+bytes(4)+b[12:])==struct.unpack_from("<I",b,8)[0]
    def page(id):
        b=index[id*4096:(id+1)*4096];need(valid_page(b,id),"different actual index page ID/CRC")
        return b
    root_id=selected["root"][2];root_record=page(root_id)
    need(struct.unpack_from("<QQ",root_record,48)==tuple(selected["root"][3:5]),"different physical selected root records")
    corrupt=bytearray(root_record);corrupt[-1]^=1
    page_crc_controls={"actual_selected_page_valid":valid_page(root_record,root_id),
                       "copied_corrupted_page_refused":not valid_page(bytes(corrupt),root_id),
                       "copied_wrong_lane_refused":zlib.crc32(root_record[:8]+bytes([92,48])*4+root_record[12:])!=struct.unpack_from("<I",root_record,8)[0]}
    need(all(page_crc_controls.values()),"different independent copied page CRC controls")
    # The independently retained selected root evidence gives actual primary
    # user/system roots. Report actual system-root physical type/count rather
    # than assuming empty system content; exact expected ordinary set uses
    # selected authentic summary IDs and the only physically retained
    # ordinary segment, no collection or protected root is supplied.
    system=page(selected["root"][4])
    empty_system=(struct.unpack_from("<H",system,12)[0]&0xf)==4 and struct.unpack_from("<H",system,14)[0]==0
    # The original scan counts every payload record on fallback, versus
    # len(SubIndexPtrs) for a complete summary. With an authenticated empty
    # system root there are no extra roots/records; the exact 298 count
    # independently distinguishes four summary reads from 597 payload rows.
    return {"expected_ordinary_file_ids":actual_ids,"nested_value_pointer_rows":sum(len(x["Arena"]) for x in logical),
            "physical_summary_pointers":[len(x["Arena"]) for x in logical],"index_page_crc_controls":page_crc_controls,"empty_system_root":empty_system,"expected_summary_records_if_empty_system":298 if empty_system else None,"system_root_page":{"type":struct.unpack_from("<H",system,12)[0],"count":struct.unpack_from("<H",system,14)[0],"pin":pin(system)},
            "actual_prior_stored_children":selected["children"],"primary_leaf_file_excluded_by_original_collectors":0xff800001}
def verify_actual(raw,prediction):
    actual=[json.loads(line) for line in raw.splitlines()]
    need(len(actual)==5,"different actual bounded native map/control+scan result census")
    # All six actual original Set calls happened as independent repeated
    # identity observations; only three row summaries are published.
    expect=[("nil-set",True,False,False),("missing-key",False,True,True),("present-nil-file",False,False,True)]
    for r,(role,corrupt,missing,fresh) in zip(actual[:3],expect):
        need(r["Role"]==role and r["Found"] is False and r["CorruptIdentity"] is corrupt and r["FileNotFoundIdentity"] is False and r["FileNotFoundMatch"] is missing and r["DistinctFresh"] is fresh,"different actual Set map identity/refusal")
    modes=["verify","skip-value-log-checksums"]
    for r,mode in zip(actual[3:],modes):
        need(r["Mode"]==mode and r["Opened"] is True and r["Closed"] is True and r["Error"]=="" and r["IDs"]==prediction["expected_ordinary_file_ids"],"different native actual original read-only retained live IDs")
        s=r["Stats"];need(s["FromTracker"] is False and type(s["NestedValuePointers"]) is int and s["NestedValuePointers"]==prediction["nested_value_pointer_rows"] and s["ValuePointerRecords"]>=s["NestedValuePointers"] and s["OuterLeafRecords"]==4 and s["OuterLeafBytes"]==4*4096,"different native actual summary reachability work")
    need(actual[3]["Stats"]==actual[4]["Stats"] and actual[3]["IDs"]==actual[4]["IDs"],"different actual original checksum profile reachability")
    if prediction["empty_system_root"]:
        need(actual[3]["Stats"]["Records"]==prediction["expected_summary_records_if_empty_system"],"different exact summary-only record count in selected empty-system-root scope")
    return {"actual_set_map_rows":actual[:3],"actual_original_public_api_rows":actual[3:],"actual_original_set_control_calls":6,"actual_original_public_api_calls":2,"native_transcript":{"bytes":len(raw),"sha256":sha(raw)},"summary_path_discriminated_by_public_record_count":prediction["empty_system_root"]}
def main():
    ap=argparse.ArgumentParser()
    for n in ("writer","selected-root","source","go","out"):ap.add_argument("--"+n,required=True)
    a=ap.parse_args();repo=Path(__file__).resolve(strict=True).parents[2];source=Path(a.source);go=Path(a.go);out=Path(a.out)
    need(source.is_absolute() and source.resolve(strict=True)==source and source.is_dir() and go.is_absolute() and go.resolve(strict=True)==go and out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_relative_to(source),"different exact disjoint native proof scope")
    permissions=checked_permissions()
    stage=Path(tempfile.mkdtemp(prefix=".reachability-proof-",dir=out.parent))
    private=Path(tempfile.mkdtemp(prefix=".reachability-private-",dir=out.parent))
    native_started=False;root=None;before=None;db_pins=None;dirs=None
    scope={"original_writer_reexecuted":False,"old_original_native_reader_reexecuted":False,"old_source_compiler_reexecuted":False,"rust_built_or_executed":False,"encrypted_or_remote_branches":False,"compaction_or_write_api_called":False,"full_original_application_execution_claim":False,"production_database_accessed":False}
    try:
        control=scratch_write_refusal(private)
        root,before,db_pins,dirs=restore_fixture(repo,Path(a.writer),private)
        selected=retained_selected_root(Path(a.selected_root))
        predicted=predict_native(repo,root,Path(a.writer),selected)
        receipt={"permissions":permissions,"scratch_permission_control":control,"before":before,"actual_prior_selected_root":selected,"independent_prediction":predicted}
        write(stage/"INPUT-RECEIPT.json",(json.dumps(receipt,sort_keys=True,indent=2)+"\n").encode())
        old=definitions(repo,NATIVE_SCRIPT,NATIVE_BLOB)["source_definitions"](repo)
        old["STATUS"]=b"?? "+COMMAND.encode()+b"\n";old["ADDITIONS"]={COMMAND:GO_SOURCE}
        orig=old["original_receipt"](source)
        need(old["git"](source,"status","--porcelain=v1","--untracked-files=all")==b"","original source not clean")
        source_controls={}
        for n,expected in SOURCE_PINS.items():
            b=regular(source/n);need(git_blob(b)==expected,"different exact pinned readonly path source")
            source_controls[n]={"git_blob":expected,**pin(b)}
        cmd=source/COMMAND;need(not cmd.parent.exists(),"different fresh native command path")
        cmd.parent.mkdir();write(cmd,GO_SOURCE);old["full_custody"](source,orig)
        exe,env,toolchain=build_native(stage,private,source,go,old,orig)
        need(exact_physical_census(root,db_pins,dirs)==before,"different read-only physical input before execution")
        native_started=True
        r=execute(stage,"native",[exe,root],private,env,120)
        after=exact_physical_census(root,db_pins,dirs)
        need(after==before,"different exact immutable physical fixture after native execution")
        need(r.returncode==0 and not r.stderr and len(r.stdout)<=65536,"actual original native reachability API run refused")
        actual=verify_actual(r.stdout,predicted)
        old["full_custody"](source,orig)
        need(all(git_blob(regular(source/n))==p for n,p in SOURCE_PINS.items()),"different original native API source after execution")
        result={"schema":"rg-original-readonly-retained-live-fileids-native/v1","outcome":"original_public_readonly_retained_live_fileids_native_reference","input_receipt":pin(regular(stage/"INPUT-RECEIPT.json")),"after":after,"source":orig,"exact_actual_api_source":source_controls,"authored_command":pin(GO_SOURCE),"toolchain":toolchain,"actual":actual,"one_native_process":True,"read_only_open_close_each_profile":True,"persisted_database_bytes_or_modes_modified":False,**scope}
        expected={"INPUT-RECEIPT.json",*{tag+"."+ext for tag in ("profile","cache","native-build","native") for ext in ("request.json","stdout","stderr","status.json")}}
        need({p.name for p in stage.iterdir()}==expected and all(stat.S_ISREG(p.lstat().st_mode) for p in stage.iterdir()),"different exact compact public receipt roster")
        write(stage/"RESULT.json",(json.dumps(result,sort_keys=True,indent=2)+"\n").encode())
        digest=sha(regular(stage/"RESULT.json"));stage.rename(out);print(json.dumps({"result_sha256":digest,**result},sort_keys=True))
    except Exception as e:
        unchanged=None
        if root is not None and before is not None:
            try:unchanged=exact_physical_census(root,db_pins,dirs)==before
            except Exception:unchanged=False
        refused={"outcome":"actual_original_readonly_reachability_refused","first_reason":str(e),"one_native_process_started":native_started,"immutable_input_unchanged":unchanged,**scope}
        if not (stage/"RESULT.json").exists():write(stage/"RESULT.json",(json.dumps(refused,sort_keys=True)+"\n").encode())
        if not out.exists() and not out.is_symlink():stage.rename(out)
        print(json.dumps(refused,sort_keys=True));raise
if __name__=="__main__":main()
