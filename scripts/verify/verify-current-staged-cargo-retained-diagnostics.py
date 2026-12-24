#!/usr/bin/env python3
"""Rejoin two already actual current staged Cargo diagnostic qualifications.

The current checkout has the same exact compiler source tree. No compiler,
Go, Cargo, Rust, old translator, historical native or application execution.
Only the two actual disclosed retained artifact byte rosters are admitted.
Physical source checks are independent consistency, not a signature on a
locally editable source map.
"""
import argparse
import base64
from collections import Counter
import hashlib
import json
from pathlib import Path, PurePosixPath
import stat
import sys
import zipfile

COMPILER_TREE="21ca23adb52fbfd32ed2cb39a356260216570eea"
COMPILER=(37944445,"a0ad471b48ce1abbb078c3f00300034ff4710f86ac2d1fceb205e6dc0e7ec19a")
LEGACY_OUTER=(20885904,"7604cde2f348fb901c370e1510940d4afedbd48643b0cdb756bb886ce4f5885e",78,39159439)
ORDINARY_OUTER=(20785807,"e82460bd0625b5ec8a1b772dbee7c237d9aadbb0f13adc54714266b5345f6b14",34,38677348)
LEGACY_PINS={
    "typed-ir-cargo-diagnostics-legacy-hand-resume/RESULT.json": (1602,"3c6be380a3b6256a0180386c83a13795b6183b543520abd87844951ca5429b75"),
    "typed-ir-cargo-diagnostic-compiler": (37944445,"a0ad471b48ce1abbb078c3f00300034ff4710f86ac2d1fceb205e6dc0e7ec19a"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/actual-cargo.stderr": (272,"e3ec939ee52dbe248cd041bd67ccc5201eed96fd30295f1f6c833568af998e12"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/actual-cargo.stdout": (53358,"47499dc9e14db0f41b45a234846a257a98f302793ac3a0b4651e81bf11646eb6"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/diagnose-rust.request.json": (966,"4aeadcbb0051dcb242114dfbfcb10e068d65a4dcb6b05d8a128867ba8522c8b7"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/diagnose-rust.status.json": (12,"038e27db5b811e5f415e53a0f414b3f26f1c3da565e96ae78d384c8a69de25e4"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/diagnose-rust.stderr": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/diagnose-rust.stdout": (579,"883a8e137f26a1076ba8c8ffd134c56358735f41742cb63a0c2a737c2507d13a"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/Cargo.lock": (91,"b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/Cargo.toml": (85,"e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/LICENSE-Go": (1453,"911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/PATENTS-Go": (1303,"96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/go2rust-generated-ownership.json": (6367,"baf03caf2c60db88d023a06853e72bc0a442ea3908098f4f4a11b18a471b4e51"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/go2rust-manifest.json": (821,"371f13312d37d2db6b063a53a8b42800cddac638e452f22fe8904c0ac5a87ac3"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/go2rust-manual-adapters.json": (1502,"18d09a5226c3ddfe29753abfdd1ffb6917253991a06f7fd5e1836d559bd3caee"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/go2rust-manual-maintenance.json": (2325,"6824a145d73690b95e8946601b7332b85a342cbd1cf8ff1cbdd13f3fbd8cbcbf"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/go2rust-typed-ir.json": (309,"d322bfa7777f9b957e43a61cb3a154498b6939b1c3ddd8e7353673ec940adbeb"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go/bias.rs": (458,"e44ac443ba28778fc34305480191823c83258546a6fd0ba0deff3de8e1ec7547"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go/main.rs": (4415,"614a242d9512effa953380fc762c83671d6f65e0cf0fc8b2ee45f5d1d60006b0"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go/tally.rs": (711,"33cdf15b3df90719a9e72ca14aa6e468a5a34b826a2a800fb91d99e2d4b12abb"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go_callable.rs": (4108,"a2955b4fb72f0f61b082d7a7e52b0c6f05adec74269b5a8b755cd8f3110d9c76"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go_exit.rs": (4859,"f5549c4bf4c456e3a59b3f6bb8e6606ee6dfad61582b8b2ae80bd86ecfe173e8"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go_fmt_scalar.rs": (77656,"bc42770d4fa2e8acb1e9b25c8a263168f65af5f70987eb892710fea7fc065f8d"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go_interface.rs": (21738,"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go_interface_std.rs": (10778,"64a8315fe4d6850f184882cf0598347e5d034f26306fa3e5b9a2de8d16922b76"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go_manual_readonly.rs": (1205,"f9945ba29ed87976f5c772871eefbb68bd3b916cb2cb12f998baf58bf7381204"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go_map.rs": (6971,"1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go_memory.rs": (23139,"99abe17911ff4bf82aeb36a482658ff210d5482ca366b468618b39070dacaab8"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go_memory_types.rs": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/go_string_range.rs": (2044,"b2a6ac01924729dc83eebbc3070b9c4e4d4096f5c60ebd26fe445ebd1bfa86ee"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/ir_pkg_1_g_main.rs": (260,"696475cbe43cd557e13569ff7bc96a63b061a44c3b7f19e89b4a0983441d9694"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/main.rs": (467,"3f492dd54befe6e92195f7b83fbd37e031d3ffdf6c44334eaa463e89926497b7"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/manual_adapter_1.rs": (504,"2efc73d45e8ba9bca5b0e1924ff5633b22784a07959ce4e93ead6549dfa9cb23"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/manual_adapter_1_source.rs": (417,"01bb4429f7577814e3b55e7c9dce4397f10e6e7342b76a03d8d0526e92d50c23"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/generated-manualEdit/src/typed_ir_runtime.rs": (279,"0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/legacy-rust-check.json": (235209,"84b3838f41e489bf3265d35d65ab2b32c412e0a8619d2deb9db55ac3006b6b85"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-custody-stop/STOP.json": (294,"70ed3501acb2f347a5d8609ceb75bb5a57c0ed4cfd7fbd9bdfcf707b00efb135"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-custody-stop/diagnose-rust.request.json": (938,"93e309d97811e68d389cda0428245997965eb2736d0576fa1e890d8eac7eca18"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-custody-stop/diagnose-rust.status.json": (12,"038e27db5b811e5f415e53a0f414b3f26f1c3da565e96ae78d384c8a69de25e4"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-custody-stop/diagnose-rust.stderr": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-custody-stop/diagnose-rust.stdout": (197,"eab770290421833f639f23639d87ecf8a21500644a2ad3a8b82a3ac090db0d83"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-custody-stop/legacy-rust-check.json": (295,"62a1e07ca866fefd3c013e127efd2f063782075617cd4733321652d7741013db"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-failure/manualEdit-debug-build.request.json": (916,"e1ec34b9b68f20f5665cb946433f7a13f22e0d94ff35a3f1cdf6274b73d5b4ce"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-failure/manualEdit-debug-build.status.json": (192,"da658fb57ffd7b18f978dd281f4492fd3eaa364c07c5c1f546489f1577bfb645"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-failure/manualEdit-debug-build.stderr": (5708,"d24dfa7a7b21b09c224bffed4716deb5f868b84b0975d55568d7d13a63fdfbc5"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-failure/manualEdit-debug-build.stdout": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/RESULT.json": (993,"1f0ec5b3f24eaa196952f15df471e8f657563831f40390341c688b930de9e5d3"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/diagnose-rust.request.json": (373,"29070684b6a4319104f1cb25d41ddd23abaea691bb69895433a99a82ae4b29a4"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/diagnose-rust.status.json": (190,"99a97c67543706528a372bf6cf49d70d298dc8b7b2ed7881869235793159277c"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/diagnose-rust.stderr": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/diagnose-rust.stdout": (231,"174ae86c2aa2fabd686592a03e4139c556b5943554d4aab349246ceb4e9647c4"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/Cargo.lock": (91,"b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/Cargo.toml": (85,"e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/LICENSE-Go": (1453,"911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/go2rust-manifest.json": (326,"1f30c2de191f39cd8ebb4df239393cf0185ea84fd60bf06d9aeb171d089cae96"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/PATENTS-Go": (1303,"96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/go2rust-rust-source-map.json": (7674,"f3473d83733c70554198e02f3735bbea401cd8c48f563372575f79a8ad5d33ad"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/go2rust-typed-ir.json": (311,"fe35d1c425b19133736cd4a0b14f1f389ce0f413b843d548a15cf789af31b143"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/go/main.rs": (10477,"b62faa1aa341ec8331201dfac0ba0a21c6f1a0c9116841f0c7219d4b9cd22985"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/go_callable.rs": (4108,"a2955b4fb72f0f61b082d7a7e52b0c6f05adec74269b5a8b755cd8f3110d9c76"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/go_exit.rs": (4859,"f5549c4bf4c456e3a59b3f6bb8e6606ee6dfad61582b8b2ae80bd86ecfe173e8"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/go_fmt_scalar.rs": (77656,"bc42770d4fa2e8acb1e9b25c8a263168f65af5f70987eb892710fea7fc065f8d"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/go_interface.rs": (21738,"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/go_interface_std.rs": (12871,"eae27509cff21c9b9df41e8045daa65f48517d9f6fe97e48701519b829b4e254"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/go_map.rs": (6971,"1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/go_memory_types.rs": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/go_memory.rs": (23139,"99abe17911ff4bf82aeb36a482658ff210d5482ca366b468618b39070dacaab8"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/go_string_range.rs": (2044,"b2a6ac01924729dc83eebbc3070b9c4e4d4096f5c60ebd26fe445ebd1bfa86ee"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/ir_pkg_1_g_main.rs": (388,"14ceb93742f79d325f84b41af6c77cd33efd8a658b36a8debf3134b8a4610f64"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/main.rs": (421,"def952d9e15f07e8c4be2d586f9e9e48aa19dce87a487581210d6c1e97d97b4f"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/generated/src/typed_ir_runtime.rs": (279,"0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/rust-check.json": (560507,"097e061617ceb5710610f120ab5f76588ae62da5472a5eced9004214c3c863dd"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/source/go.mod": (41,"c50ac42331f66282c5461d4432f1436a76f31075562192435b6be62cbafe53d9"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/source/main.go": (910,"fb341525ab6aa908f3f65ca0b48b7923de328a9bf735ed24ecbecd425e855bce"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/translate.request.json": (505,"89d21c06b4886536ca1bb2ef265e2f1586a63a40de27d6fc8b6062f7fe32f341"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/translate.status.json": (190,"ddb0c26661980515749215a825b7197d19f000901577d1965678958cafe43feb"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/translate.stderr": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "typed-ir-cargo-diagnostics-legacy-hand-resume/prior-positive/translate.stdout": (45,"015b104d274d16e1da471698a31feb54b7063333a9f7f4715a936a5062550868"),
}
ORDINARY_PINS={
    "staged-ordinary-cargo-proof/ACTUAL-STAGED-PRIMARY-OWNERS.json": (865,"365f1a3dfaf89d82abf25b8ddcd7401e3fc9b16c38d144b762fd5b4853fd7e14"),
    "staged-ordinary-compiler": (37944445,"a0ad471b48ce1abbb078c3f00300034ff4710f86ac2d1fceb205e6dc0e7ec19a"),
    "staged-ordinary-cargo-proof/RESULT.json": (972,"d363dd81a7f15c190151bc3f7389b3de915725f1270919c3057610affd430334"),
    "staged-ordinary-cargo-proof/diagnose-rust.request.json": (339,"ec50ea1027bf8ddf2c733d3b3dc3b8c533955f7caffa701f1ce8b4bd4b55565a"),
    "staged-ordinary-cargo-proof/diagnose-rust.status.json": (190,"6c43df2bb6f92f472e330c5a99329fae5b6c05d94e5704bb82ea2a970d9eaf29"),
    "staged-ordinary-cargo-proof/diagnose-rust.stderr": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "staged-ordinary-cargo-proof/diagnose-rust.stdout": (223,"a465c91749dd455c65a26cb6894d1901409ab285557eb6d35df70c9a64ede162"),
    "staged-ordinary-cargo-proof/generated/Cargo.lock": (91,"b4f98944171cdf2b0dc73f188b8575003f630c29bcb2735808e9a692ea715771"),
    "staged-ordinary-cargo-proof/generated/Cargo.toml": (85,"e6f2cd0034bb888ab72279fb958b1afe7825bda9e98fe93b4283a145afb190b7"),
    "staged-ordinary-cargo-proof/generated/LICENSE-Go": (1453,"911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"),
    "staged-ordinary-cargo-proof/generated/PATENTS-Go": (1303,"96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"),
    "staged-ordinary-cargo-proof/generated/go2rust-manifest.json": (326,"1f30c2de191f39cd8ebb4df239393cf0185ea84fd60bf06d9aeb171d089cae96"),
    "staged-ordinary-cargo-proof/generated/go2rust-rust-source-map.json": (7674,"f3473d83733c70554198e02f3735bbea401cd8c48f563372575f79a8ad5d33ad"),
    "staged-ordinary-cargo-proof/generated/go2rust-typed-ir.json": (311,"fe35d1c425b19133736cd4a0b14f1f389ce0f413b843d548a15cf789af31b143"),
    "staged-ordinary-cargo-proof/generated/src/go/main.rs": (10477,"b62faa1aa341ec8331201dfac0ba0a21c6f1a0c9116841f0c7219d4b9cd22985"),
    "staged-ordinary-cargo-proof/generated/src/go_callable.rs": (4108,"a2955b4fb72f0f61b082d7a7e52b0c6f05adec74269b5a8b755cd8f3110d9c76"),
    "staged-ordinary-cargo-proof/generated/src/go_exit.rs": (4859,"f5549c4bf4c456e3a59b3f6bb8e6606ee6dfad61582b8b2ae80bd86ecfe173e8"),
    "staged-ordinary-cargo-proof/generated/src/go_fmt_scalar.rs": (77656,"bc42770d4fa2e8acb1e9b25c8a263168f65af5f70987eb892710fea7fc065f8d"),
    "staged-ordinary-cargo-proof/generated/src/go_interface.rs": (21738,"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"),
    "staged-ordinary-cargo-proof/generated/src/go_interface_std.rs": (12871,"eae27509cff21c9b9df41e8045daa65f48517d9f6fe97e48701519b829b4e254"),
    "staged-ordinary-cargo-proof/generated/src/go_map.rs": (6971,"1db3049c45580454fc6a5c727bccb1caca6af397428fd1b0c3e5946087be1116"),
    "staged-ordinary-cargo-proof/generated/src/go_memory.rs": (23139,"99abe17911ff4bf82aeb36a482658ff210d5482ca366b468618b39070dacaab8"),
    "staged-ordinary-cargo-proof/generated/src/go_memory_types.rs": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "staged-ordinary-cargo-proof/generated/src/go_string_range.rs": (2044,"b2a6ac01924729dc83eebbc3070b9c4e4d4096f5c60ebd26fe445ebd1bfa86ee"),
    "staged-ordinary-cargo-proof/generated/src/ir_pkg_1_g_main.rs": (388,"14ceb93742f79d325f84b41af6c77cd33efd8a658b36a8debf3134b8a4610f64"),
    "staged-ordinary-cargo-proof/generated/src/main.rs": (421,"def952d9e15f07e8c4be2d586f9e9e48aa19dce87a487581210d6c1e97d97b4f"),
    "staged-ordinary-cargo-proof/generated/src/typed_ir_runtime.rs": (279,"0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"),
    "staged-ordinary-cargo-proof/rust-check.json": (552463,"4d897908e470d9c7ca8d6d8d62134211d8572f4b360c014a82362c9a840b9fa7"),
    "staged-ordinary-cargo-proof/source/go.mod": (41,"c50ac42331f66282c5461d4432f1436a76f31075562192435b6be62cbafe53d9"),
    "staged-ordinary-cargo-proof/source/main.go": (910,"fb341525ab6aa908f3f65ca0b48b7923de328a9bf735ed24ecbecd425e855bce"),
    "staged-ordinary-cargo-proof/translate.request.json": (471,"6aa8b18177b031396df176a50bfd89a1cacaa9840eb19848d1e2a5357ad004c3"),
    "staged-ordinary-cargo-proof/translate.status.json": (190,"ddb0c26661980515749215a825b7197d19f000901577d1965678958cafe43feb"),
    "staged-ordinary-cargo-proof/translate.stderr": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "staged-ordinary-cargo-proof/translate.stdout": (45,"015b104d274d16e1da471698a31feb54b7063333a9f7f4715a936a5062550868"),
}
LEGACY="typed-ir-cargo-diagnostics-legacy-hand-resume/"
ORDINARY="staged-ordinary-cargo-proof/"
HAND="src/manual_adapter_1_source.rs"
BRIDGE="src/manual_adapter_1.rs"
OLD_ID="go.func/v1:example.invalid/independent/ridgestamps#Tally"
ORDINARY_SPANS={"go.func/v1:example/typed-ir-control#main":14,"go.func/v1:example/typed-ir-control#calculate":48,"go.func/v1:example/typed-ir-control#jump":6,"go.func/v1:example/typed-ir-control#compound":2,"go.func/v1:example/typed-ir-control#contextual":8,"go.func/v1:example/typed-ir-control#pair":4,"go.func/v1:example/typed-ir-control#positive":4,"go.func/v1:example/typed-ir-control#change":4}

def req(ok,why):
    if not ok:raise ValueError(why)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def object_pairs(rows):
    out={}
    for key,value in rows:
        req(key not in out,"duplicate retained JSON key")
        out[key]=value
    return out

def doc(raw):
    return json.loads(raw,object_pairs_hook=object_pairs)

def canon(obj):
    return json.dumps(obj,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode()

def roster(path,outer,pins):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
        "different exact retained raw artifact location")
    whole=path.read_bytes()
    req((len(whole),sha(whole))==outer[:2],"different exact retained raw artifact")
    from io import BytesIO
    result={}
    expanded=0
    with zipfile.ZipFile(BytesIO(whole)) as z:
        for entry in z.infolist():
            name=entry.filename
            p=PurePosixPath(name)
            req(name in pins and name not in result and not p.is_absolute()
                and p.as_posix()==name and not any(part in (".","..") for part in p.parts)
                and not entry.is_dir() and not entry.flag_bits&1
                and stat.S_IFMT(entry.external_attr>>16) in (0,stat.S_IFREG)
                and entry.file_size==pins[name][0],"different exact retained regular member")
            raw=z.read(entry)
            req((len(raw),sha(raw))==pins[name],"different retained physical member: "+name)
            expanded+=len(raw)
            result[name]=raw
    req(set(result)==set(pins) and len(result)==outer[2] and expanded==outer[3],
        "different complete actual retained member census")
    return result

def snapshot(members,prefix):
    files={k[len(prefix):]:v for k,v in members.items() if k.startswith(prefix)}
    req(files and all(k for k in files),"missing actual generated physical files")
    return files

def source_map_and_process(report,files,scope,ok):
    req(report["schema"]=="go2rust-rust-check-diagnostics/v1"
        and report["map_scope"]==scope and report["source_intact"] is True
        and report["checked_source_intact"] is True
        and report["phase"]==("complete" if ok else "cargo_check")
        and report["status"]==("checked" if ok else "failed"),"different actual private check receipt/status")
    source=PurePosixPath(report["generated_project"])
    checked=PurePosixPath(report["checked_project"])
    work=PurePosixPath(report["check_cwd"])
    req(source.is_absolute() and checked.is_absolute() and checked==work/"project" and source!=checked
        and work.name.startswith("go2rust-rust-diagnostics-")
        and not checked.is_relative_to(source) and not source.is_relative_to(checked),
        "actual retained Cargo did not check separate private project")
    digest=sha(canon({p:sha(raw) for p,raw in files.items()}))
    req(report["checked_snapshot_sha256"]==report["project_snapshot_sha256"]==digest,
        "different actual original and checked snapshot digest")
    meta=report["cargo_metadata"]
    m=doc(base64.b64decode(meta["stdout"],validate=True))
    req(meta["status"]=={"exited":True,"exit_code":0}
        and meta["cwd"]==str(work) and m["workspace_root"]==str(checked)
        and m["target_directory"]==str(work/"target") and len(m["packages"])==1
        and m["packages"][0]["manifest_path"]==str(checked/"Cargo.toml")
        and m["packages"][0]["id"]==report["package_id"],
        "different actual retained Cargo metadata identity")
    argv=report["check_argv"]
    req(argv[1:]==["check","--locked","--offline","--message-format=json","--manifest-path",
        str(checked/"Cargo.toml"),"--target","x86_64-unknown-linux-gnu",
        "--target-dir",str(work/"target"),"--bin","go2rust-output"],
        "different actual retained Cargo process command")
    map_value=report["source_map"]
    req(map_value["schema"]=="go2rust-rust-source-map/v1" and map_value["scope"]==scope,
        "different exact retained source map")
    if ok:
        map_raw=files["go2rust-rust-source-map.json"]
        req(doc(map_raw)==map_value and sha(map_raw)==report["source_map_sha256"],
            "different actual emitted map bytes")
        marker="go2rust-rust-source-map.json"
    else:
        req("go2rust-rust-source-map.json" not in files and map_value["emitted_functions"]==0
            and map_value["ownership"]==doc(files["go2rust-generated-ownership.json"]),
            "different actual prior v1 receipt-backed legacy-only map")
        marker="go2rust-generated-ownership.json"
    ownership=map_value["ownership"]["files"]
    req(len(ownership)==len(files)-1 and {r["path"] for r in ownership}==set(files)-{marker}
        and all((r["bytes"],r["sha256"])==(len(files[r["path"]]),sha(files[r["path"]])) for r in ownership),
        "different complete actual generated ownership bytes")
    map_files={r["path"]:r for r in map_value["files"]}
    req(len(map_files)==len(map_value["files"])
        and all(r["sha256"]==sha(files[path]) for path,r in map_files.items()),
        "different physical actual mapped Rust source bytes")
    cargo=report["cargo_check"]
    req(cargo["process"]["exited"] is True and cargo["process"]["exit_code"]==(0 if ok else 101)
        and cargo["succeeded"] is ok and cargo["build_finished"] is ok
        and cargo["stream_issues"]==[] and cargo["source_map_issues"]==[],
        "different retained actual Cargo process and diagnostics completeness")
    raw_stdout=base64.b64decode(cargo["stdout"],validate=True)
    raw_stderr=base64.b64decode(cargo["stderr"],validate=True)
    events=[(j+1,doc(line)) for j,line in enumerate(raw_stdout.split(b"\n")) if line.strip()]
    req(events and events[-1][1]["reason"]=="build-finished" and events[-1][1]["success"] is ok
        and cargo["events"]==[{"record":j,"reason":e["reason"]} for j,e in events],
        "different actual raw Cargo JSON event receipt")
    messages=[(j,e) for j,e in events if e["reason"]=="compiler-message"]
    req(len(messages)==len(cargo["diagnostics"]),"different full actual compiler message census")
    for row,(number,event) in zip(cargo["diagnostics"],messages,strict=True):
        req(row["record"]==number and row["compiler_message"]==event and row["package_id"]==report["package_id"]
            and event["package_id"]==report["package_id"],"different actual complete compiler message")
    return map_files,cargo,raw_stdout,raw_stderr,checked

def primary_mapped(diag,map_files,files,checked):
    owners=[]
    raw_spans=diag["compiler_message"]["message"]["spans"]
    primary={j:span for j,span in enumerate(raw_spans) if span["is_primary"]}
    reported={r["span_index"]:r for r in diag["span_mappings"] if r["primary"] and not r["children"]}
    req(set(primary)==set(reported),"different actual primary span census")
    for j,raw in primary.items():
        r=reported[j]
        name=raw["file_name"]
        path=next((p for p in map_files if name in (p,str(checked/p))),None)
        possible=[]
        if path is not None and raw["expansion"] is None:
            possible=[x for x in map_files[path]["ranges"]
                if x["rust_start"]<=raw["byte_start"]<raw["byte_end"]<=x["rust_end"]]
        req(r["file_name"]==name and r["byte_start"]==raw["byte_start"] and r["byte_end"]==raw["byte_end"],
            "different physical primary span coordinates")
        if len(possible)==1:
            actual=possible[0]
            req(r["status"]=="mapped" and r["rust_path"]==path
                and r["rust_sha256"]==sha(files[path]) and r["range"]==actual,
                "different independently rejoined mapped primary physical range")
            owners.append((actual["declaration_id"],actual["ownership"]))
        else:
            req(r["status"]!="mapped" and "range" not in r,"unproved primary span obtained source ownership")
    expected=[{"declaration_id":d,"ownership":o} for d,o in sorted(set(owners))]
    req(diag["primary_owners"]==expected,"different exact primary owner groups")
    return owners

def verify_legacy(m):
    result=doc(m[LEGACY+"RESULT.json"])
    report=doc(m[LEGACY+"legacy-rust-check.json"])
    files=snapshot(m,LEGACY+"generated-manualEdit/")
    maps,cargo,stdout,stderr,checked=source_map_and_process(report,files,"legacy_manual_only",False)
    req(result["status"]=="PASS" and result["compiler_sha256"]==COMPILER[1]
        and result["historical_original_pair_status"]=="FAILED" and result["historical_original_build_exit"]==101
        and result["actual_diagnostic_cli_exit"]==2 and result["ordinary_positive_reexecuted"] is False
        and result["old_go_translation"] is False and result["prior_legacy_source_custody_stop_preserved"] is True
        and result["native_execution"] is False and result["application_execution"] is False
        and result["new_source_acquisition"] is False,"different prior actual legacy qualification result")
    req(doc(m[LEGACY+"diagnose-rust.status.json"])["exit"]==2
        and doc(m[LEGACY+"prior-custody-stop/legacy-rust-check.json"])["phase"]=="source_custody"
        and stdout==m[LEGACY+"actual-cargo.stdout"] and stderr==m[LEGACY+"actual-cargo.stderr"],
        "different preserved old failure or actual raw new Cargo check")
    req(set(maps)=={"src/go/bias.rs","src/go/main.rs","src/go/tally.rs",HAND,BRIDGE}
        and all(maps[path]["ranges"]==[] for path in ("src/go/bias.rs","src/go/main.rs","src/go/tally.rs")),
        "legacy map claims invented original generated range")
    expected=({"rust_start":0,"rust_end":417,"declaration_id":OLD_ID,"ownership":"handwritten_adapter",
        "go_file":"tally.go","go_start":14,"go_end":206,
        "go_sha256":"afb88a3701d69acf52060827798ef53a010e05e95a81c4458b870f8868a44a6c"})
    req(maps[HAND]["ranges"]==[expected]
        and maps[BRIDGE]["ranges"]==[dict(expected,rust_end=504,ownership="generated_abi_bridge")],
        "different actual distinct hand and bridge source provenance")
    errors=[d for d in cargo["diagnostics"] if d["level"]=="error"]
    coords=[]
    for d in errors:
        owners=primary_mapped(d,maps,files,checked)
        msg=d["compiler_message"]["message"]
        req(owners==[(OLD_ID,"handwritten_adapter")] and msg["code"]["code"]=="E0308",
            "different actual handwritten ABI errors")
        for span in msg["spans"]:
            if span["is_primary"]:
                prefix=files[HAND][:span["byte_start"]]
                coords.append([prefix.count(b"\n")+1,len(prefix.rsplit(b"\n",1)[-1])+1])
    req(coords==[[6,15],[7,34]] and len(errors)==2,
        "different independently measured actual hand failure coordinates")
    return {"current_report_sha256":sha(m[LEGACY+"legacy-rust-check.json"]),
        "compiler_sha256":result["compiler_sha256"],"actual_cargo_process_exit":101,"actual_diagnostic_cli_exit":2,
        "old_historical_failure_preserved":True,"actual_primary_hand_errors":coords,
        "exact_legacy_source_roles":["handwritten_adapter","generated_abi_bridge"],"native_execution":False}

def verify_ordinary(m,legacy):
    result=doc(m[ORDINARY+"RESULT.json"])
    report=doc(m[ORDINARY+"rust-check.json"])
    files=snapshot(m,ORDINARY+"generated/")
    maps,cargo,_,_,checked=source_map_and_process(report,files,"emitted",True)
    req(result["status"]=="PASS" and result["compiler_sha256"]==COMPILER[1]
        and result["actual_emitted_functions"]==8 and result["generated_files"]==20
        and result["original_source_intact"] is True and result["generated_source_intact"] is True
        and result["native_execution"] is False and result["application_execution"] is False,
        "different actual current ordinary result")
    req(files==snapshot(legacy,LEGACY+"prior-positive/generated/"),
        "different previous actual ordinary physical generated bytes")
    counts=Counter()
    for d in cargo["diagnostics"]:
        req(d["level"]=="warning","unexpected actual retained ordinary message level")
        for decl,role in primary_mapped(d,maps,files,checked):
            req(role=="generated_body","different actual generated ordinary role")
            counts[decl]+=1
    req(len(cargo["diagnostics"])==47 and dict(counts)==ORDINARY_SPANS
        and sum(counts.values())==90,"different actual all-eight ordinary mapped primary span census")
    source=snapshot(m,ORDINARY+"source/")
    for row in maps["src/go/main.rs"]["ranges"]:
        req(row["go_file"]=="main.go" and row["go_sha256"]==sha(source["main.go"])
            and 0<=row["go_start"]<row["go_end"]<=len(source["main.go"])
            and 0<=row["rust_start"]<row["rust_end"]<=len(files["src/go/main.rs"]),
            "different actual original physical Go/Rust span identity")
    return {"current_report_sha256":sha(m[ORDINARY+"rust-check.json"]),
        "compiler_sha256":result["compiler_sha256"],"source_map_sha256":report["source_map_sha256"],
        "actual_cargo_process_exit":0,"actual_original_function_count":len(counts),
        "mapped_primary_spans":sum(counts.values()),"warning_count":47,
        "actual_previous_generated_bytes_identical":True,"native_execution":False}

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--legacy",type=Path,required=True)
    p.add_argument("--ordinary",type=Path,required=True)
    p.add_argument("--compiler-tree",required=True)
    p.add_argument("--out",type=Path,required=True)
    a=p.parse_args()
    req(a.compiler_tree==COMPILER_TREE,"current exact compiler source tree differs")
    req(a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent and not a.out.exists(),
        "different fresh retained proof output")
    legacy=roster(a.legacy,LEGACY_OUTER,LEGACY_PINS)
    ordinary=roster(a.ordinary,ORDINARY_OUTER,ORDINARY_PINS)
    first=legacy["typed-ir-cargo-diagnostic-compiler"]
    second=ordinary["staged-ordinary-compiler"]
    req(first==second and (len(first),sha(first))==COMPILER,"different actual current retained compiler physical bytes")
    a.out.mkdir(mode=0o700)
    record={"schema":"typed-ir-current-private-staged-cargo-retained-rejoin/v1","status":"PASS",
        "compiler_tree":COMPILER_TREE,"compiler_sha256":COMPILER[1],
        "legacy_artifact_sha256":LEGACY_OUTER[1],"ordinary_artifact_sha256":ORDINARY_OUTER[1],
        "legacy":verify_legacy(legacy),"ordinary":verify_ordinary(ordinary,legacy),
        "compiler_execution":False,"cargo_execution":False,"application_execution":False,"native_execution":False,
        "new_source_acquisition":False}
    with (a.out/"RESULT.json").open("x",encoding="utf-8") as f:
        json.dump(record,f,sort_keys=True,indent=2)
        f.write("\n")

if __name__=="__main__":
    try:main()
    except (ValueError,KeyError,TypeError,OSError,zipfile.BadZipFile) as exc:
        print("STOP: "+str(exc),file=sys.stderr)
        raise SystemExit(1)
