#!/usr/bin/env python3
"""Restore actual original candidate source/ELF/input custody; never run native."""
import os
from pathlib import Path
import types
import zipfile

NATIVE_ARTIFACT=(59461154,"e8b428cf32ee60122f8788e3a48c1d62cbab310b435e9750961a144f4c544134")
NATIVE_COUNT=3160
NATIVE_EXPANDED=162843568
WORK=Path("/home/runner/work/_temp/tree-db-root-record-native-proof")
PINS={
  "ROOT-RECORD-NATIVE-BASELINE.json": [
    2683,
    "20c2d01dc64fa0ded4061e4b94637595469c5225d9c23fd12f0264f563999e96"
  ],
  "ROOT-RECORD-NATIVE-TRANSCRIPT-PROOF.json": [
    3705,
    "23a1e72c9da0151fe16ed9ace68e9111afee4e0f7d060e323dd4128b0ecf7fdd"
  ],
  "ACTUAL-ROOT-RECORD-SOURCE-ANCHORS.json": [
    1289,
    "2fbffc558f656182fa73158fe6f5731812f338185d8eaa7da177139012251257"
  ],
  "LICENSE-TreeDB": [
    1071,
    "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb"
  ],
  "freeze/ROOT-RECORD-INPUT-FREEZE.json": [
    3644,
    "fa365f3c5bbe9a80cf5e085b7527ed59b85bbe3f8324d53a6222862790d44b3d"
  ],
  "freeze/candidate-slot-0-record-5.bin": [
    4096,
    "2ad0638dab902a8907b1536bfe74b38028d829d9adbd5e6e7516b1e24d3c16df"
  ],
  "freeze/candidate-slot-1-record-11.bin": [
    4096,
    "06794a37d62ea2c300c3ee31c2573c828c38c8f75620904d3eb7ef403236c40e"
  ],
  "freeze/prior-meta/reader-proof/native-reference.stderr": [
    2703,
    "cfad076e3006b28aa68ed40349db63362fa1be3ac23554d07a58d5e695c7dc35"
  ],
  "oracle-input/index.db": [
    262144,
    "d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931"
  ],
  "authored-source/cmd/page_root_record_probe/main.go": [
    270,
    "3527d69f7551dfdaaeaaf5866260f96fa275320863612b30c0c7b3aba69fdf54"
  ],
  "authored-source/readonly/zz_go2rust_root_record_probe.go": [
    3134,
    "ced0cf869eab135422de3389361f179b4f6e7b865a6c668c16fb5361ab5322c1"
  ],
  "reader-proof/native-artifact.json": [
    1102,
    "77ea0ca0c23423047fa391d9cf1ef50ef39bbfa5cd2f0180f97d8f769597fbb4"
  ],
  "reader-proof/source.json": [
    1227517,
    "7f9e5da0380be010d7a76382c59a1ff4b968a9c6b9ad63d9fb4191ef7b1cd8d8"
  ],
  "reader-proof/selection.stdout": [
    440632,
    "d6919f76d4eece9b07c7f71861ef9d05cedce1ea041c50cfa65a6d5abbeafc99"
  ],
  "reader-proof/selection-before.stdout": [
    451451,
    "4a41910df2c34840daa78ed4bd68978ab7905ea80e263133bbc807d520d03dff"
  ],
  "reader-proof/native.bin": [
    3433092,
    "a4fb66834613e3075dbff3cd3a7ea4066c81b92906967003b71605f550e01fc7"
  ],
  "reader-proof/build-receipt.json": [
    928554,
    "3a2b5e37a72cf717689a03c935f4c63c8049c05d8655771602ebd215da7996b8"
  ],
  "reader-proof/build.status.json": [
    190,
    "cb233e98d61327609367ce482aebd9efa1c657721f56d86f54038563404a6895"
  ],
  "reader-proof/build.request.json": [
    1517,
    "da840bb6c43833b0c4874b040f871519519b5aec1a6cf34c6d6c04771c25b3b8"
  ],
  "reader-proof/native-buildinfo.stdout": [
    1012,
    "78b8ea707affe1e5062b1b02055030ff9850672f0985b6a8c69e8b4932640bf8"
  ],
  "reader-proof/process-receipt.json": [
    928632,
    "c7b172d1559ae20ff4b1ecf17f69b5e547a300d51d4b92393a60e572adc5aee4"
  ],
  "reader-proof/process.status.json": [
    190,
    "78a0b51dae006c1d6aece756acfbd20640472daaf0d7146f2e1ed46ddf4de3d9"
  ],
  "reader-proof/process.request.json": [
    432,
    "d2a3b3d82101ffb15101469f4a87d773e240e7a2780951b9604a0ef9fd39568a"
  ],
  "reader-proof/process.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "reader-proof/process.stderr": [
    1816,
    "b1d47d38a585bab7502b36dccbc65605dc451138b3c8c42f9df80c586d6614bc"
  ],
  "reader-proof/native-reference.stdout": [
    0,
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  ],
  "reader-proof/native-reference.stderr": [
    1816,
    "b1d47d38a585bab7502b36dccbc65605dc451138b3c8c42f9df80c586d6614bc"
  ],
  "reader-proof/linked-native-init.stdout": [
    31862,
    "c326a57883bbeeb641ed35b23fcf99e3671d37ecea169d9e6c7b02c87f167ef9"
  ],
  "reader-proof/linked-native-init.status.json": [
    190,
    "0257d80f3f1a22a7118146ad32e448474c80ada090878729d767bf394d91f235"
  ],
  "reader-proof/go-env-before.stdout": [
    762,
    "47d18703c7c15ad7be98abc849af9f3f1b1d683c59924a1f1d8c74ce46ae3e4b"
  ],
  "reader-proof/go-env-after.stdout": [
    762,
    "47d18703c7c15ad7be98abc849af9f3f1b1d683c59924a1f1d8c74ce46ae3e4b"
  ],
  "reader-proof/go-version.stdout": [
    32,
    "8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"
  ],
  "reader-proof/selection.status.json": [
    190,
    "f2c0832e7fa1e8dec21726ab412f5473f42b36476796d814dccd8cdf28cc57a2"
  ],
  "reader-proof/selection-before.status.json": [
    190,
    "c8a39160fdc042cc2c9f1fb583b36821faafce90ca40088036f218b94410b483"
  ]
}
SOURCE_SHA="7f9e5da0380be010d7a76382c59a1ff4b968a9c6b9ad63d9fb4191ef7b1cd8d8"
NATIVE_BINARY_SHA="a4fb66834613e3075dbff3cd3a7ea4066c81b92906967003b71605f550e01fc7"
ORIGINAL_MANIFEST_SHA="77ea0ca0c23423047fa391d9cf1ef50ef39bbfa5cd2f0180f97d8f769597fbb4"
NATIVE_STDERR_SHA="b1d47d38a585bab7502b36dccbc65605dc451138b3c8c42f9df80c586d6614bc"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")

