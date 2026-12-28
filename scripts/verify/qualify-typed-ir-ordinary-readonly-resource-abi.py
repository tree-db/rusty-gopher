#!/usr/bin/env python3
"""Selected separate actual Rust-only ordinary readonly-resource ABI qualification.

The normal caller supplies the authenticated retained successful B ordinary
proof root (or the same-job completed actual B proof) and exact measured
PROCESS-PROOF.json SHA. All checker and ABI modules are pinned protected
repository source. Only the private Rust ABI test copy is compiled/run.
No original Go/native/generated application replay, provider admission,
or command-line wrapper symbol/hand implementation input is accepted.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import stat
import types

CORE_SHA = "736c64c3a617865634cb3853774d34e7ec4258c07d16db9dfbb5beb03c4eafe2"
BINDING_SHA = "7e41748c6f10e0cc8c948a2a7de776ccf1c22f414695f1d1e00e92fecdff0cd3"
B_TYPED_SHA = "946f342cca7bd8754904d7cea7381c2f92687323bea5fe546ab767a81edd30f0"
B_PHYSICAL_SHA = "a8ca84c431831cf34666a6a350240fd1cd465a9d6c59e2688c10137a4b3852d5"
B_NORMAL_SHA = "6740c34e0850ed4f9256b782775a9f575e9284b1105106a6b06fe895dbd7143a"


def need(ok, detail):
    if not ok:
        raise RuntimeError(detail)


def raw_file(path, limit):
    need(path.is_absolute() and path.resolve(strict=True) == path
         and stat.S_ISREG(path.lstat().st_mode) and path.stat().st_size <= limit,
         "different canonical physical retained ABI file: " + str(path))
    data = path.read_bytes()
    need(len(data) <= limit, "different bounded ABI file")
    return data


def sha(data):
    return hashlib.sha256(data).hexdigest()


def pinned(path, digest, name):
    data = raw_file(path, 2 * 1024 * 1024)
    need(sha(data) == digest, "different exact protected ABI helper " + name)
    module = types.ModuleType(name)
    module.__file__ = str(path)
    exec(compile(data, str(path), "exec"), module.__dict__)
    return module


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repository", required=True, type=Path)
    parser.add_argument("--prior-proof", required=True, type=Path)
    parser.add_argument("--prior-proof-sha256", required=True)
    parser.add_argument("--evidence", required=True, type=Path)
    args = parser.parse_args()
    repo = Path(__file__).resolve(strict=True).parents[2]
    need(args.repository == repo and repo.resolve(strict=True) == repo,
         "different actual selected protected verifier repository")
    need(args.prior_proof.is_absolute() and args.prior_proof.resolve(strict=True) == args.prior_proof
         and args.prior_proof.is_dir(), "different canonical retained prior ordinary proof root")
    prior = raw_file(args.prior_proof / "PROCESS-PROOF.json", 64 * 1024 * 1024)
    need(re.fullmatch(r"[0-9a-f]{64}", args.prior_proof_sha256) is not None
         and sha(prior) == args.prior_proof_sha256,
         "different authenticated actual retained prior ordinary proof SHA")
    verifiers = repo / "scripts/verify"
    need(sha(raw_file(verifiers / "qualify-typed-ir-ordinary-dual-local-resources.py", 2 * 1024 * 1024)) == B_NORMAL_SHA,
         "different exact prior actual ordinary normal qualifier source")
    typed = pinned(verifiers / "neutral-dual-local-resource-typed-use.py", B_TYPED_SHA, "abi_prior_typed_use")
    physical = pinned(verifiers / "neutral-dual-local-resource-physical.py", B_PHYSICAL_SHA, "abi_prior_physical")
    binding = pinned(verifiers / "neutral-dual-local-resource-readonly-abi-binding.py", BINDING_SHA, "abi_actual_binding")
    core = pinned(verifiers / "neutral-dual-local-resource-readonly-abi-process.py", CORE_SHA, "abi_actual_process")
    std = physical.raw(repo, "internal/compiler/runtime/go_interface_std.rs")
    need(b"fn new_text_error(" in std and b"NATIVE_ERROR_STRING" in std and b"Rc::ptr_eq" in std,
         "different actual protected ordinary canonical error pointer identity runtime")
    # The complete prior receipt has already been authenticated by the
    # caller's exact SHA. Distinguish that immutable source epoch and the
    # explicit retained translator route from a genuinely fresh variant.
    prior_result = json.loads(prior)
    old_completed = core.runtime_pin(prior) == core.HISTORICAL_POSITIVE_PROOF
    def check(source, generated, variant, manifest, original):
        result = physical.verify_generated(source, generated, variant, manifest, original, typed)
        need(variant in ("baseline","revised") and
             physical.raw(repo, "internal/compiler/runtime/go_interface_std.rs") == std,
             "different current runtime snapshot")
        old_source = old_completed or (variant == "baseline" and
            prior_result.get("historical_baseline_translation_reused") is True and
            type(prior_result["variants"]["baseline"].get("historical_translation_reference")) is dict)
        pin = core.source_epoch_runtime("go_interface_std.rs",
            physical.raw(generated, "src/go_interface_std.rs"), std, old_source)
        need(result["std_error_runtime_sha256"] == pin["sha256"],
             "different actual prior emitted standard error runtime source epoch")
        return result
    core.qualify(repo, args.prior_proof, args.evidence, check, binding.bind_actual, args.prior_proof_sha256)


if __name__ == "__main__":
    main()
