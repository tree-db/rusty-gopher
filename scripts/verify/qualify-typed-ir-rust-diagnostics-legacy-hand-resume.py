#!/usr/bin/env python3
"""First actual legacy Cargo check after the measured source-custody refusal.

The earlier ordinary Cargo check passed. Reuse that exact verified result
and the already restored disclosed historical emitted crate from the same
#874 artifact. No old native, original Go, old translator, or ordinary
positive check is rerun.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import types
import zipfile

ARTIFACT=(20846436,"a5174e58f895d2c92590181b483c4522472d8fd48ff117cc4e29d457a5e55342")
PINS={
  "typed-ir-cargo-diagnostic-compiler": {
    "bytes": 37920722,
    "sha256": "dde02dcb2b4018f114d5786ffae235eecd31b611d42448691d0564098e9b599b"
  },
  "typed-ir-cargo-diagnostics-positive/diagnose-rust.request.json": {
    "bytes": 373,
    "sha256": "29070684b6a4319104f1cb25d41ddd23abaea691bb69895433a99a82ae4b29a4"
  },
  "typed-ir-cargo-diagnostics-positive/RESULT.json": {
    "bytes": 993,
    "sha256": "1f0ec5b3f24eaa196952f15df471e8f657563831f40390341c688b930de9e5d3"
  },
  "typed-ir-cargo-diagnostics-positive/diagnose-rust.status.json": {
    "bytes": 190,
    "sha256": "99a97c67543706528a372bf6cf49d70d298dc8b7b2ed7881869235793159277c"
  },
  "typed-ir-cargo-diagnostics-positive/diagnose-rust.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "typed-ir-cargo-diagnostics-positive/diagnose-rust.stdout": {
    "bytes": 231,
    "sha256": "174ae86c2aa2fabd686592a03e4139c556b5943554d4aab349246ceb4e9647c4"
  },
  "typed-ir-cargo-diagnostics-positive/generated/Cargo.lock": {
    "bytes": 91,
    "sha256": "b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"
  },
  "typed-ir-cargo-diagnostics-positive/generated/Cargo.toml": {
    "bytes": 85,
    "sha256": "e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"
  },
  "typed-ir-cargo-diagnostics-positive/generated/LICENSE-Go": {
    "bytes": 1453,
    "sha256": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
  },
  "typed-ir-cargo-diagnostics-positive/generated/PATENTS-Go": {
    "bytes": 1303,
    "sha256": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"
  },
  "typed-ir-cargo-diagnostics-positive/generated/go2rust-manifest.json": {
    "bytes": 326,
    "sha256": "1f30c2de191f39cd8ebb4df239393cf0185ea84fd60bf06d9aeb171d089cae96"
  },
  "typed-ir-cargo-diagnostics-positive/generated/go2rust-rust-source-map.json": {
    "bytes": 7674,
    "sha256": "f3473d83733c70554198e02f3735bbea401cd8c48f563372575f79a8ad5d33ad"
  },
  "typed-ir-cargo-diagnostics-positive/generated/go2rust-typed-ir.json": {
    "bytes": 311,
    "sha256": "fe35d1c425b19133736cd4a0b14f1f389ce0f413b843d548a15cf789af31b143"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/go/main.rs": {
    "bytes": 10477,
    "sha256": "b62faa1aa341ec8331201dfac0ba0a21c6f1a0c9116841f0c7219d4b9cd22985"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/go_callable.rs": {
    "bytes": 4108,
    "sha256": "a2955b4fb72f0f61b082d7a7e52b0c6f05adec74269b5a8b755cd8f3110d9c76"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/go_exit.rs": {
    "bytes": 4859,
    "sha256": "f5549c4bf4c456e3a59b3f6bb8e6606ee6dfad61582b8b2ae80bd86ecfe173e8"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/go_fmt_scalar.rs": {
    "bytes": 77656,
    "sha256": "bc42770d4fa2e8acb1e9b25c8a263168f65af5f70987eb892710fea7fc065f8d"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/go_interface.rs": {
    "bytes": 21738,
    "sha256": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/go_interface_std.rs": {
    "bytes": 12871,
    "sha256": "eae27509cff21c9b9df41e8045daa65f48517d9f6fe97e48701519b829b4e254"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/go_map.rs": {
    "bytes": 6971,
    "sha256": "1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/go_memory.rs": {
    "bytes": 23139,
    "sha256": "99abe17911ff4bf82aeb36a482658ff210d5482ca366b468618b39070dacaab8"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/go_memory_types.rs": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/go_string_range.rs": {
    "bytes": 2044,
    "sha256": "b2a6ac01924729dc83eebbc3070b9c4e4d4096f5c60ebd26fe445ebd1bfa86ee"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/ir_pkg_1_g_main.rs": {
    "bytes": 388,
    "sha256": "14ceb93742f79d325f84b41af6c77cd33efd8a658b36a8debf3134b8a4610f64"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/main.rs": {
    "bytes": 421,
    "sha256": "def952d9e15f07e8c4be2d586f9e9e48aa19dce87a487581210d6c1e97d97b4f"
  },
  "typed-ir-cargo-diagnostics-positive/generated/src/typed_ir_runtime.rs": {
    "bytes": 279,
    "sha256": "0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"
  },
  "typed-ir-cargo-diagnostics-positive/rust-check.json": {
    "bytes": 560507,
    "sha256": "097e061617ceb5710610f120ab5f76588ae62da5472a5eced9004214c3c863dd"
  },
  "typed-ir-cargo-diagnostics-positive/source/go.mod": {
    "bytes": 41,
    "sha256": "c50ac42331f66282c5461d4432f1436a76f31075562192435b6be62cbafe53d9"
  },
  "typed-ir-cargo-diagnostics-positive/source/main.go": {
    "bytes": 910,
    "sha256": "fb341525ab6aa908f3f65ca0b48b7923de328a9bf735ed24ecbecd425e855bce"
  },
  "typed-ir-cargo-diagnostics-positive/translate.request.json": {
    "bytes": 505,
    "sha256": "89d21c06b4886536ca1bb2ef265e2f1586a63a40de27d6fc8b6062f7fe32f341"
  },
  "typed-ir-cargo-diagnostics-positive/translate.status.json": {
    "bytes": 190,
    "sha256": "ddb0c26661980515749215a825b7197d19f000901577d1965678958cafe43feb"
  },
  "typed-ir-cargo-diagnostics-positive/translate.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "typed-ir-cargo-diagnostics-positive/translate.stdout": {
    "bytes": 45,
    "sha256": "015b104d274d16e1da471698a31feb54b7063333a9f7f4715a936a5062550868"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/STOP.json": {
    "bytes": 294,
    "sha256": "70ed3501acb2f347a5d8609ceb75bb5a57c0ed4cfd7fbd9bdfcf707b00efb135"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/diagnose-rust.request.json": {
    "bytes": 938,
    "sha256": "93e309d97811e68d389cda0428245997965eb2736d0576fa1e890d8eac7eca18"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/diagnose-rust.status.json": {
    "bytes": 12,
    "sha256": "038e27db5b811e5f415e53a0f414b3f26f1c3da565e96ae78d384c8a69de25e4"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/diagnose-rust.stderr": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/Cargo.lock": {
    "bytes": 91,
    "sha256": "b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/diagnose-rust.stdout": {
    "bytes": 197,
    "sha256": "eab770290421833f639f23639d87ecf8a21500644a2ad3a8b82a3ac090db0d83"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/Cargo.toml": {
    "bytes": 85,
    "sha256": "e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/LICENSE-Go": {
    "bytes": 1453,
    "sha256": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/PATENTS-Go": {
    "bytes": 1303,
    "sha256": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/go2rust-generated-ownership.json": {
    "bytes": 6367,
    "sha256": "baf03caf2c60db88d023a06853e72bc0a442ea3908098f4f4a11b18a471b4e51"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/go2rust-manifest.json": {
    "bytes": 821,
    "sha256": "371f13312d37d2db6b063a53a8b42800cddac638e452f22fe8904c0ac5a87ac3"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/go2rust-manual-adapters.json": {
    "bytes": 1502,
    "sha256": "18d09a5226c3ddfe29753abfdd1ffb6917253991a06f7fd5e1836d559bd3caee"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/go2rust-manual-maintenance.json": {
    "bytes": 2325,
    "sha256": "6824a145d73690b95e8946601b7332b85a342cbd1cf8ff1cbdd13f3fbd8cbcbf"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/go2rust-typed-ir.json": {
    "bytes": 309,
    "sha256": "d322bfa7777f9b957e43a61cb3a154498b6939b1c3ddd8e7353673ec940adbeb"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go/bias.rs": {
    "bytes": 458,
    "sha256": "e44ac443ba28778fc34305480191823c83258546a6fd0ba0deff3de8e1ec7547"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go/main.rs": {
    "bytes": 4415,
    "sha256": "614a242d9512effa953380fc762c83671d6f65e0cf0fc8b2ee45f5d1d60006b0"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go/tally.rs": {
    "bytes": 711,
    "sha256": "33cdf15b3df90719a9e72ca14aa6e468a5a34b826a2a800fb91d99e2d4b12abb"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go_callable.rs": {
    "bytes": 4108,
    "sha256": "a2955b4fb72f0f61b082d7a7e52b0c6f05adec74269b5a8b755cd8f3110d9c76"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go_fmt_scalar.rs": {
    "bytes": 77656,
    "sha256": "bc42770d4fa2e8acb1e9b25c8a263168f65af5f70987eb892710fea7fc065f8d"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go_exit.rs": {
    "bytes": 4859,
    "sha256": "f5549c4bf4c456e3a59b3f6bb8e6606ee6dfad61582b8b2ae80bd86ecfe173e8"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go_interface.rs": {
    "bytes": 21738,
    "sha256": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go_interface_std.rs": {
    "bytes": 10778,
    "sha256": "64a8315fe4d6850f184882cf0598347e5d034f26306fa3e5b9a2de8d16922b76"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go_manual_readonly.rs": {
    "bytes": 1205,
    "sha256": "f9945ba29ed87976f5c772871eefbb68bd3b916cb2cb12f998baf58bf7381204"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go_map.rs": {
    "bytes": 6971,
    "sha256": "1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go_memory.rs": {
    "bytes": 23139,
    "sha256": "99abe17911ff4bf82aeb36a482658ff210d5482ca366b468618b39070dacaab8"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go_memory_types.rs": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/go_string_range.rs": {
    "bytes": 2044,
    "sha256": "b2a6ac01924729dc83eebbc3070b9c4e4d4096f5c60ebd26fe445ebd1bfa86ee"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/ir_pkg_1_g_main.rs": {
    "bytes": 260,
    "sha256": "696475cbe43cd557e13569ff7bc96a63b061a44c3b7f19e89b4a0983441d9694"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/main.rs": {
    "bytes": 467,
    "sha256": "3f492dd54befe6e92195f7b83fbd37e031d3ffdf6c44334eaa463e89926497b7"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/manual_adapter_1_source.rs": {
    "bytes": 417,
    "sha256": "01bb4429f7577814e3b55e7c9dce4397f10e6e7342b76a03d8d0526e92d50c23"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/manual_adapter_1.rs": {
    "bytes": 504,
    "sha256": "2efc73d45e8ba9bca5b0e1924ff5633b22784a07959ce4e93ead6549dfa9cb23"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/generated-manualEdit/src/typed_ir_runtime.rs": {
    "bytes": 279,
    "sha256": "0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/legacy-rust-check.json": {
    "bytes": 295,
    "sha256": "62a1e07ca866fefd3c013e127efd2f063782075617cd4733321652d7741013db"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/prior-failure/manualEdit-debug-build.request.json": {
    "bytes": 916,
    "sha256": "e1ec34b9b68f20f5665cb946433f7a13f22e0d94ff35a3f1cdf6274b73d5b4ce"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/prior-failure/manualEdit-debug-build.status.json": {
    "bytes": 192,
    "sha256": "da658fb57ffd7b18f978dd281f4492fd3eaa364c07c5c1f546489f1577bfb645"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/prior-failure/manualEdit-debug-build.stderr": {
    "bytes": 5708,
    "sha256": "d24dfa7a7b21b09c224bffed4716deb5f868b84b0975d55568d7d13a63fdfbc5"
  },
  "typed-ir-cargo-diagnostics-legacy-hand/prior-failure/manualEdit-debug-build.stdout": {
    "bytes": 0,
    "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  }
}
LEGACY_PREFIX="typed-ir-cargo-diagnostics-legacy-hand/"
POSITIVE_PREFIX="typed-ir-cargo-diagnostics-positive/"
OLD_COMPILER_SHA="dde02dcb2b4018f114d5786ffae235eecd31b611d42448691d0564098e9b599b"
HELPER_SHA="8d86f2228036281a5c7587b2336e7c6a295a290794d5653fcd1fc324089e5204"
_PROOF,_PHASE="","prerequisite"

def require(ok,detail):
    if not ok:
        raise ValueError(detail)

def load_exact(path):
    raw=path.read_bytes()
    require(path.is_absolute() and path.resolve(strict=True)==path and
            stat.S_ISREG(path.lstat().st_mode) and hashlib.sha256(raw).hexdigest()==HELPER_SHA,
            "different historical disclosed legacy checker")
    helper=types.ModuleType("prior_disclosed_legacy_verifier")
    helper.__file__=str(path)
    exec(compile(raw,str(path),"exec"),helper.__dict__)
    return helper

def restore(helper,artifact,out):
    body=helper.raw(artifact)
    require((len(body),helper.sha(body))==ARTIFACT,"different actual #874 retained proof archive")
    generated=out/"generated-manualEdit"
    with zipfile.ZipFile(artifact) as z:
        roster=z.infolist()
        by={}
        for entry in roster:
            name=entry.filename
            helper.rel(name)
            require(name not in by and name in PINS,"different actual prior artifact member roster")
            by[name]=entry
        require(len(roster)==len(PINS)==70 and set(by)==set(PINS),"different actual prior proof roster")
        for name,entry in by.items():
            raw=helper.take(z,entry,PINS[name])
            if name.startswith(LEGACY_PREFIX+"generated-manualEdit/"):
                relative=name[len(LEGACY_PREFIX+"generated-manualEdit/"):]
                require(relative in helper.PINS and helper.rec(raw)==helper.PINS[relative],
                        "different exact disclosed previously emitted crate")
                helper.emit(generated/helper.rel(relative),raw)
            elif name.startswith(LEGACY_PREFIX+"prior-failure/"):
                suffix=Path(name).name
                pins={Path(key).name:pin for key,pin in helper.PRIOR_PROCESS.items()}
                require(suffix in pins and helper.rec(raw)==pins[suffix],
                        "different exact disclosed original historical failure")
                helper.emit(out/"prior-failure"/suffix,raw)
            elif name.startswith(POSITIVE_PREFIX):
                # Preserve the full prior successful ordinary evidence and
                # generated/source files, not a second ordinary workload.
                relative=name[len(POSITIVE_PREFIX):]
                helper.emit(out/"prior-positive"/helper.rel(relative),raw)
            elif name.startswith(LEGACY_PREFIX):
                relative=name[len(LEGACY_PREFIX):]
                require(relative in {"STOP.json","legacy-rust-check.json","diagnose-rust.request.json",
                    "diagnose-rust.status.json","diagnose-rust.stdout","diagnose-rust.stderr"},
                    "unexpected previous legacy custody proof member")
                helper.emit(out/"prior-custody-stop"/helper.rel(relative),raw)
            else:
                require(name=="typed-ir-cargo-diagnostic-compiler" and helper.sha(raw)==OLD_COMPILER_SHA,
                        "different exact prior ordinary compiler evidence")
                # The old executable is authenticated but never restored.
    require(helper.census(generated)==helper.PINS and not (generated/"go2rust-rust-source-map.json").exists(),
            "different exact previous historical generated source or invented mapping")
    prior=helper.doc(helper.raw(out/"prior-failure/manualEdit-debug-build.status.json"))
    err=helper.raw(out/"prior-failure/manualEdit-debug-build.stderr")
    require(prior["exit"]==101 and prior["stdout_sha256"]==helper.sha(b"")
        and prior["stderr_sha256"]==helper.sha(err)=="d24dfa7a7b21b09c224bffed4716deb5f868b84b0975d55568d7d13a63fdfbc5"
        and err.count(b"error[E0308]: mismatched types")==2,
        "different original historical failed status")
    positive=helper.doc(helper.raw(out/"prior-positive/RESULT.json"))
    previous_report=helper.doc(helper.raw(out/"prior-positive/rust-check.json"))
    require(positive["status"]=="PASS" and positive["actual_emitted_functions"]==8
        and positive["compiler_sha256"]==OLD_COMPILER_SHA and positive["generated_source_intact"] is True
        and previous_report["status"]=="checked" and previous_report["phase"]=="complete"
        and previous_report["source_intact"] is True and previous_report["map_scope"]=="emitted"
        and helper.sha(helper.raw(out/"prior-positive/rust-check.json"))==positive["report_sha256"],
        "different independently verified prior ordinary positive")
    stop=helper.doc(helper.raw(out/"prior-custody-stop/legacy-rust-check.json"))
    status=helper.doc(helper.raw(out/"prior-custody-stop/diagnose-rust.status.json"))
    require(stop["schema"]=="go2rust-rust-check-diagnostics/v1" and stop["phase"]=="source_custody"
        and stop["status"]=="failed" and stop["failure"]=="duplicate or invalid manual adapter key"
        and stop["source_intact"] is False and "cargo_check" not in stop and status["exit"]==2,
        "different actual measured prior source-custody refusal")
    require((len(helper.raw(artifact)),helper.sha(helper.raw(artifact)))==ARTIFACT,
            "changed exact prior retained proof archive")
    return generated,prior,positive

def main():
    global _PROOF,_PHASE
    p=argparse.ArgumentParser(description=__doc__)
    for key in ("repository","compiler","prior-proof","out"):
        p.add_argument("--"+key,type=Path,required=True)
    a=p.parse_args()
    helper=load_exact(a.repository/"scripts/verify/qualify-typed-ir-rust-diagnostics-legacy-hand.py")
    compiler=helper.canonical(a.compiler)
    out=a.out
    require(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not os.path.lexists(out)
        and not compiler.is_relative_to(out),"different fresh disjoint evidence root")
    out.mkdir(mode=0o700)
    _PROOF,_PHASE=out,"restore_actual_prior_ordinary_and_legacy_evidence"
    generated,prior,positive=restore(helper,a.prior_proof,out)
    before=helper.census(generated)
    compiler_sha=helper.sha(helper.raw(compiler))
    require(compiler_sha!=OLD_COMPILER_SHA,"expected actual corrected diagnostic compiler")
    scratch=out/"check-tmp"
    scratch.mkdir()
    report=out/"legacy-rust-check.json"
    env={k:os.environ[k] for k in ("PATH","HOME","RUSTUP_HOME") if k in os.environ}
    env.update(TMPDIR=str(scratch),LC_ALL="C",TZ="UTC",RUSTUP_TOOLCHAIN="1.93.1")
    argv=[str(compiler),"diagnose-rust","--generated",str(generated),"--report",str(report)]
    helper.emit(out/"diagnose-rust.request.json",(json.dumps({"argv":argv,"cwd":str(out),"env":env},sort_keys=True,indent=2)+"\n").encode())
    _PHASE="first_actual_legacy_diagnostic_check_attempt"
    try:
        proc=subprocess.run(argv,cwd=out,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,
                            stderr=subprocess.PIPE,timeout=420,check=False)
    except subprocess.TimeoutExpired as exc:
        helper.emit(out/"diagnose-rust.stdout",exc.stdout or b"")
        helper.emit(out/"diagnose-rust.stderr",exc.stderr or b"")
        raise
    helper.emit(out/"diagnose-rust.stdout",proc.stdout)
    helper.emit(out/"diagnose-rust.stderr",proc.stderr)
    helper.emit(out/"diagnose-rust.status.json",(json.dumps({"exit":proc.returncode},sort_keys=True)+"\n").encode())
    require(proc.returncode==2 and report.is_file(),"expected failed Cargo diagnostic command with full report")
    _PHASE="independent_actual_legacy_cargo_diagnostic_comparison"
    result=helper.verify_report(report,generated,out,require_staged=True)
    require(helper.census(generated)==before==helper.PINS and helper.sha(helper.raw(compiler))==compiler_sha,
            "actual historical generated source or corrected diagnostic compiler changed")
    helper.emit(out/"RESULT.json",(json.dumps({
        "schema":"typed-ir-disclosed-legacy-hand-cargo-diagnostics-resume/v1","status":"PASS",
        "prior_positive_artifact_id":17800505795,"prior_positive_artifact_sha256":ARTIFACT[1],
        "prior_positive_compiler_sha256":OLD_COMPILER_SHA,"prior_positive_report_sha256":positive["report_sha256"],
        "ordinary_positive_reexecuted":False,"prior_legacy_source_custody_stop_preserved":True,
        "historical_original_pair_status":"FAILED","historical_original_build_exit":prior["exit"],
        "actual_diagnostic_cli_exit":proc.returncode,"generated_source_intact":True,"compiler_sha256":compiler_sha,
        "actual_cargo_check":result,"old_go_translation":False,"native_execution":False,
        "application_execution":False,"new_source_acquisition":False},sort_keys=True,indent=2)+"\n").encode())

if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        stop={"schema":"typed-ir-disclosed-legacy-hand-cargo-diagnostics-resume/stop-v1","phase":_PHASE,
              "reason":str(exc),"ordinary_positive_reexecuted":False,"historical_original_pair_status":"FAILED"}
        if _PROOF:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as file:
                json.dump(stop,file,sort_keys=True,indent=2);file.write("\n")
        print(json.dumps(stop,sort_keys=True))
        raise SystemExit(1)
