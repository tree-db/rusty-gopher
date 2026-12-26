#!/usr/bin/env python3
"""Qualify one unchanged external stock math unit, not math production."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import signal
import stat
import tempfile
import time

if not __debug__:
    raise SystemExit("external stock math proof requires assertions")
HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify-stock-native-exp-examples.py"))
Capture, pin = BASE["Capture"], BASE["pin"]
snapshot, restore, linked_test = BASE["snapshot"], BASE["restore"], BASE["linked_test"]
PROFILE, MODES = BASE["PROFILE"], BASE["MODES"]
PINS = {
    "all_test.go": "2f41152dfdfbb35f8a043198294f6dc6132f0c028063b85475b03a47e2ef4dfe",
    "const_test.go": "2bb9ec94abb24fbd80637e81315ae51d8a7942e0f2c115031ab4b39b4fe09cc7",
    "example_test.go": "7ffe540ede6a96ce2ad442b87eeee1179730893abde72ff2b05c5d2effdbd95b",
    "huge_test.go": "9183aca02b7ed90d878f30f1d960e98a7ec87878768a08b7636b8a7d59c55e5a",
    "export_test.go": "063eef953ba2cc04e59447faee1c72bb5381c02d5b63f5b0e3f835c5312c8e2d",
}
PACKAGE = "math_test [math.test]"
LGAMMA_PROVIDER = {"lgamma.go": "c07c6b7b6d57e97f47531abca86accbd23e0a0d49d8d5cb60c226e87df9c6804"}
SCALE_PINS = {
    "bits.go": "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7",
    "const.go": "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c",
    "copysign.go": "9d7e6179f8bf2df156b1bd054de7ef12afe26205c1b786e3ec059b1a80284bda",
    "frexp.go": "5f11ebcb154799d67e2d15c13673c8812557994be6141500edf0358550cffab7",
    "ldexp.go": "d928bbad23be48527ee0c7255fd9ce5f35b60dc958d60289b5fcdfa8066524b4",
    "nextafter.go": "f52cd1442fadfca48ff5f3ea8620293655180486e3ad1f88288568c797f29e15",
    "signbit.go": "4680ea79d079fdf40773678c72027558ba6af61d649fe51e73d1214bb905783f",
    "unsafe.go": "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896",
}
SCALE_RUNTIME_LEAVES = {"go_ieee_scalar": BASE["RUNTIMES"]["go_ieee_scalar"]}
FMA_PINS = {name: SCALE_PINS[name] for name in ("bits.go", "const.go", "copysign.go", "signbit.go", "unsafe.go")}
FMA_PINS["fma.go"] = "e73845c65d1cfc98669fe58d2af47269727d41b554475056f66c41a4f21d0669"
FMA_RUNTIME_LEAVES = SCALE_RUNTIME_LEAVES | {
    "go_native_mod_fma": "e4a8f91fe3de2fa5333b9056a4e578af22e2d69eb7c241cfd4a430d70f53b0ea",
    "go_stock_external_portable_fma": "48b8f714501b3f71f2d457b357a4348654eceecd67b5607e56fd35dc354d0d06",
}
LOG_VARIANT_LEAVES = {
    name: BASE["RUNTIMES"][name] for name in ("go_ieee_scalar", "go_native_log")
}
LOG_VARIANT_LEAVES["go_native_log_variants"] = "24f3a4cdc9aa00ba96aa8bb8e400edda6dd87d6150b21e21cb5084c8a416fef3"
ERF_RUNTIME_LEAVES = BASE["RUNTIMES"] | {"go_native_erf": "a0c7464d673559c0daafc7ce5b326aebbf3dd58c43843f9f1963023792b97fa7"}
ERF_NOTICE = "GO-STOCK-ERF.txt"
ERF_NOTICE_SHA = "2364c35c88ddf53e95e63789587b2825800fd4cd9daafcf34eef5c21fa9f4621"
ERFINV_NOTICE = "GO-STOCK-ERFINV.txt"
ERFINV_NOTICE_SHA = "5915bb73c5daba39c968d48779945bbc7b81a110fb2a561a9f7ecc51762fd635"
ERFINV_ROOTS = ("TestErfinv", "TestErfcinv")
ERFINV_RUNTIME_LEAVES = ERF_RUNTIME_LEAVES | {"go_native_erfinv":"e192eb1c62b8153955e676a75c8085f1c1f88225e619641ee34fdb30d86f9e1d"}
ERFINV_PINS = {
    "erfinv.go":"becf9ccd6869b7035b79d8f4902286134b8a55e73747cca78bf787a66512e6da",
    "sqrt.go":"c7e036d1511bea94992014f9b8c9259e5737c385cdd5135db9092369250d4a94",
    "const.go":"859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c",
    "log.go":"d8675d3d9c665ec0db5cc15478c03efb244301bfa1268d02ae1861bf6f2812ab",
    "log_asm.go":"92751cae986507de5d497b53d6d5459e84b4afc22e83cdd504e13d99997dfb74",
    "log_amd64.s":"5764160fdc45d72cc258a67034fefda930857a34d68d667dbb0bf73fd0e0e88b",
    "erf.go":"31cba8a8f66d6081eb393b85e6a0d2a3737ebb3fc3fb192867e393a2907c0c8c",
    "stubs.go":"191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015",
    "exp.go":"75d415ac8eca1afc796cd621b393153ff82d342c24f5b391dfdd6a6e70303f2b",
    "exp_asm.go":"152874757ad993e65449015bcc5e7a494c8b5139e6774f89b9c6c43a15414cda",
    "exp_amd64.go":"4c01fe9e09324bf28d617f81ace0ad03f3bf1cbd72930a772d18762fbffb32a5",
    "exp_amd64.s":"6b0b9ca5b73d27e457fa3ce283dec9fdbc8411ac3b28afe262059330c32e9980",
}
BESSEL_PINS = {
    "j0.go": "8d226442c38eeb79e5273980fc5d94f0ba9d4c4407d0e9a7e8db45838fc128f8",
    "j1.go": "599ddf54522dd0cf19e3cdcee1298a5ca98eaa529e6e647fb8311373f5bef1fa",
    "jn.go": "b588c5389aa3ac04eeb72b29a610bef4af02b8ee7faf3d50717d2da2219bc144",
}
BESSEL_LEAVES = {
    "go_native_bessel": "b9e88f0664316066f46a060f15c4df03336ff9e523c54869290f39cf5f99a693",
    "go_native_bessel_bindings": "c783362a514d48018c47d166741c2c0e6b919e390793e390bf7ff30b2658cf62",
    "go_native_trig": "6bd19116067f7ce4a23f91c2977178fcd6b9087a921992b9d7ffe856aef01501",
    "go_native_log": BASE["RUNTIMES"]["go_native_log"],
}


def bessel_scope(op, tables, rows, calls, diagnostics, helper, peers=0, inf=False):
    adapters = {"math.Log"}
    if peers:
        adapters.add("math.Abs")
    if inf:
        adapters.add("math.Inf")
    return {"operation":op,"tables":[(name,n,1) for name,n in tables],"rows":rows,
            "calls":calls,"peers":peers,"float_formats":diagnostics,"adapters":adapters,
            "helpers":("g_alike","g_tolerance",helper),"leaves":BESSEL_LEAVES,"bessel":True}


SCOPES = {
    "TestErfinv": {
        "tables":[("vf",10,1),("erfinv",10,1),("vferfinvSC",6,1),("erfinvSC",6,1)],
        "rows":{"ordinary":10,"special":6,"forward_round_trip":180,"inverse_round_trip":180},
        "operation":"Erf","calls":2,"inverse":"Erfinv","inverse_calls":4,"peers":0,"float_formats":12,
        "adapters":{"math.Erf (pinned Go kernel with startup-selected Exp)","math.Erfinv (pinned Go kernel with stock Log)","math.Log"},
        "helpers":("g_alike","g_tolerance","g_close","g_veryclose"),"leaves":ERFINV_RUNTIME_LEAVES,
    },
    "TestErfcinv": {
        "tables":[("vf",10,1),("erfinv",10,1),("vferfcinvSC",6,1),("erfcinvSC",6,1)],
        "rows":{"ordinary":10,"special":6,"forward_round_trip":180,"inverse_round_trip":180},
        "operation":"Erfc","calls":2,"inverse":"Erfcinv","inverse_calls":4,"peers":0,"float_formats":12,
        "adapters":{"math.Erfc (pinned Go kernel with startup-selected Exp)","math.Erfcinv (pinned Go kernel with stock Log)","math.Log"},
        "helpers":("g_alike","g_tolerance","g_close","g_veryclose"),"leaves":ERFINV_RUNTIME_LEAVES,
    },
    "TestFMA": {
        "tables": [("fmaC",47,4)],
        "rows": {"original_table_rows":47,"direct_per_row":1,"portable_per_row":1},
        "operation":"FMA","calls":1,"peers":0,"float_formats":10,
        "adapters":{"math.Copysign","math.FMA"},
        "helpers":("g_alike",),"leaves":FMA_RUNTIME_LEAVES,
    },
    "TestErf": {
        "tables": [("vf",10,1),("erf",10,1),("vferfSC",7,1),("erfSC",7,1)],
        "rows": {"ordinary":10,"special":7},
        "operation":"Erf","calls":2,"peers":0,"float_formats":6,
        "adapters":{"math.Erf (pinned Go kernel with startup-selected Exp)"},
        "helpers":("g_alike","g_tolerance","g_veryclose"),"leaves":ERF_RUNTIME_LEAVES,
    },
    "TestErfc": {
        "tables": [("vf",10,1),("erfc",10,1),("vferfcSC",5,1),("erfcSC",5,1)],
        "rows": {"ordinary":10,"special":5},
        "operation":"Erfc","calls":2,"peers":0,"float_formats":6,
        "adapters":{"math.Erfc (pinned Go kernel with startup-selected Exp)"},
        "helpers":("g_alike","g_tolerance","g_veryclose"),"leaves":ERF_RUNTIME_LEAVES,
    },
    "TestJ0": bessel_scope("J0",[("vf",10),("j0",10),("vfj0SC",4),("j0SC",4)],
                            {"ordinary":10,"special":4},2,6,"g_soclose"),
    "TestJ1": bessel_scope("J1",[("vf",10),("j1",10),("vfj0SC",4),("j1SC",4)],
                            {"ordinary":10,"special":4},2,6,"g_close"),
    "TestJn": bessel_scope("Jn",[("vf",10),("j2",10),("jM3",10),("vfj0SC",4),("j2SC",4),("jM3SC",4)],
                            {"ordinary":20,"special":8},4,12,"g_close"),
    "TestY0": bessel_scope("Y0",[("vf",10),("y0",10),("vfy0SC",5),("y0SC",5)],
                            {"ordinary":10,"special":5},2,6,"g_close",1),
    "TestY1": bessel_scope("Y1",[("vf",10),("y1",10),("vfy0SC",5),("y1SC",5)],
                            {"ordinary":10,"special":5},2,6,"g_soclose",1),
    "TestYn": bessel_scope("Yn",[("vf",10),("y2",10),("yM3",10),("vfy0SC",5),("y2SC",5),("yM3SC",5)],
                            {"ordinary":20,"special":11},5,14,"g_close",1,True),
    "TestPow": {
        "tables": [("vf",10,1),("pow",10,1),("vfpowSC",75,2),("powSC",75,1)],
        "rows": {"ordinary":10,"special":75},
        "operation":"Pow","calls":2,"peers":0,"float_formats":7,
        "adapters":{"math.Copysign","math.Nextafter"},
        "helpers":("g_alike","g_close","g_tolerance"),"leaves":BASE["RUNTIMES"],
    },
    "TestGamma": {
        "tables": [("vf",10,1),("gamma",10,1),("vfgamma",71,2)],
        "rows": {"ordinary":10,"special":71},
        "operation":"Gamma","calls":2,"peers":0,"float_formats":6,
        "adapters":{"math.Copysign","math.IsInf"},
        "helpers":("g_alike","g_close","g_tolerance","g_veryclose"),
        "leaves": BASE["RUNTIMES"] | {
            "go_native_gamma": "be7beebc76abbff90679a702531183b4fb411fe954c41b2d19e9a01746fd7655",
            "go_native_trig": "6bd19116067f7ce4a23f91c2977178fcd6b9087a921992b9d7ffe856aef01501",
        },
    },
    "TestFrexp": {
        "tables": [("vf",10,1),("frexp",10,2),("vffrexpSC",5,1),("frexpSC",5,2),
                   ("vffrexpBC",8,1),("frexpBC",8,2)],
        "rows": {"ordinary":10,"special":5,"boundary":8,"result_columns":2},
        "operation":"Frexp","calls":3,"peers":0,"float_formats":9,
        "adapters":{"math.Copysign"},
        "helpers":("g_alike","g_tolerance","g_veryclose"),"leaves":SCALE_RUNTIME_LEAVES,
    },
    "TestLdexp": {
        "tables": [("vf",10,1),("frexp",10,2),("vffrexpSC",5,1),("frexpSC",5,2),("vfldexpSC",13,2),
                   ("ldexpSC",13,1),("vffrexpBC",8,1),("frexpBC",8,2),("vfldexpBC",10,2),("ldexpBC",10,1)],
        "rows": {"ordinary":10,"special":18,"boundary":18},
        "operation":"Ldexp","calls":5,"peers":0,"float_formats":15,
        "adapters":{"math.Copysign"},
        "helpers":("g_alike","g_tolerance","g_veryclose"),"leaves":SCALE_RUNTIME_LEAVES,
    },
    "TestCopysign": {
        "tables": [("vf",10,1),("copysign",10,1),("vfcopysignSC",3,1),("copysignSC",3,1)],
        "rows": {"ordinary":20,"special":3},
        "operation":"Copysign","calls":3,"peers":0,"float_formats":9,
        "adapters":set(),
        "helpers":("g_alike",),"leaves":SCALE_RUNTIME_LEAVES,
    },
    "TestModf": {
        "tables": [("vf",10,1),("modf",10,2),("vfmodfSC",4,1),("modfSC",4,2)],
        "rows": {"ordinary":10,"special":4,"result_columns":2},
        "operation":"Modf","calls":2,"peers":0,"float_formats":10,
        "adapters":{"math.Copysign"},
        "helpers":("g_alike","g_tolerance","g_veryclose"),"leaves":SCALE_RUNTIME_LEAVES,
    },
    "TestLgamma": {
        "tables": [("vf",10,1),("lgamma",10,2),("vflgammaSC",7,1),("lgammaSC",7,2)],
        "rows": {"ordinary":10,"special":7,"result_columns":2},
        "operation":"Lgamma","calls":2,"peers":0,"float_formats":6,
        "adapters":{"math.Log","math.Modf"},
        "helpers":("g_alike","g_close","g_tolerance"),
        "leaves": {name: BASE["RUNTIMES"][name] for name in ("go_ieee_scalar", "go_native_log")} | {
            "go_native_lgamma": "0b226e0ca16098dc1e2375d891c5a7f623f9a80d201ff6c100a52a76ea5fb67d",
            "go_native_trig": "6bd19116067f7ce4a23f91c2977178fcd6b9087a921992b9d7ffe856aef01501",
        },
    },
    "TestLog10": {
        "tables": [("vf",10,1),("log10",10,1),("vflogSC",7,1),("logSC",7,1)],
        "rows":{"ordinary":10,"exact_E":1,"special":7},
        "operation":"Log10","calls":3,"peers":1,"float_formats":9,
        "adapters":{"math.Abs","math.Copysign"},
        "helpers":("g_alike","g_tolerance","g_veryclose"),"leaves":LOG_VARIANT_LEAVES,
    },
    "TestLog2": {
        "tables": [("vf",10,1),("log2",10,1),("vflogSC",7,1),("logSC",7,1)],
        "rows":{"ordinary":10,"exact_E":1,"special":7,"exact_binary_powers":2098},
        "operation":"Log2","calls":4,"peers":2,"float_formats":10,
        "adapters":{"math.Abs","math.Ldexp","math.Copysign"},
        "helpers":("g_alike","g_tolerance","g_veryclose"),"leaves":LOG_VARIANT_LEAVES,
    },
    "TestLogb": {
        "tables": [("vf",10,1),("logb",10,1),("vflogbSC",4,1),("logbSC",4,1),
                   ("vffrexpBC",8,1),("logbBC",8,1)],
        "rows":{"ordinary":10,"special":4,"boundary":8},
        "operation":"Logb","calls":3,"peers":0,"float_formats":9,
        "adapters":set(),
        "helpers":("g_alike",),"leaves":LOG_VARIANT_LEAVES,
    },
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def receipt(cap, path, data):
    cap.keep(path, (json.dumps(data, indent=2, sort_keys=True) + "\n").encode())


def original_selection(data, stock, root):
    scope = SCOPES[root]
    power = root == "TestPow"
    gamma = root == "TestGamma"
    lgamma = root == "TestLgamma"
    bessel = scope.get("bessel", False)
    scale = root in ("TestFrexp", "TestLdexp", "TestModf", "TestCopysign")
    inverse = root in ERFINV_ROOTS
    erf_family = root in ("TestErf", "TestErfc") or inverse
    fma = root == "TestFMA"
    cpu_owned = power or gamma or erf_family
    log_variant = not (cpu_owned or lgamma or bessel or scale or fma)
    m = json.loads(data[("go2rust-manifest.json",)])
    assert m["schema"] == "go2rust-manifest/v1" and m["test_only_packages"] == [PACKAGE]
    rows = {r["go"]: r for r in m["files"]}
    assert len(rows) == len(m["files"]) == 4
    assert set(rows) == {"math/" + n for n in stock if n!="export_test.go"}
    proof = json.loads(data[("go2rust-stock-external-math.json",)])
    assert proof["schema"] == "go2rust-stock-external-math/v1"
    assert proof["non_nan_signbit_calls"] == 2
    assert proof["startup_owned_power_calls"] == (scope["calls"] if power else 0)
    assert proof.get("stock_log_variant", "") == (scope["operation"] if log_variant else "")
    assert proof.get("stock_log_variant_calls", 0) == (scope["calls"] if log_variant else 0)
    assert proof.get("stock_bessel_operation", "") == (scope["operation"] if bessel else "")
    assert proof.get("native_bessel_calls", 0) == (scope["calls"] if bessel else 0)
    assert proof.get("native_lgamma_calls", 0) == (scope["calls"] if lgamma else 0)
    assert proof.get("stock_ieee_scale_operation", "") == (scope["operation"] if scale else "")
    assert proof.get("stock_ieee_scale_calls", 0) == (scope["calls"] if scale else 0)
    assert proof.get("stock_log_peer_calls", 0) == scope["peers"]
    assert proof.get("startup_owned_gamma_calls", 0) == (scope["calls"] if gamma else 0)
    assert proof.get("startup_owned_erf_calls", 0) == (scope["calls"] if erf_family else 0)
    if inverse:
        assert proof.get("native_erfinv_calls") == scope["inverse_calls"]
        assert proof.get("native_erfinv_operation") == scope["inverse"].lower()
    else:
        assert not proof.get("native_erfinv_calls") and not proof.get("native_erfinv_operation")
    assert proof.get("native_fma_direct_calls", 0) == int(fma)
    assert proof.get("native_fma_portable_value_calls", 0) == int(fma)
    assert proof.get("read_only_table_ranges", 0) == int(gamma or fma)
    assert [(r["name"],r["go"],r["kind"],r["package"]) for r in proof["roots"] if r["selected"]] == [
        (root, "math/all_test.go", "unit", PACKAGE)
    ]
    assert len({(r["name"],r["go"]) for r in proof["roots"]}) == len(proof["roots"]) and len(proof["roots"]) > 100
    assert [(x["name"],x["rows"],x["width"]) for x in proof["tables"]] == scope["tables"]
    assert re.fullmatch(r"[0-9a-f]{64}", proof["ordinary_stock_dependency_sources_sha256"])
    float_report = json.loads(data[("go2rust-float-profile.json",)])
    assert float_report["go_profile"] == "go1.26.3-linux-amd64-v1" and float_report["test_only"] is True
    required_adapters = scope["adapters"] | {"math.Signbit", "math.IsNaN"}
    if not erf_family:
        required_adapters.add("math." + scope["operation"])
    else:
        assert sha(data[("licenses",ERF_NOTICE)]) == ERF_NOTICE_SHA
        if inverse:
            assert sha(data[("licenses",ERFINV_NOTICE)]) == ERFINV_NOTICE_SHA
    assert required_adapters <= set(float_report["adapters"])
    decimal = json.loads(data[("go2rust-go-shortest-float-profile.json",)])
    assert len(decimal["compiler_source_sha256"]) >= 6
    assert data[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                     b'edition = "2021"\npublish = false\n')
    group_id = "p_" + sha(PACKAGE.encode())[:16]
    group = Path("src","groups",group_id,"mod.rs")
    assert ("#[cfg(test)] #[path=\"groups/" + group_id + "/mod.rs\"] pub mod " + group_id + ";").encode() in data[("src","lib.rs")]
    glue = data[group.parts]
    chain = {Path("src","lib.rs"),group} | {Path(*p) for p in data if p[0] == "src" and len(p)==2 and p[1].endswith(".rs")}
    assert {Path("src", name+".rs") for name in scope["leaves"]} <= chain
    if not cpu_owned:
        assert Path("src", "go_native_exponential.rs") not in chain
    if fma:
        records = data[("src", "go_records.rs")]
        assert Path("src", "go_records.rs") in chain
        assert all(records.count(b"pub g_" + x + b": f64,") == 1 for x in (b"x", b"y", b"z", b"want"))
    for name, h in scope["leaves"].items():
        assert sha(data[("src",name+".rs")]) == h
    aliases = {}
    for go, r in rows.items():
        leaf = "f_" + sha(go.encode())[:16]
        rust = Path("src","ported",Path(go).with_suffix(".rs"))
        assert r == {"go":go,"rust":rust.as_posix(),"package":PACKAGE,"role":"test","sha256":sha(stock[Path(go).name])}
        assert (f'#[cfg(test)] #[path="../../{rust.relative_to("src").as_posix()}"] mod {leaf};\n').encode() in glue
        chain.add(rust)
        aliases[group.parent/"../.."/rust.relative_to("src")] = rust
        if Path(go).name != "all_test.go":
            assert data[rust.parts] == b"// Generated by go2rust. Do not edit.\n"
            continue
        leaf_source = data[rust.parts]
        marker = b"#[test]\nfn g_" + root.encode() + b"() {\n"
        assert leaf_source.count(marker) == 1 and leaf_source.count(b"#[test]") == 1
        body = leaf_source.split(marker,1)[1]
        assert body.count(b"append_go_shortest_f64(") == scope["float_formats"]
        assert leaf_source.count(b".is_sign_negative()") == 2
        start_mark = b"ExpStartupMode::capture_example_start()"
        if power:
            call = b"_g_stock_exp_startup.pow("
        elif gamma:
            call = b"crate::go_native_gamma::gamma("
            assert body.count(b"crate::go_native_trig::sin)") == scope["calls"]
            assert body.count(b"_g_stock_exp_startup.exp(_gx)") == scope["calls"]
            assert body.count(b"_g_stock_exp_startup.pow(_gx, _gy)") == scope["calls"]
        elif erf_family:
            call = b"crate::go_native_erf::" + scope["operation"].lower().encode() + b"_with_exp("
            assert body.count(b"_g_stock_exp_startup.exp(_g_stock_exp_argument)") == scope["calls"]
            if inverse:
                inverse_call=b"crate::go_native_erfinv::"+scope["inverse"].lower().encode()+b"("
                assert body.count(inverse_call)==scope["inverse_calls"]
                assert body.count(b"let _g_native_erfinv_x: f64 = ")==scope["inverse_calls"]
                assert body.count(b", crate::go_native_log::log_amd64)") == scope["inverse_calls"]
                # Both opposite genuine round-trip compositions, not
                # operation names detached from their live argument.
                assert body.count(b"let _g_native_erfinv_x: f64 = "+call)==1
                assert body.count(call+b"{ let _g_native_erfinv_x: f64 = ")==1
                start = b"bfeccccccccccccd" if root == "TestErfinv" else b"3fb999999999999a"
                stop = b"3feccccccccccccd" if root == "TestErfinv" else b"3ffe666666666666"
                step = b"3f847ae147ae147b"
                # Current legacy binary64 loop emitter preserves both
                # original local initialization/condition/post steps.
                # The repeated binary64 addition reaches 180 iterations
                # before the condition goes false, not an integer grid.
                assert body.count(start)>=2 and body.count(stop)>=2
                assert len([l for l in body.splitlines() if b"while " in l and b"g_x" in l and stop in l and b"<=" in l])==2
                assert len([l for l in body.splitlines() if b"g_x" in l and step in l and b"+" in l])==2
        elif bessel:
            call = b"crate::go_native_bessel_bindings::" + scope["operation"].lower().encode() + b"("
            pair = data[("src","go_native_bessel_bindings.rs")]
            assert b"sincos: crate::go_native_trig::sincos," in pair and b"cos: crate::go_native_trig::cos," in pair
            assert body.count(b"let _g_bessel_order: i64 = ") == (scope["calls"] if root in ("TestJn","TestYn") else 0)
        elif lgamma:
            call = b"crate::go_native_lgamma::lgamma("
            assert body.count(b"crate::go_native_trig::sin, crate::go_native_trig::cos)") == scope["calls"]
            assert body.count(b".g_f") == 4 and body.count(b".g_i") == 4
            assert leaf_source.count(b"pub struct g_fi {") == 1
        elif scale:
            call = b"crate::go_ieee_scalar::" + scope["operation"].lower().encode() + b"("
            if root in ("TestModf", "TestCopysign"):
                assert b"pub struct g_fi {" not in leaf_source
            else:
                assert body.count(b".g_f") == body.count(b".g_i") == scope["calls"] * 2
                assert leaf_source.count(b"pub struct g_fi {") == 1
            assert body.count(b"let _g_ieee_second = ") == (scope["calls"] if root in ("TestLdexp", "TestCopysign") else 0)
            if root == "TestCopysign":
                assert body.count(b"let _g_ieee_second = f64::from_bits(0xbff0000000000000_u64);") == 2
                assert body.count(b"let _g_ieee_second = f64::from_bits(0x3ff0000000000000_u64);") == 1
        elif fma:
            call = b"crate::go_native_mod_fma::fma("
            assert leaf_source.count(b"fn(f64, f64, f64) -> f64 = crate::go_stock_external_portable_fma::portable_for_alike;") == 1
            assert b"g_fmaC.with(|_| ());" in body and b"g_PortableFMA.with(|_| ());" in body
            assert body.index(b"g_fmaC.with(|_| ());") < body.index(b"g_PortableFMA.with(|_| ());")
            assert body.count(b"g_PortableFMA.with(|f| *f); _g_portable_fma(") == 1
            assert body.index(call) < body.index(b"_g_portable_fma(")
            assert body.count(b"rows[_gri as usize].clone()") == 1
        else:
            call = b"crate::go_native_log_variants::" + scope["operation"].lower().encode() + b"("
        assert body.count(call) == scope["calls"]
        assert body.count(b"let _g_table_len = ") == int(gamma or fma)
        init = [x.start() for x in re.finditer(rb"\.with\(\|_\| \(\)\);", body)]
        assert len(init) == len(scope["tables"]) + int(fma) and max(init) < body.index(call)
        if cpu_owned:
            assert body.index(start_mark) < min(init)
        else:
            assert start_mark not in body
            if root == "TestLog2":
                assert body.count(b"crate::go_ieee_scalar::ldexp(") == 1
            elif root != "TestLdexp":
                assert b"crate::go_ieee_scalar::ldexp(" not in body
        for helper in scope["helpers"]:
            assert leaf_source.count(b"fn " + helper.encode() + b"(") == 1
        result = group_id + "::" + leaf + "::g_" + root
    return chain, aliases, result


def snapshot_for_root(project, root):
    frozen = snapshot(project)
    if root not in ("TestErf", "TestErfc", *ERFINV_ROOTS):
        return frozen
    flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_DIRECTORY
    base = os.open(project, flags)
    try:
        notes = os.open("licenses", flags, dir_fd=base)
        try:
            with os.fdopen(os.open(ERF_NOTICE, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK,
                                   dir_fd=notes), "rb") as stream:
                meta = os.fstat(stream.fileno())
                assert stat.S_ISREG(meta.st_mode) and meta.st_nlink == 1 and meta.st_size == 1759
                raw = stream.read(1760)
                assert len(raw) == 1759 and sha(raw) == ERF_NOTICE_SHA
        finally:
            os.close(notes)
    finally:
        os.close(base)
    frozen = frozen | {("licenses",ERF_NOTICE):raw}
    if root not in ERFINV_ROOTS:
        return frozen
    base = os.open(project,flags)
    try:
        notes = os.open("licenses",flags,dir_fd=base)
        try:
            with os.fdopen(os.open(ERFINV_NOTICE,os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK,dir_fd=notes),"rb") as stream:
                meta=os.fstat(stream.fileno())
                assert stat.S_ISREG(meta.st_mode) and meta.st_nlink==1 and meta.st_size==1567
                raw=stream.read(1568)
                after=os.fstat(stream.fileno())
                assert len(raw)==1567 and sha(raw)==ERFINV_NOTICE_SHA
                assert (meta.st_ino,meta.st_size,meta.st_mtime_ns)==(after.st_ino,after.st_size,after.st_mtime_ns)
        finally:
            os.close(notes)
    finally:
        os.close(base)
    return frozen | {("licenses",ERFINV_NOTICE):raw}


class OwnedScaleCapture(Capture):
    """Inherit only the stable file receipt budget, never legacy child capture."""

    def __init__(self, scratch, sessions):
        super().__init__(scratch)
        self.sessions = sessions

    def run(self, argv, cwd, env, stem):
        assert not stem.suffix and stem.parent.is_dir()
        # Both streams have a strict live-byte cap. Budget for two streams,
        # and retain space for the existing exact per-stage receipt.
        limit = min(256 * 1024, max(0, self.remaining - 2048) // 2)
        status, out, err = self.sessions.command(stem.name, argv, cwd, env, stem.parent,
                                                 limit=limit, timeout=90)
        spent = len(out) + len(err) + (stem.with_suffix(".receipt.json")).stat().st_size
        assert spent <= self.remaining
        self.remaining -= spent
        self.keep(stem.with_suffix(".exit-status"), (str(status) + "\n").encode())
        if status:
            raise SystemExit(status if status > 0 else 128 - status)
        return out, err



def qualify(args, capture):
    evidence, compiler = args.evidence.resolve(), args.binary.resolve(strict=True)
    root = args.root
    scope = SCOPES[root]
    modes = MODES if root in ("TestPow","TestGamma","TestErf","TestErfc","TestFMA",*ERFINV_ROOTS) else {"host": ""}
    evidence.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="rg-stock-unit-math-") as tmp:
        work = Path(tmp).resolve()
        cap = capture(work)
        for n in ("home","tmp","empty","tools"):
            (work/n).mkdir(mode=0o700)
        clean = dict(HOME=str(work/"home"),TMPDIR=str(work/"tmp"),LC_ALL="C")
        host = clean | {"PATH":os.environ["PATH"]}
        go, git = (shutil.which(n, path=host["PATH"]) for n in ("go","git"))
        assert go and git
        isolated = clean | {"PATH":str(work/"empty")}
        go_env = host | dict(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOPROXY="off",
                GOSUMDB="off", GOVCS="*:off", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
                GOFLAGS="", GOEXPERIMENT="", GOMAXPROCS="2", GOTELEMETRY="off",
                GOCACHE=str(work/"go-cache"), GOMODCACHE=str(work/"go-modcache"))
        version, err = cap.run([go,"version"],work,go_env,evidence/"go-version")
        assert version == b"go version go1.26.3 linux/amd64\n" and not err
        goroot, err = cap.run([go,"env","GOROOT"],work,go_env,evidence/"go-root")
        assert not err
        original = Path(os.fsdecode(goroot.strip())).resolve(strict=True)
        assert original.is_dir() and not original.is_relative_to(work)
        inputs = {n:pin(original/"src"/"math"/n,h) for n,h in PINS.items()}
        for n, body in inputs.items():
            cap.keep(evidence/(n+".source"),body)
        provider_pins = (LGAMMA_PROVIDER if root == "TestLgamma" else BESSEL_PINS if scope.get("bessel")
                         else FMA_PINS if root == "TestFMA"
                         else SCALE_PINS if root in ("TestFrexp", "TestLdexp", "TestCopysign") else {})
        if root in ERFINV_ROOTS:
            provider_pins = ERFINV_PINS
        if root == "TestModf":
            provider_pins = SCALE_PINS | {"modf.go": "03f1cdef8c6a368d60a88a90edf5e0b1720f3789a068a6b74b840c28c9bb037d"}
        provider_inputs = {n:pin(original/"src"/"math"/n,h) for n,h in provider_pins.items()}
        for n, raw in provider_inputs.items():
            cap.keep(evidence/(n+".provider"),raw)
        # The stock-stdlib selector requires its source under the active
        # GOROOT. Translate against a private byte-identical installed SDK
        # copy so its real working source and archives can be retired.
        sdk = work/"go-sdk"
        shutil.copytree(original,sdk,symlinks=True)
        go_env |= {"GOROOT":str(sdk),"PATH":str(sdk/"bin")+os.pathsep+host["PATH"]}
        go = sdk/"bin"/"go"
        assert go.resolve(strict=True)==go and os.access(go,os.X_OK)
        for n, h in PINS.items():
            assert pin(sdk/"src"/"math"/n,h)==inputs[n]
        for n, raw in provider_inputs.items():
            assert pin(sdk/"src"/"math"/n,provider_pins[n]) == raw
        here = HERE.parents[1]
        revision, tree = [cap.run([git,"--no-replace-objects","rev-parse",rev],here,host,evidence/t)[0].decode().strip()
                          for rev,t in (("HEAD","commit"),("HEAD^{tree}","tree"))]
        assert revision == os.environ.get("GITHUB_SHA",revision)
        with compiler.open("rb") as fd:
            checksum = hashlib.file_digest(fd,"sha256").hexdigest()
        receipt(cap,evidence/"provenance.json",{"commit":revision,"tree":tree,"compiler_sha256":checksum,
                 "GO_stock_math_inputs":PINS | provider_pins,"Go_file_profile":PROFILE,"scope":("One unmodified stock math.TestPow; 10 finite and 75 special rows." if root == "TestPow"
                          else f"One unmodified stock math.{root}.")})
        exe, emitted = work/"native-math-test", work/"translated"
        cap.run([go,"test","-p=1","-pgo=off","-gcflags=all=-d=variablemakethreshold=0","-c","-o",exe,"math"],
                work,go_env,evidence/"native-build")
        for mode, gd in modes.items():
            out, err = cap.run([exe,"-test.run","^"+root+"$","-test.v","-test.count=1"],work,
                               isolated | {"GODEBUG":gd},evidence/("go-"+mode))
            assert not err and re.findall(rb"(?m)^=== RUN   (\w+)$",out)==[root.encode()]
            assert re.findall(rb"(?m)^--- PASS: (\w+) ",out)==[root.encode()]
        cap.run([compiler,"translate","--source",sdk/"src","--stock-stdlib","--package","./math",
                 "--tests","stock-external-unit","--stock-external-root",root,"--append-profile",PROFILE,
                 "--rust-layout","legacy","--postprocess","none","--out",emitted],work,go_env,evidence/"translate")
        frozen = snapshot_for_root(emitted, root)
        archive = evidence/"generated"
        restore(archive,frozen)
        assert snapshot_for_root(archive, root)==frozen
        chain,aliases,test = original_selection(frozen,inputs,root)
        for n, h in PINS.items():
            assert pin(sdk/"src"/"math"/n,h)==inputs[n]
        for n, raw in provider_inputs.items():
            assert pin(sdk/"src"/"math"/n,provider_pins[n]) == raw
        for name in ("go-sdk","go-cache","go-modcache","translated"):
            dst = work/name
            if dst.exists():
                shutil.rmtree(dst)
            assert not dst.exists()
        exe.unlink()
        assert not exe.exists()
        direct = isolated
        # Use only the provider already installed by the repository toolchain
        # action. Invoking a rustup proxy can install into the private HOME.
        configured = os.environ.get("RUSTUP_HOME")
        rustup = Path(configured) if configured else Path(os.environ["HOME"]) / ".rustup"
        assert rustup.is_absolute()
        sysroot = (rustup / "toolchains" / "1.93.1-x86_64-unknown-linux-gnu").resolve(strict=True)
        sysbin = (sysroot / "bin").resolve(strict=True)
        tools = work / "tools"
        for n in ("rustc", "cargo", "rustdoc"):
            real = (sysbin / n).resolve(strict=True)
            assert real == sysbin / n and real.is_file() and os.access(real, os.X_OK)
            (tools / n).symlink_to(real)
        for n in ("cc", "gcc", "ar", "as", "ld"):
            tool = shutil.which(n, path=host["PATH"])
            assert tool
            (tools / n).symlink_to(Path(tool).resolve(strict=True))
        rust = clean | dict(PATH=str(tools), CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="2", CARGO_INCREMENTAL="0")
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        out, err = cap.run([tools / "rustc", "--print", "sysroot"], work, rust, evidence / "rust-sysroot")
        assert not err and Path(out.decode().strip()).resolve(strict=True) == sysroot
        for n in ("cargo", "rustc"):
            out, err = cap.run([tools / n, "--version"], work, rust, evidence / (n + "-version"))
            assert not err and out.startswith((n + " 1.93.1 ").encode())
        for level in ("debug","release"):
            crate,target,cargo_home = (work/(level+"-"+n) for n in ("crate","target","cargo"))
            cargo_home.mkdir(mode=0o700)
            restore(crate,frozen)
            proof = evidence/level
            proof.mkdir(mode=0o700)
            flags = ["--release"] if level=="release" else []
            out, _ = cap.run([tools/"cargo","test","--no-run","--lib","--offline","--locked",
                              "--message-format=json",*flags],crate,rust | {"CARGO_HOME":str(cargo_home),
                              "CARGO_TARGET_DIR":str(target)},proof/"build")
            binary, deps, linked = linked_test(out,target,level,crate,frozen,chain,aliases)
            cap.keep(proof/"rustc-dep-info.txt",deps)
            out, err = cap.run([binary,"--list","--format","terse"],work,direct,proof/"list")
            assert not err and out==(test+": test\n").encode()
            for mode, gd in modes.items():
                out, err = cap.run([binary,"--exact",test,"--test-threads","1","--nocapture"],work,
                                   direct | {"GODEBUG":gd},proof/("rust-"+mode))
                assert not err and b"1 passed; 0 failed" in out
                assert re.findall(rb"(?m)^test (.+) \.\.\. ok$",out)==[test.encode()]
            assert snapshot_for_root(crate, root)==snapshot_for_root(archive, root)==frozen
            receipt(cap,proof/"receipt.json",{"exact_root":test,"linked":linked,"dep_sha256":sha(deps),
                    "private_GOROOT_and_Go_cache_retired":True,"direct_path_has_no_Go":True,"CPU_modes":modes})
        result = {"unchanged_original":[root], "complete_native_debug_release_parity":True,
                  "full_stock_math_package_credit":False, "fixed_go_testdir_credit":0,
                  "authored_coverage_credit":0}
        if root == "TestPow":
            result |= {"finite_rows":10, "special_rows":75}
        else:
            result["scope_rows"] = scope["rows"]
        receipt(cap,evidence/"result.json",result)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--binary", type=Path, required=True)
    p.add_argument("--evidence", type=Path, required=True)
    p.add_argument("--root", choices=tuple(SCOPES), default="TestPow")
    p.add_argument("--cleanup-marker", type=Path)
    args = p.parse_args()
    # Old external unit invocations retain their existing path. The
    # new scopes share one live private output and group-custody adapter.
    bounded_roots = ("TestModf", "TestCopysign", "TestFMA", *ERFINV_ROOTS)
    if args.root not in bounded_roots:
        if args.cleanup_marker is not None:
            p.error("cleanup-marker is only for a selected bounded stock unit")
        qualify(args, Capture)
        return
    if args.cleanup_marker is None:
        p.error("the selected bounded stock unit requires a private cleanup-marker")
    marker = args.cleanup_marker.absolute()
    assert marker.parent.resolve(strict=True) == marker.parent
    assert marker.parent != args.evidence.absolute() and args.evidence.absolute() not in marker.parents
    assert not marker.exists() and not marker.is_symlink()
    helper = HERE / "private-replay-sessions.py"
    pin(helper, "90589a16701b003d5325701d1a5f8d5533c8ca418546964d96735fa36ef00aa6")
    custody = runpy.run_path(str(helper))
    sessions = custody["ProcessSessions"]()
    # External workflow allows 390s including group cleanup and receipt.
    sessions.deadline = min(sessions.deadline, time.monotonic() + 330)
    previous = signal.signal(signal.SIGTERM, sessions.request_stop)
    try:
        qualify(args, lambda work: OwnedScaleCapture(work, sessions))
    finally:
        signal.signal(signal.SIGTERM, previous)
        if not sessions.active and not sessions.interrupted:
            custody["put"](marker.parent, marker.name, custody["CHILD_SESSIONS_REAPED"])


if __name__ == "__main__":
    main()
