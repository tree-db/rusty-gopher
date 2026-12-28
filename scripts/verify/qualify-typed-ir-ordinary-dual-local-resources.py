#!/usr/bin/env python3
"""Selected ordinary standalone original dual-resource differential qualification.

Two independently staged original Go source variants (the sole explicit
generated callback +100 edit), same nine immutable user Rust assets and
same frozen local neutral files, actual native each and detached Go-free
Rust debug/release. Actual typed and physical local resource receipts are
mandatory before Rust and revalidated afterwards. No original TreeDB,
manual provider inference, previous generated ownership adoption, or
automatic promotion.
"""
import argparse
import hashlib
from pathlib import Path
import stat
import types

PROCESS_SHA="3e0b2b7f5acadbfc4fc6352583183d6eb7eed65c8642087fdf6aa5e892ceee80"
TYPED_SHA="946f342cca7bd8754904d7cea7381c2f92687323bea5fe546ab767a81edd30f0"
PHYSICAL_SHA="a8ca84c431831cf34666a6a350240fd1cd465a9d6c59e2688c10137a4b3852d5"
STD_RUNTIME="internal/compiler/runtime/go_interface_std.rs"
ABI_PROCESS_SHA="736c64c3a617865634cb3853774d34e7ec4258c07d16db9dfbb5beb03c4eafe2"


def need(ok,reason):
    if not ok:
        raise RuntimeError(reason)


def pinned(path,digest,name):
    need(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode)
         and path.stat().st_size<=2*1024*1024,"different canonical pinned verifier "+name)
    raw=path.read_bytes()
    need(hashlib.sha256(raw).hexdigest()==digest,"different exact independent verifier "+name)
    module=types.ModuleType(name)
    module.__file__=str(path)
    exec(compile(raw,str(path),"exec"),module.__dict__)
    return module


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary",required=True,type=Path)
    parser.add_argument("--evidence",required=True,type=Path)
    retained=parser.add_mutually_exclusive_group()
    retained.add_argument("--retained-native-baseline",type=Path)
    retained.add_argument("--retained-translated-baseline",type=Path)
    args=parser.parse_args()
    repo=Path(__file__).resolve(strict=True).parents[2]
    verifiers=repo/"scripts/verify"
    process=pinned(verifiers/"neutral-dual-local-resource-process.py",PROCESS_SHA,"actual_process_core")
    typed=pinned(verifiers/"neutral-dual-local-resource-typed-use.py",TYPED_SHA,"independent_typed_use")
    physical=pinned(verifiers/"neutral-dual-local-resource-physical.py",PHYSICAL_SHA,"independent_emitted_physical")
    # The exact retained baseline translator authenticates its archive
    # before this callback. Only that route may preserve the historical
    # runtime source; freshly translated variants must use the live asset.
    runtime_proof=pinned(verifiers/"neutral-dual-local-resource-readonly-abi-process.py",ABI_PROCESS_SHA,"runtime_source_epoch")
    protected=physical.raw(repo,STD_RUNTIME)
    need(b"fn new_text_error(" in protected and b"NATIVE_ERROR_STRING" in protected and b"Rc::ptr_eq" in protected,
         "different actual supplied compiler canonical error identity runtime")
    def check(source,generated,variant,manifest,original):
        result=physical.verify_generated(source,generated,variant,manifest,original,typed)
        need(variant in ("baseline","revised") and physical.raw(repo,STD_RUNTIME)==protected,
             "different exact current runtime snapshot")
        old_source=variant=="baseline" and args.retained_translated_baseline is not None
        emitted=physical.raw(generated,"src/go_interface_std.rs")
        pin=runtime_proof.source_epoch_runtime("go_interface_std.rs",emitted,protected,old_source)
        need(result["std_error_runtime_sha256"]==pin["sha256"],
             "different actual emitted standard error runtime source epoch")
        return result
    process.qualify(repo,args.evidence,args.binary,check,physical.verify_regeneration,
                    args.retained_native_baseline,args.retained_translated_baseline)


if __name__=="__main__":
    main()