def restore_root_record_native_inputs(nd,root_driver,replay,historical,c,writer,restore,eight,checker,
                                      repository,native_artifact,latest_artifact,eight_artifact,preseed_artifact,evidence):
    req=root_driver.req
    work=WORK
    req(work.parent.resolve(strict=True)==work.parent and not os.path.lexists(work)
        and evidence.is_absolute() and evidence.parent.resolve(strict=True)==evidence.parent and evidence!=work,
        "expected fresh historical source root and separate Rust evidence")
    nd.raw(native_artifact,*NATIVE_ARTIFACT)
    work.mkdir(mode=0o700)
    root,original_files,modes,selector,retained8,_,prior=replay.restore_source(
        nd,c,writer,eight,eight_artifact,work)
    one_cache,actual_cache_files,old_list,one=historical.restore_latest(nd,c,replay,latest_artifact,work)
    restore.ARTIFACT_ID,restore.SOURCE_RUN,restore.SOURCE_HEAD=nd.ARTIFACT_ID,nd.SOURCE_RUN,nd.SOURCE_HEAD
    restore.ARTIFACT_BYTES,restore.ARTIFACT_SHA256,restore.ARTIFACT_MEMBERS=nd.ARTIFACT_BYTES,nd.ARTIFACT_SHA,nd.ARTIFACT_MEMBERS
    old=work/"old-custody"
    restore.restore(types.SimpleNamespace(artifact=preseed_artifact,original=root,out=old),c)
    goroot,old_cache=old/"toolchain/go",old/"preseed/modcache"
    go=goroot/"bin/go"
    nd.raw(go,*GO_PIN)
    go_pin=nd.record(go)
    nd.readonly(goroot,allow_authenticated_toolchain_links=True)
    for path in (old_cache,retained8,one_cache):
        nd.readonly(path)
    combined=work/"combined-modcache"
    cache_files=replay.cache_union(nd,(old_cache,retained8,one_cache),combined)
    req(cache_files==actual_cache_files and len(cache_files)==3290,"different prior eleven-module cache")
    sums,pins=c.module_sums(root),tuple(c.KNOWN_CACHE_MODULES)+tuple(eight.MISSING)+(replay.ONE_PIN,)
    req(len(pins)==11 and len({p[:2] for p in pins})==11 and selector=="treedb.dev","different exact retained original scope")
    def check_modules():
        return [c.check_cached_module({"Path":path,"Version":version,"Sum":module_sum,"GoModSum":mod_sum,
            "Dir":str(combined/(c.escape_module(path)+"@"+c.escape_module(version)))},
            combined,sums) for path,version,module_sum,mod_sum in pins]
    checked_modules=check_modules()
    nd.readonly(combined)
    scope=types.SimpleNamespace(decode_rows=c.decode_rows,KNOWN_CACHE_MODULES=pins)
    for name in ("home","tmp","gopath","gocache","native-selected-content"):
        (work/name).mkdir()
    env={"PATH":str(goroot/"bin")+":/usr/bin:/bin","HOME":str(work/"home"),
         "TMPDIR":str(work/"tmp"),"LC_ALL":"C","TZ":"UTC",
         "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"",
         "GOROOT":str(goroot),"GOPATH":str(work/"gopath"),"GOMODCACHE":str(combined),
         "GOCACHE":str(work/"gocache"),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64",
         "GOAMD64":"v1","CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off",
         "GODEBUG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off",
         "GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":""}
    retained={}
    with zipfile.ZipFile(native_artifact) as z:
        rows=root_driver.archive_rows(nd,z,NATIVE_COUNT,NATIVE_EXPANDED)
        for name,pin in PINS.items():
            raw=root_driver.take(nd,c,z,rows,name,pin)
            path=work/nd.rel(name)
            if os.path.lexists(path):
                req(nd.raw(path,*pin)==raw,"different historical source custody member")
            else:
                nd.emit(path,raw)
            retained[name]=nd.record(path)
    native_proof=work/"reader-proof"
    exe=native_proof/"native.bin"
    exe.chmod(0o444)
    req(not os.access(exe,os.X_OK),"prior native evidence must not be executable")
    baseline=nd.object_json(nd.raw(work/"ROOT-RECORD-NATIVE-BASELINE.json"))
    prior_spec=nd.object_json(nd.raw(native_proof/"native-artifact.json",digest=ORIGINAL_MANIFEST_SHA))
    req(baseline["schema"]=="treedb-original597-native-root-record-candidates/v1"
        and baseline["native_oracle_run_count"]==1 and baseline["selected_rows"]==168
        and baseline["selected_root_claim"] is False and baseline["database_open"] is False
        and baseline["root_closure_validation"] is False and baseline["node_traversal"] is False
        and baseline["rust_translation"] is False and prior_spec["schema"]=="treedb-root-record-native-artifact/v1"
        and prior_spec["main_package"]==root_driver.MAIN,"different actual prior candidate native scope")
    source=nd.object_json(nd.raw(native_proof/"source.json",digest=SOURCE_SHA))
    linked=nd.object_json(nd.raw(native_proof/"linked-native-init.stdout"))
    req(source["root"]==str(root) and source["main"]==root_driver.MAIN and len(source["packages"])==168
        and linked["binary_sha256"]==NATIVE_BINARY_SHA and linked["binary_bytes"]==PINS["reader-proof/native.bin"][0]
        and linked["build_path"]==root_driver.MAIN and linked["go_version"]=="go1.26.3","different actual prior source/ELF")
    run_root=work/"oracle-input"
    req(prior_spec["process_cwd"]==str(run_root) and set(nd.census(run_root))=={"index.db"},
        "different actual isolated frozen native process cwd")
    index=nd.raw(run_root/"index.db",*root_driver.INDEX)
    prior_meta=nd.raw(work/"freeze/prior-meta/reader-proof/native-reference.stderr")
    stdout=nd.raw(native_proof/"native-reference.stdout")
    stderr=nd.raw(native_proof/"native-reference.stderr",digest=NATIVE_STDERR_SHA)
    req(stdout==nd.raw(native_proof/"process.stdout")==b"" and stderr==nd.raw(native_proof/"process.stderr")
        and nd.object_json(nd.raw(native_proof/"process.status.json"))["exit"]==0,
        "different actual historical native output/status")
    observed=checker.verify(index,prior_meta,stdout,stderr)
    req(observed==nd.object_json(nd.raw(work/"ROOT-RECORD-NATIVE-TRANSCRIPT-PROOF.json"))
        and observed["accepted_record_candidates"]==2 and observed["pager_closed"] is True
        and observed["selected_root_claim"] is False,"different prior exact independent root-record transcript")
    for candidate in observed["candidate_records"]:
        slot,page_id=candidate["slot"],candidate["record_page_id"]
        raw=index[candidate["index_offset"]:candidate["index_offset"]+candidate["bytes"]]
        req(raw==nd.raw(work/f"freeze/candidate-slot-{slot}-record-{page_id}.bin")
            and nd.sha(raw)==candidate["page_sha256"],"different actual prior candidate page")
    nd.readonly(run_root)
    run_census=nd.census(run_root)
    # Same actual source-specific historical receipt, plus strict generic
    # v2 envelope which retains its original SHA and separate input path.
    req(prior_spec["input_freeze_sha256"]==retained["freeze/ROOT-RECORD-INPUT-FREEZE.json"]["sha256"],
        "different actual prior input freeze receipt")
    freeze_name="ROOT-RECORD-INPUT-FREEZE.json"
    nd.emit(native_proof/freeze_name,nd.raw(work/"freeze"/freeze_name))
    generic=dict(prior_spec)
    generic["schema"]="go2rust-fixed-native-artifact/v2"
    generic["input_freeze_file"]=freeze_name
    generic["original_manifest_file"]="native-artifact.json"
    generic["original_manifest_sha256"]=ORIGINAL_MANIFEST_SHA
    native_manifest=native_proof/"fixed-native-artifact-v2.json"
    nd.emit_json(native_manifest,generic)
    nd.readonly(native_proof)
    native_census=nd.census(native_proof)
    expected=dict(original_files)
    assets=repository/"testdata/typed_ir/treedb_page_root_record_native"
    for name,(size,git,digest) in root_driver.FIXTURE_SOURCE.items():
        raw=nd.raw(work/"authored-source"/nd.rel(name),size,digest)
        req(nd.raw(assets/nd.rel(name),size,digest)==raw and nd.git_blob(raw)==git,
            "different prior exact authored source observer")
        dest=root/nd.rel(name)
        req(not os.path.lexists(dest),"prior native observer collides with original source")
        nd.emit(dest,raw)
        expected[name]={"bytes":size,"sha256":digest}
    req(len(expected)==5704 and nd.census(root)==expected,"different actual original full source before rejoin")
    replay.check_source_modes(root,modes)
    profile=nd.effective(evidence,"actual-root-record-rejoin-go-env",go,root,env)
    req(profile==nd.object_json(nd.raw(native_proof/"go-env-before.stdout"))==
        nd.object_json(nd.raw(native_proof/"go-env-after.stdout")),"different actual retained Go target")
    listed=nd.command(evidence,"actual-root-record-rejoin-go-list",[go,"list","-mod=readonly","-deps","-export","-compiled","-json",root_driver.SELECTOR],
        root,env,timeout=600)[0]
    req(nd.snapshot(work,scope,listed,root,root_driver.SELECTOR,env)==source and nd.census(root)==expected
        and nd.census(combined)==cache_files and check_modules()==checked_modules and nd.record(go)==go_pin
        and nd.record(exe)==retained["reader-proof/native.bin"] and nd.census(native_proof)==native_census,
        "different same original source/export/native evidence rejoin")
    nd.raw(native_artifact,*NATIVE_ARTIFACT)
    nd.emit_json(evidence/"ACTUAL-PRIOR-ROOT-RECORD-CUSTODY.json",{
        "schema":"treedb-original597-root-record-prior-native-custody/v1",
        "artifact":nd.record(native_artifact),"prior_native_members":retained,
        "generic_native_manifest":nd.record(native_manifest),"actual_original_source_count":len(expected),
        "source_snapshot":nd.record(native_proof/"source.json"),"native_binary_read_only":True,
        "native_reexecuted":False,"new_source_acquisition":False,"input_index":nd.record(run_root/"index.db"),
        "actual_prior_candidate_observation":observed})
    return {"work":work,"root":root,"go":go,"go_pin":go_pin,"goroot":goroot,"combined":combined,
            "env":env,"scope":scope,"source":source,"linked":linked,"listed":listed,
            "source_census":expected,"source_modes":modes,"cache_files":cache_files,
            "checked_modules":checked_modules,"check_modules":check_modules,
            "native_proof":native_proof,"native_manifest":native_manifest,"native_census":native_census,
            "run_root":run_root,"run_census":run_census,"index":index,"prior_meta":prior_meta,
            "native_stdout":stdout,"native_stderr":stderr,"original_observation":observed}
