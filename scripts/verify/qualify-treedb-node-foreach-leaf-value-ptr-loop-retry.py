#!/usr/bin/env python3
"""Render actual unchanged Node traversal using the qualified ordinary private iteration renderer.
Never execute the original native or Rust body; publish only independently checked generated assets.
"""
import ast
import copy
import hashlib
import json
import re
from collections import Counter
from pathlib import Path
import subprocess
import sys

HERE=Path(__file__).resolve(strict=True).parent
PREVIOUS="qualify-treedb-node-foreach-leaf-value-ptr-source.py"
PREVIOUS_BLOB="5ad657d8d49f1315dc6d7fcd786e529c72b5ca7a"
PARENT="ab4d4e5db1dc66ea8b690cff79157cf21c37965e"
PRIOR_RENDERED_FRAGMENT={"bytes":234076,"sha256":"432e11f411974b1f04cb9cdd1129548db4a0b411d3e38ef5a9038cd1d4f7adb9"}
PRIOR_LOCAL={"bytes":143166,"sha256":"6d21886e9c8180122614da0e42d63d7d9d6dd973b0ec4fb355b2871971322847"}
PRIOR_POSITIVE={"head":"997e4aef3948ea9b2054dbb481fd1ab10422cfbe","dedicated_job":162007356243,"public_result":{"bytes":24733,"sha256":"c3e42e610bec79d2c443a9c628b84bcf64e4eabc08c9b374d71ea01b79ca80b8"},"local_ir":PRIOR_LOCAL}
PRIOR_ACTUAL={"head":"f1063f6cffe3da6e8972845d191fdc76e9c7c27b","dedicated_job":161971148345,"public_result":{"bytes":26658,"sha256":"bd6ba5721636218f7ed375b8aa5865b6cac6a247703813cf619466f7ddef428e"},"first_boundary":"focused root-cut method source: unproved root nonlocal variable"}
ROOT="go.method/v1:treedb.dev/internal/node#Node.ForEachLeafValuePtr"
CORE_KEYS={"schema","root","status","failure","declaration","startup_expanded","emission_authority","provider_authority","type_rows","blocks","instructions","values","places","operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns"}
COUNTS=("type_rows","blocks","instructions","values","places")
PAYLOAD=("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns")
OPTIONAL=("slice_element_alias","read_indexes","error_reads","receiver_descriptor","readonly_metadata","scalar_global_reads","slice_argument_views","entry","terminator_rows","caller_callback_calls","checked_root_loops","same_owner_error_reads","fragment")
def sha(raw):return hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def pin(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def canonical(value):return json.dumps(value,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode()
def require(ok,why):
    if not ok:raise RuntimeError(why)
def strict_refusal(ir):
    require(isinstance(ir,dict) and set(ir)==CORE_KEYS and ir["schema"]=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and ir["root"]==ROOT and ir["status"]=="refused" and
            isinstance(ir["failure"],str) and 0<len(ir["failure"])<=4096 and all(ir[k] is False for k in ("startup_expanded","emission_authority","provider_authority")) and
            all(type(ir[k]) is int and ir[k]==0 for k in COUNTS) and all(ir[k] is None for k in PAYLOAD),
            "different exact closed zero-row Node traversal refusal payload")
    return True

SAFE_REASONS={
    "focused root-cut method physical IR: different actual alias load",
    "focused root-cut method physical IR: different actual alias storage object",
    "focused root-cut method physical IR: different actual checked field place",
    "focused root-cut method physical IR: different actual checked local slice-element alias receiver",
    "focused root-cut method physical IR: different actual checked root result signature",
    "focused root-cut method physical IR: different actual concrete method cut invocation",
    "focused root-cut method physical IR: different actual cut call/signature",
    "focused root-cut method physical IR: different actual direct imported error load",
    "focused root-cut method physical IR: different actual directly sampled slice read place",
    "focused root-cut method physical IR: different actual explicit stack-element address",
    "focused root-cut method physical IR: different actual implicit cut receiver address",
    "focused root-cut method physical IR: different actual root pointer cut receiver",
    "focused root-cut method physical IR: different actual root slice element place",
    "focused root-cut method physical IR: different actual root terminator",
    "focused root-cut method physical IR: different actual sampled method cut callable",
    "focused root-cut method physical IR: different actual selected cut receiver ABI",
    "focused root-cut method physical IR: different checked parent field storage type",
    "focused root-cut method physical IR: different checked slice/index evaluation",
    "focused root-cut method physical IR: different complete caller callback call roster",
    "focused root-cut method physical IR: different cut argument ABI",
    "focused root-cut method physical IR: different cut result ABI",
    "focused root-cut method physical IR: different direct cut function symbol",
    "focused root-cut method physical IR: different exact canonical same-owner error place",
    "focused root-cut method physical IR: different exact nested metadata result argument",
    "focused root-cut method physical IR: different exact root alias index roster",
    "focused root-cut method physical IR: different exact same-owner direct error load or return",
    "focused root-cut method physical IR: different exact same-owner error place occurrence",
    "focused root-cut method physical IR: different exact source alias storage roster",
    "focused root-cut method physical IR: different explicit cut input arity",
    "focused root-cut method physical IR: different nested metadata caller argument chronology",
    "focused root-cut method physical IR: different physical checked cut roster",
    "focused root-cut method physical IR: different root builtin call",
    "focused root-cut method physical IR: different sampled method receiver/call order",
    "focused root-cut method physical IR: different source slice-element alias store",
    "focused root-cut method physical IR: different unexpanded actual cut symbol",
    "focused root-cut method physical IR: different verified nested field storage",
    "focused root-cut method physical IR: duplicate actual caller callback call",
    "focused root-cut method physical IR: duplicate actual cut call",
    "focused root-cut method physical IR: duplicate actual imported error source",
    "focused root-cut method physical IR: duplicate actual opaque metadata call",
    "focused root-cut method physical IR: duplicate actual read index source",
    "focused root-cut method physical IR: duplicate actual root call span",
    "focused root-cut method physical IR: duplicate actual same-owner error read",
    "focused root-cut method physical IR: duplicate actual same-owner error source",
    "focused root-cut method physical IR: duplicate actual slice read",
    "focused root-cut method physical IR: duplicate typed producer",
    "focused root-cut method physical IR: exact bounded verified private root",
    "focused root-cut method physical IR: missing actual checked field/read place coverage",
    "focused root-cut method physical IR: missing actual cut graph instance",
    "focused root-cut method physical IR: missing actual imported read-only symbol",
    "focused root-cut method physical IR: missing actual imported scalar read-only symbol",
    "focused root-cut method physical IR: missing actual same-owner read-only symbol",
    "focused root-cut method physical IR: missing cut receiver producer",
    "focused root-cut method physical IR: missing exact physical direct read-only source roster",
    "focused root-cut method physical IR: missing physical checked cut or caller callback call",
    "focused root-cut method physical IR: unique checked field source span",
    "focused root-cut method physical IR: unproved actual cut callable kind",
    "focused root-cut method physical IR: unproved checked field store",
    "focused root-cut method physical IR: unproved nested read-only place",
    "focused root-cut method physical IR: unproved physical field receiver",
    "focused root-cut method physical IR: unproved physical root address effect",
    "focused root-cut method physical IR: unproved physical root call",
    "focused root-cut method physical IR: unproved physical root callable effect",
    "focused root-cut method physical IR: unproved physical root method value",
    "focused root-cut method physical IR: unproved read-only place use",
    "focused root-cut method physical IR: unproved root nonlocal storage",
    "focused root-cut method physical IR: unproved root place kind",
    "focused root-cut method physical IR: unproved root pointer dereference place",
    "focused root-cut method physical IR: unproved root receiver reassignment",
    "focused root-cut method physical IR: unproved root storage",
    "focused root-cut method physical IR: unproved root store target",
    "focused root-cut method source: bounded unique imported scalar source occurrences",
    "focused root-cut method source: bounded unique same-owner error read source occurrences",
    "focused root-cut method source: different actual checked cut signature",
    "focused root-cut method source: different actual checked direct field source",
    "focused root-cut method source: different actual cut source receiver",
    "focused root-cut method source: different actual direct cut selection",
    "focused root-cut method source: different actual root builtin",
    "focused root-cut method source: different actual root callable source object",
    "focused root-cut method source: different actual root physical file",
    "focused root-cut method source: different canonical root nil",
    "focused root-cut method source: different checked caller callback formal",
    "focused root-cut method source: different checked direct cut target",
    "focused root-cut method source: different checked local source object",
    "focused root-cut method source: different checked root call shape",
    "focused root-cut method source: different direct function cut",
    "focused root-cut method source: different exact opaque metadata source method",
    "focused root-cut method source: different exact root slice element alias",
    "focused root-cut method source: different physical root call source",
    "focused root-cut method source: duplicate actual callback source span",
    "focused root-cut method source: exact bounded checked root and cut receipt",
    "focused root-cut method source: exact checked caller callback record owner",
    "focused root-cut method source: exact checked direct source cut",
    "focused root-cut method source: exact nongeneric cut signature",
    "focused root-cut method source: exact ordinary checked unexpanded source cut declaration",
    "focused root-cut method source: exact ordinary root source site",
    "focused root-cut method source: incomplete exact caller callback source site census",
    "focused root-cut method source: incomplete exact root source call census",
    "focused root-cut method source: ordinary builtin or conversion source",
    "focused root-cut method source: ordinary checked pointer receiver",
    "focused root-cut method source: root alias not rooted in checked direct receiver slice",
    "focused root-cut method source: unproved checked field receiver path",
    "focused root-cut method source: unproved checked field source operand",
    "focused root-cut method source: unproved checked nested field receiver path",
    "focused root-cut method source: unproved checked root-cut callable",
    "focused root-cut method source: unproved direct same-owner error read source",
    "focused root-cut method source: unproved nonzero or nonrecord root composite source",
    "focused root-cut method source: unproved root address source",
    "focused root-cut method source: unproved root address use",
    "focused root-cut method source: unproved root callable value",
    "focused root-cut method source: unproved root index use",
    "focused root-cut method source: unproved root lexical source object",
    "focused root-cut method source: unproved root local alias",
    "focused root-cut method source: unproved root local alias escape",
    "focused root-cut method source: unproved root package constant",
    "focused root-cut method source: unproved root package type",
    "focused root-cut method source: unproved root predeclared constant",
    "focused root-cut method source: unproved root predeclared type",
    "focused root-cut method source: unproved root receiver value escape",
    "focused root-cut method source: unproved root source import",
    "focused root-cut method physical IR: unproved physical caller callback: unproved callback loop-tail continuation",
    "focused root-cut method physical IR: unproved physical root loop: actual loop place",
    "focused root-cut method physical IR: unproved physical root loop: actual range body and exit blocks",
    "focused root-cut method physical IR: unproved physical root loop: bounded actual frame and source roster",
    "focused root-cut method physical IR: unproved physical root loop: checked fresh iteration cells",
    "focused root-cut method physical IR: unproved physical root loop: complete actual loop source order",
    "focused root-cut method physical IR: unproved physical root loop: complete checked loop induction/value load roster",
    "focused root-cut method physical IR: unproved physical root loop: complete checked physical iterator operation roster",
    "focused root-cut method physical IR: unproved physical root loop: consistent exact iterator type display",
    "focused root-cut method physical IR: unproved physical root loop: distinct canonical counted bound",
    "focused root-cut method physical IR: unproved physical root loop: distinct canonical slice range slots",
    "focused root-cut method physical IR: unproved physical root loop: exact canonical loop induction slot",
    "focused root-cut method physical IR: unproved physical root loop: exact canonical loop source load",
    "focused root-cut method physical IR: unproved physical root loop: exact checked counted zero initialization",
    "focused root-cut method physical IR: unproved physical root loop: exact checked loop source induction/value sample",
    "focused root-cut method physical IR: unproved physical root loop: exact continue guard checked scalar token/operand sample",
    "focused root-cut method physical IR: unproved physical root loop: exact count bound/induction sampled comparison",
    "focused root-cut method physical IR: unproved physical root loop: exact counted header instruction roster",
    "focused root-cut method physical IR: unproved physical root loop: exact counted header predecessor jump",
    "focused root-cut method physical IR: unproved physical root loop: exact counted preheader and increment predecessors",
    "focused root-cut method physical IR: unproved physical root loop: exact counted true/false edge",
    "focused root-cut method physical IR: unproved physical root loop: exact current range destination declarations and tuple bindings",
    "focused root-cut method physical IR: unproved physical root loop: exact distinct counted fresh iteration post",
    "focused root-cut method physical IR: unproved physical root loop: exact distinct loop arm and exit predecessors",
    "focused root-cut method physical IR: unproved physical root loop: exact fresh counted cell and increment/backedge",
    "focused root-cut method physical IR: unproved physical root loop: exact loop latch/backedge predecessor roster",
    "focused root-cut method physical IR: unproved physical root loop: exact loop source row",
    "focused root-cut method physical IR: unproved physical root loop: exact once sampled range descriptor and paired iterator state",
    "focused root-cut method physical IR: unproved physical root loop: exact physical loop source span",
    "focused root-cut method physical IR: unproved physical root loop: exact range initializer/header chronology",
    "focused root-cut method physical IR: unproved physical root loop: exact range next true/false edge",
    "focused root-cut method physical IR: unproved physical root loop: exact range state and next tuple component types",
    "focused root-cut method physical IR: unproved physical root loop: exact sampled count header chronology",
    "focused root-cut method physical IR: unproved physical root loop: exact source continue and natural loop tail/closed region",
    "focused root-cut method physical IR: unproved physical root loop: exact synthetic iterator state identity",
    "focused root-cut method physical IR: unproved physical root loop: no range function authority",
    "focused root-cut method physical IR: unproved physical root loop: unexpected loop induction or current range destination write",
    "focused root-cut method physical IR: unproved physical root loop: unexpected loop sampled descriptor or bound write",
    "focused root-cut method physical IR: unproved physical root loop: unique checked counted condition",
    "focused root-cut method physical IR: unproved physical root loop: unique checked range initializer",
    "focused root-cut method physical IR: unproved physical root loop: unique checked range next",
    "focused root-cut method physical IR: unproved physical root loop: unique counted initialization predecessor",
    "focused root-cut method physical IR: unproved physical root loop: unique source counted bound samples",
    "focused root-cut method physical IR: unproved physical root loop: unique source induction samples",
    "focused root-cut method physical IR: unproved physical root loop: unique source range value samples",
    "focused root-cut method physical IR: unproved physical root loop: unknown exact loop source class",
    "focused root-cut method physical IR: unproved physical root loop: unproved external loop body predecessor",
    "focused root-cut method physical IR: unproved physical root loop: valid loop CFG target",
    "focused root-cut method source: each checked source loop requires exact caller callback tail",
    "focused root-cut method source: exact caller callback loop-tail source",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: bounded checked loop source nodes",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: bounded checked loop source uses",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: bounded nonempty root loop roster",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: bounded two-value byte slice range",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: checked pure scalar/constant guarded continue condition",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: checked root loop function",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact checked unsigned zero and unit induction",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact guarded continue false lexical continuation",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact sampled slice and two checked range destinations",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact singly guarded continue lexical block",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact two destination slice range declaration",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact unnamed canonical error loop root result",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: exact unsigned counted loop source shape",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: loop induction and sampled descriptor/bound cannot be overwritten",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: loop induction cannot change in body",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: loop sample or induction cannot escape by address",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: missing actual source",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: no nested root loop grant",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: only checked unlabeled loop continue",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: same checked unsigned loop induction and bound objects",
    "focused root-cut method source: unproved root source control or callback: unproved checked root loop: unproved loop-local source control or effect",
    "focused root-cut method source: unproved root source control or callback",
    "focused root-cut method source: unproved dynamic/opaque root call effect",
    "focused root-cut method source: unproved root nonlocal variable",
    "focused root-cut method source: exact selected caller callback record source owner",
    "focused root-cut method source: different exact caller callback source site",
    "focused root-cut method physical IR: unproved physical caller callback storage census",
    "focused root-cut method source: unproved root caller callback: bounded checked source node extent",
    "focused root-cut method source: unproved root caller callback: callback error result must be directly returned or exactly nil-guarded",
    "focused root-cut method source: unproved root caller callback: callback local error escapes exact guard/return",
    "focused root-cut method source: unproved root caller callback: caller callback channel receive is not admitted",
    "focused root-cut method source: unproved root caller callback: caller callback formal reassignment, alias or escape",
    "focused root-cut method source: unproved root caller callback: complete callback guarded error source uses",
    "focused root-cut method source: unproved root caller callback: complete used caller-owned callback formal roster",
    "focused root-cut method source: unproved root caller callback: different exact checked root formal declaration",
    "focused root-cut method source: unproved root caller callback: different source callback call signature/result",
    "focused root-cut method source: unproved root caller callback: exact callback error result return",
    "focused root-cut method source: unproved root caller callback: exact callback guarded canonical error result",
    "focused root-cut method source: unproved root caller callback: exact callback guarded error definition",
    "focused root-cut method source: unproved root caller callback: exact callback nil error guard",
    "focused root-cut method source: unproved root caller callback: exact callback nil guard and return source",
    "focused root-cut method source: unproved root caller callback: exact callback returned guarded error identity",
    "focused root-cut method source: unproved root caller callback: exact checked callback record operand slot",
    "focused root-cut method source: unproved root caller callback: exact checked indirect caller formal only",
    "focused root-cut method source: unproved root caller callback: exact unnamed canonical error root result",
    "focused root-cut method source: unproved root caller callback: missing exact caller-owned function formal",
    "focused root-cut method source: unproved root caller callback: one concrete record to canonical error callback signature",
    "focused root-cut method physical IR: unproved physical caller callback: exact actual checked indirect graph binding",
    "focused root-cut method physical IR: unproved physical caller callback: exact callback false continuation and true return arm",
    "focused root-cut method physical IR: unproved physical caller callback: exact callback false join",
    "focused root-cut method physical IR: unproved physical caller callback: exact callback false lexical continuation/CFG predecessors",
    "focused root-cut method physical IR: unproved physical caller callback: exact callback guard arms",
    "focused root-cut method physical IR: unproved physical caller callback: exact callback guarded local error slot/setup",
    "focused root-cut method physical IR: unproved physical caller callback: exact canonical callback argument local/formal slot",
    "focused root-cut method physical IR: unproved physical caller callback: exact canonical caller callback formal slot",
    "focused root-cut method physical IR: unproved physical caller callback: exact checked callback record operand sample/order",
    "focused root-cut method physical IR: unproved physical caller callback: exact directly returned callback error",
    "focused root-cut method physical IR: unproved physical caller callback: exact immediate callback error declaration and sole initialized store",
    "focused root-cut method physical IR: unproved physical caller callback: exact nonnil callback guard predicate and branch",
    "focused root-cut method physical IR: unproved physical caller callback: exact ordinary indirect callback instruction/signature",
    "focused root-cut method physical IR: unproved physical caller callback: exact returned sampled guarded callback error",
    "focused root-cut method physical IR: unproved physical caller callback: exact sampled caller callback formal before arguments",
    "focused root-cut method physical IR: unproved physical caller callback: exact sampled initialized callback guard error",
    "focused root-cut method physical IR: unproved physical caller callback: exact sole caller callback sample, operand and error result uses",
    "focused root-cut method physical IR: unproved physical caller callback: unproved callback guard lexical continuation",
}
SAFE_REASONS.update({
    "missing actual private root-cut Rust fragment",
    "private root-cut Rust renderer interrupted",
    "unproved checked iteration direct-cut error: actual error place",
    "unproved checked iteration direct-cut error: canonical cut error nil predicate",
    "unproved checked iteration direct-cut error: complete direct-cut error declaration/store/load census",
    "unproved checked iteration direct-cut error: complete direct-cut error place census",
    "unproved checked iteration direct-cut error: discarded cut tuple result has use",
    "unproved checked iteration direct-cut error: distinct exact direct-cut error places",
    "unproved checked iteration direct-cut error: exact actual source cut result owner",
    "unproved checked iteration direct-cut error: exact canonical cut tuple destination slot",
    "unproved checked iteration direct-cut error: exact checked tuple destination object/result",
    "unproved checked iteration direct-cut error: exact closed cut error local source uses",
    "unproved checked iteration direct-cut error: exact cut error guard and early return source",
    "unproved checked iteration direct-cut error: exact cut tuple declaration/store and guard chronology",
    "unproved checked iteration direct-cut error: exact direct-cut early-return arms",
    "unproved checked iteration direct-cut error: exact direct-cut false continuation",
    "unproved checked iteration direct-cut error: exact direct-cut false join",
    "unproved checked iteration direct-cut error: exact direct-cut false lexical continuation/CFG",
    "unproved checked iteration direct-cut error: exact direct-cut nil predicate and branch",
    "unproved checked iteration direct-cut error: exact immediate original cut error guard",
    "unproved checked iteration direct-cut error: exact initialized cut error store",
    "unproved checked iteration direct-cut error: exact ordered checked tuple declarations",
    "unproved checked iteration direct-cut error: exact ordered checked tuple sampled stores",
    "unproved checked iteration direct-cut error: exact ordinary direct-cut tuple short declaration",
    "unproved checked iteration direct-cut error: exact original false lexical continuation",
    "unproved checked iteration direct-cut error: exact physical ordinary direct cut call",
    "unproved checked iteration direct-cut error: exact returned sampled direct-cut error",
    "unproved checked iteration direct-cut error: exact sampled checked cut tuple result",
    "unproved checked iteration direct-cut error: exact sampled initialized direct-cut error load",
    "unproved checked iteration direct-cut error: exact source returned error local",
    "unproved checked iteration direct-cut error: ordinary exact tuple destination identifier",
    "unproved checked iteration direct-cut error: same exact checked final cut error object",
    "unproved checked private iteration emission: actual canonical error result slot",
    "unproved checked private iteration emission: actual checked cut function",
    "unproved checked private iteration emission: actual checked cut result arity",
    "unproved checked private iteration emission: actual checked synthetic range value",
    "unproved checked private iteration emission: actual direct cut result owner",
    "unproved checked private iteration emission: actual verified slice range state",
    "unproved checked private iteration emission: complete exact original error return source",
    "unproved checked private iteration emission: complete exact private error producer and consumer census",
    "unproved checked private iteration emission: complete live same-owner reads",
    "unproved checked private iteration emission: complete original checked error return roster",
    "unproved checked private iteration emission: complete verified caller callback sites",
    "unproved checked private iteration emission: different checked error return value",
    "unproved checked private iteration emission: exact actual ordinary canonical error result slot",
    "unproved checked private iteration emission: exact caller-owned callback result",
    "unproved checked private iteration emission: exact canonical nil source return",
    "unproved checked private iteration emission: exact cut error producer/consumer/return roster",
    "unproved checked private iteration emission: exact direct returned callback error",
    "unproved checked private iteration emission: exact final canonical error cut result",
    "unproved checked private iteration emission: exact freshly verified ordinary iteration frame",
    "unproved checked private iteration emission: exact guarded callback error producer/use roster",
    "unproved checked private iteration emission: exact guarded callback return",
    "unproved checked private iteration emission: exact isolated callback iteration root",
    "unproved checked private iteration emission: exact live same-owner returned read",
    "unproved checked private iteration emission: exact original error-producing cut call",
    "unproved checked private iteration emission: exact proved counted loop",
    "unproved checked private iteration emission: exact unnamed canonical error result",
    "unproved checked private iteration emission: fresh exact checked caller callback source",
    "unproved checked private iteration emission: fresh exact checked loop source",
    "unproved checked private iteration emission: fresh exact selected caller-owned error declaration/source",
    "unproved checked private iteration emission: one exact canonical error cut result",
    "unproved checked private iteration emission: one exact checked error operand",
    "unproved checked private iteration emission: one exact checked error producer",
    "unproved checked private iteration emission: only canonical nil or checked error receipt returns",
    "unproved checked private iteration emission: unique exact value producers",
    "unproved checked private iteration emission: unproved caller callback error use",
    "unproved private root-cut Rust fragment: actual checked cut receiver",
    "unproved private root-cut Rust fragment: actual field place",
    "unproved private root-cut Rust fragment: actual generated module reference",
    "unproved private root-cut Rust fragment: actual root storage symbol",
    "unproved private root-cut Rust fragment: actual scalar read coordinate",
    "unproved private root-cut Rust fragment: actual typed value shape",
    "unproved private root-cut Rust fragment: additional checked root reads are private structural IR only; emission requires independent admission",
    "unproved private root-cut Rust fragment: bounded checked pointer cut receiver",
    "unproved private root-cut Rust fragment: canonical error escaped the private frame",
    "unproved private root-cut Rust fragment: checked caller-owned callbacks are private local IR only",
    "unproved private root-cut Rust fragment: checked canonical bytes.Equal calls are private local IR only",
    "unproved private root-cut Rust fragment: checked imported scalar reads are private local IR only",
    "unproved private root-cut Rust fragment: checked root loop control is private local IR only",
    "unproved private root-cut Rust fragment: checked same-owner error reads are private local IR only",
    "unproved private root-cut Rust fragment: checked slice-view cut arguments are private local IR only",
    "unproved private root-cut Rust fragment: complete actual caller scalar reads",
    "unproved private root-cut Rust fragment: complete actual unexpanded cut ABI roster",
    "unproved private root-cut Rust fragment: different actual caller runtime",
    "unproved private root-cut Rust fragment: different actual checked direct read index source",
    "unproved private root-cut Rust fragment: different actual rechecked imported error declaration and use",
    "unproved private root-cut Rust fragment: different actual rechecked live scalar source",
    "unproved private root-cut Rust fragment: different actual repeated imported error read ABI",
    "unproved private root-cut Rust fragment: different actual repeated scalar read ABI",
    "unproved private root-cut Rust fragment: different exact private error nilness operator",
    "unproved private root-cut Rust fragment: different exact readonly metadata source and physical receipt",
    "unproved private root-cut Rust fragment: different exact rejoined private caller-state root IR",
    "unproved private root-cut Rust fragment: different exact rejoined private structural root IR",
    "unproved private root-cut Rust fragment: different lexical private root source",
    "unproved private root-cut Rust fragment: different mixed private iteration authority",
    "unproved private root-cut Rust fragment: different rejoined iteration source and IR after rendering",
    "unproved private root-cut Rust fragment: duplicate actual imported error-read site",
    "unproved private root-cut Rust fragment: duplicate actual scalar read",
    "unproved private root-cut Rust fragment: exact actual caller scalar load",
    "unproved private root-cut Rust fragment: exact actual cut arity",
    "unproved private root-cut Rust fragment: exact actual cut physical coordinates",
    "unproved private root-cut Rust fragment: exact actual cut result",
    "unproved private root-cut Rust fragment: exact actual field projection",
    "unproved private root-cut Rust fragment: exact actual imported error-read cut coordinates",
    "unproved private root-cut Rust fragment: exact actual independently checked imported error read",
    "unproved private root-cut Rust fragment: exact actual sampled cut callable",
    "unproved private root-cut Rust fragment: exact actual verified non-startup root",
    "unproved private root-cut Rust fragment: exact caller-owned callback site coordinate",
    "unproved private root-cut Rust fragment: exact caller-owned opaque token without any field or whole layout",
    "unproved private root-cut Rust fragment: exact checked direct cut",
    "unproved private root-cut Rust fragment: exact checked unexpanded cut symbol",
    "unproved private root-cut Rust fragment: exact complete private root control and typed cut rendering",
    "unproved private root-cut Rust fragment: exact supported cut parameter",
    "unproved private root-cut Rust fragment: incomplete actual imported error-read cut site roster",
    "unproved private root-cut Rust fragment: missing canonical caller runtime",
    "unproved private root-cut Rust fragment: readonly metadata cannot write projected storage",
    "unproved private root-cut Rust fragment: same actual cut physical invocation",
    "unproved private root-cut Rust fragment: same checked cut ABI at every site",
    "unproved private root-cut Rust fragment: same exact opaque Rust identity token",
    "unproved private root-cut Rust fragment: same final physical original root declaration",
    "unproved private root-cut Rust fragment: same final physical original root file",
    "unproved private root-cut Rust fragment: unadmitted canonical error identity",
    "unproved private root-cut Rust fragment: unadmitted extra structural read receipt",
    "unproved private root-cut Rust fragment: unique actual cut invocation",
    "unproved private root-cut Rust fragment: unique actual sampled cut method",
    "unproved private root-cut Rust fragment: unproved actual named error read producer",
    "unproved private root-cut Rust fragment: unproved canonical error producer",
    "unproved private root-cut Rust fragment: unproved canonical error source",
    "unproved private root-cut Rust fragment: unproved canonical error use in private root",
    "unproved private root-cut Rust fragment: unproved exact iteration error input",
    "unproved private root-cut Rust fragment: unproved exact iteration error producer",
    "unproved private root-cut Rust fragment: unproved explicit private panic edge",
    "unproved private root-cut Rust fragment: unproved mixed caller state",
    "unproved private root-cut Rust fragment: unproved mixed metadata and imported caller state",
})
def public_reason(value):
    if not isinstance(value,str):return None
    # Only fixed checked source/physical diagnostic vocabulary, never raw
    # stderr, package paths, URLs, filesystem paths, command lines or source.
    if value in SAFE_REASONS or re.fullmatch(r"unproved demanded private root-cut Go representation [1-9][0-9]{0,5}",value):
        return value
    return {**pin(value.encode()),"omitted":True}


# Exact checked source and physical local rows are reauthenticated as a
# whole byte receipt before interpreting any new fragment fields.
def checked_iteration(ir,frag,source):
    require(frag.get("schema")=="go2rust-focused-root-cut-rust-fragment/v1" and frag.get("root")==ROOT and frag.get("status")=="fragment_rendered" and
            frag.get("full_root_control") is True and all(frag.get(k) is False for k in ("error_nilness_only","full_go_layout","cut_implementation_authority","application_authority")) and
            frag.get("explicit_unsupported_panic_edges")==0 and not any(frag.get(k) for k in ("failure","named_error_result","caller_state","readonly_metadata_abi","metadata_runtime_sources","writes")),
            "different actual private ordinary iteration fragment authority")
    require(ir.get("status")=="local_ir_checked" and pin(canonical(ir))==PRIOR_LOCAL,"different original exact prior physical local IR digest")
    require(len(ir["instruction_rows"])==ir["instructions"] and len(ir["value_rows"])==ir["values"] and len(ir["place_rows"])==ir["places"] and
            len(ir["terminator_rows"])==ir["blocks"] and ir.get("entry") in range(1,ir["blocks"]+1),"incomplete actual ordinary root frame census")
    ops={(x["block"],x["index"]):x for x in ir["instruction_rows"]}
    terms={x["block"]:x for x in ir["terminator_rows"]}
    vals={x["id"]:x for x in ir["value_rows"]}
    places={x["id"]:x for x in ir["place_rows"]}
    require(len(ops)==ir["instructions"] and set(terms)==set(range(1,ir["blocks"]+1)) and len(vals)==ir["values"] and len(places)==ir["places"],
            "different exact private physical row coordinates")
    q=frag.get("checked_iteration")
    require(isinstance(q,dict) and q.get("loops")==ir.get("checked_root_loops") and q.get("callbacks")==ir.get("caller_callback_calls") and
            q.get("same_owner_error_reads")==ir.get("same_owner_error_reads") and q.get("caller_owns_callbacks") is True and q.get("caller_owns_live_errors") is True and
            q.get("provider_authority") is False and q.get("execution_authority") is False,
            "different exact source-rejoined iteration receipt")
    loops=sorted(q["loops"],key=lambda x:x["span"]["go_start"]);callbacks=sorted(q["callbacks"],key=lambda x:x["site"]["go_start"]);errors=q["same_owner_error_reads"]
    require(len(loops)==2 and [x["kind"] for x in loops]==["slice_pair","unsigned_count"] and len(callbacks)==2 and len(errors)==6 and
            Counter(x["declaration"]["name"] for x in errors)=={"ErrInvalidType":1,"ErrCorruptedNode":5},"different exact original iteration effect roster")
    raw=source/"internal/node/leaf.go"
    body=raw.read_bytes()
    require(len(body)==82913 and sha(body)=="a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0","different actual original Node source bytes")
    for loop,cb,call_at,header_start in zip(loops,callbacks,(29525,29799),(28709,29596)):
        require(loop["span"]["known"] is True and loop["span"]["go_start"]==header_start and loop["header"] in terms and loop["latch"] in terms and loop["exit"] in terms and loop["natural_tail"] in terms and
            len(loop["continue_blocks"])==1 and cb["caller_owned"] is True and cb["execution_authority"] is False and cb["result_use"]=="guarded_error_return" and
            cb["site"]["go_start"]==call_at and cb["site"]["go_end"]==call_at+7 and body[call_at:call_at+7]==b"fn(ptr)" and cb["join_block"]==loop["natural_tail"],
            "different source and physical callback loop continuation")
        op=ops[(cb["block"],cb["instruction"])]
        require(op["op"]=="call" and op.get("callee")==cb["callee_value"] and op.get("inputs")==[cb["argument_value"]] and op.get("results")==[cb["result"]],
                "different actual callback sampled callee/record operand")
    require(loops[0].get("state",0)>0 and loops[1].get("state",0)==0 and ir["operations"].get("range_init")==1 and ir["operations"].get("range_next")==1,
            "different exact synthetic slice range state")
    guards=q.get("cut_error_guards")
    require(isinstance(guards,list) and len(guards)==2,"different exact original direct-cut early error guards")
    expected_guard={"leafColumnarPrefixV2EnsureMeta":0,"GetLeafValueView":3}
    seen=set()
    calls={(x["block"],x["instruction"]):x for x in ir["calls"]}
    for g in guards:
        c=calls[(g["cut_block"],g["cut_instruction"])]
        name=c["declaration"]["function"]
        require(name in expected_guard and name not in seen and c["symbol"]==g["cut_symbol"] and g["error_ordinal"]==expected_guard[name] and
                c["results"][g["error_ordinal"]]==g["error_value"],"different exact cut error result ordinal/identity")
        seen.add(name)
        errst=ops[(g["cut_block"],g["error_store_instruction"])]
        errguard=ops[(g["cut_block"],g["guard_instruction"])]
        errread=ops[(g["true_block"],0)]
        term=terms[g["cut_block"]]
        require(errst["op"]=="store" and errst["inputs"]==[g["error_value"]] and errst["places"]==[g["error_store_place"]] and
            places[g["error_store_place"]]["symbol"]==g["error_slot"] and errguard["op"]=="is_nil" and errguard["inputs"]==[g["guard_value"]] and
            term["kind"]=="branch" and term["targets"]==[g["true_block"],g["false_block"]] and term["inputs"]==errguard["results"] and
            errread["op"]=="load" and errread["results"]==[g["return_value"]] and terms[g["true_block"]]["kind"]=="return" and
            terms[g["true_block"]]["inputs"]==[g["return_value"]] and terms[g["false_block"]]["kind"]=="jump" and terms[g["false_block"]]["targets"]==[g["join_block"]],
            "different exact direct-cut error storage/nil/return continuation")
    require(seen==set(expected_guard),"incomplete original direct cut error roles")
    return_terms=[x for x in terms.values() if x["kind"]=="return"]
    require(q.get("error_returns")==len(return_terms) and all(x.get("use_result_slots") is False and len(x["inputs"])==1 for x in return_terms),
            "different exact canonical error return census")
    return checked_assets(ir,frag,source)

def checked_assets(ir,frag,source):
    symbols={x["symbol"]:x for x in ir["calls"]}
    cuts=frag.get("cuts")
    require(isinstance(cuts,list) and len(cuts)==13 and len(symbols)==13 and {x["symbol"] for x in cuts}==set(symbols),"different exact direct cut ABI roster")
    fields=frag.get("records")
    require(isinstance(fields,list) and len(fields)==4,"different exact complete checked record roster")
    byname={x["go_type"]:x for x in fields}
    node_type="treedb.dev/internal/node.Node"
    leaf_type="treedb.dev/internal/node.leafEntryLayout"
    meta_type="treedb.dev/internal/node.internalBaseDeltaMeta"
    vp_type="treedb.dev/engine/page.ValuePtr"
    require(len(byname)==len(fields) and set(byname)=={node_type,leaf_type,meta_type,vp_type},"different exact four checked complete record identities")
    for row in fields:
        require(re.fullmatch(r"Record_[1-9][0-9]*",row["rust_name"]) is not None and row["disposition"]=="complete_checked_data_record","different exact complete checked record disposition")
    def nominal(n):return "crate::go_memory_types::"+byname[n]["rust_name"]
    slice_u8="crate::go_memory::Slice<u8>"
    # Independent immutable Go TypeSpecs and complete logical field ABI.
    # The qualified renderer intentionally demands complete small-data
    # pointer-cut receivers, including their nested checked data records.
    # This does not authenticate Go memory layout or grant access to
    # unobserved root field locations.
    specs={
      node_type:("internal/node/node.go",17532,"44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",3446,4190,"bcc5bcc1ee539094cda41cfcf0d5e0ba4a3b9b57900378ec1eab4592c4c7c38a",
        [("data",slice_u8),("count","u16"),("ptype","u16"),("keyScratch",slice_u8),("fixedKeyScratch","bool"),("leafKey",slice_u8),("leafLayout",nominal(leaf_type)),("leafEntry","i64"),
         ("leafIndex","u16"),("leafFlags","u8"),("leafValid","bool"),("leafColPrefixMetaValid","bool"),("leafColPrefixMetaCount","u16"),("leafColPrefixValDirStart","i64"),
         ("leafColPrefixFlagsStart","i64"),("leafColPrefixPrefixStart","i64"),("leafColPrefixRevisionStart","i64"),("leafColPrefixHeaderEnd","i64"),("leafColPrefixKeysBlobBase","i64"),
         ("internalMetaValid","bool"),("internalMetaCount","u16"),("internalMetaFlags","u16"),("internalMeta",nominal(meta_type))]),
      leaf_type:("internal/node/leaf.go",82913,"a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0",389,575,"f7daef8351b1082410a30219fa6be938c13e9a1dc73dc952cc107ba1fad2dac6",
        [("headerSize","i64"),("prefixLen","i64"),("suffixLen","i64"),("keyLen","i64"),("valLen","i64"),("flags","u8"),("revision","u64"),("keyOff","i64"),("valOff","i64")]),
      meta_type:("internal/node/internal.go",51574,"39a8a95407aa89633bd18f7d61101c5227eb2423e99a38b3c9317e6da3e7c59d",86,232,"36e62df841aa66413c535c3d713f5cdb6df886a3eceae93af1b94f32f38af94b",
        [("low",slice_u8),("high",slice_u8),("prefix",slice_u8),("baseChildID","u64"),("footerStart","i64"),("tailStart","i64")]),
      vp_type:("engine/page/page.go",11054,"912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40",2142,2206,"ff13da6edfe7c10cf4b0f9693f137ba89ddfe3972b51274ed51994186c6a7d20",
        [("Offset","u64"),("Length","u32"),("FileID","u32")]),
    }
    declarations=[]
    ids=set()
    for row in fields:
        file,n,digest,lo,hi,decl,expected=specs[row["go_type"]]
        raw=(source/file).read_bytes()
        require(len(raw)==n and sha(raw)==digest and sha(raw[lo:hi])==decl and row["go_file"]==file and row["go_sha256"]==digest and
                row["go_start"]==lo and row["go_end"]==hi and row["declaration_sha256"]==decl,"different exact complete checked record TypeSpec/source")
        require(row["type_id"] not in ids and row["rust_name"]=="Record_"+str(row["type_id"]),"different exact complete record type identity")
        ids.add(row["type_id"])
        actual=row["fields"]
        require([(x["ordinal"],x["go_name"],x["rust_type"],x["disposition"]) for x in actual]==[(i,name,ty,"complete_checked_data") for i,(name,ty) in enumerate(expected)],
                "different exact complete checked record field ABI")
        require(all(re.fullmatch(r"f_"+str(i)+r"_[A-Za-z_][A-Za-z_0-9]*",x["rust_name"]) for i,x in enumerate(actual)) and len({x["rust_name"] for x in actual})==len(actual),
                "different exact complete record generated field names")
        rendered="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+row["rust_name"]+" {\n"
        rendered+="".join("    pub "+x["rust_name"]+": "+x["rust_type"]+",\n" for x in actual)
        rendered+="}\n"
        require(sha(rendered.encode())==row["rust_sha256"],"different exact independently reconstructed record declaration")
        declarations.append((row["type_id"],rendered))
    require(frag["rust_types"]=="".join(raw+"\n" for _,raw in sorted(declarations)),"different exact reconstructed complete type source")
    # Full logical record capability is distinct from the root's actual
    # checked field access roster. All six source reads use only these
    # five exact receiver fields in the original selected method.
    expected_reads={
        ("data",0,27533,27539),("leafColPrefixFlagsStart",14,27796,27821),
        ("leafColPrefixFlagsStart",14,27824,27849),("leafColPrefixValDirStart",13,27879,27905),
        ("leafColPrefixHeaderEnd",17,27921,27945),("leafColPrefixKeysBlobBase",18,27961,27988),
    }
    actual_reads=ir["fields"];nodefields=byname[node_type]["fields"]
    require(len(actual_reads)==6 and all(x["direct_receiver"] is True and x["source_span"]["known"] is True and
                x["go_type"]==nodefields[x["ordinal"]]["go_type"] for x in actual_reads) and
            {(x["name"],x["ordinal"],x["source_span"]["go_start"],x["source_span"]["go_end"]) for x in actual_reads}==expected_reads,
            "different exact original root field-read roster")
    errtype="crate::go_interface::InterfaceValue"
    root_abi=frag.get("receiver"),frag.get("params"),frag.get("results")
    node="crate::go_memory::Ptr<crate::go_memory_types::"+byname["treedb.dev/internal/node.Node"]["rust_name"]+">"
    vp="crate::go_memory_types::"+byname["treedb.dev/engine/page.ValuePtr"]["rust_name"]
    require(root_abi[0]["rust_type"]==node and len(root_abi[1])==1 and "go_callable::Func<" in root_abi[1][0]["rust_type"] and vp in root_abi[1][0]["rust_type"] and errtype in root_abi[1][0]["rust_type"] and
            len(root_abi[2])==1 and root_abi[2][0]["rust_type"]==errtype,"different exact root callback/error ABI")
    root=frag["rust_fragment"];types=frag["rust_types"];trait=frag["cut_trait_rust"]
    require(isinstance(root,str) and isinstance(types,str) and isinstance(trait,str) and len(root.encode())<=131072 and len(types.encode())<=98304 and len(trait.encode())<=32768,
            "different bounded generated public source")
    require(all(sha(s.encode())==frag[k] for s,k in [(root,"rust_sha256"),(types,"rust_types_sha256"),(trait,"cut_trait_sha256")]),
            "different exact generated source hashes")
    # Ordinary generated fragment has no comments. Don't trust a copied
    # commented-out call as evidence of executable occurrence.
    require(not any(x in root for x in ("//","/*")) and re.match(r"pub fn [A-Za-z_][A-Za-z_0-9]*<Cut: crate::go_root_cut_abi::RootCuts>\(",root) is not None and
            root.startswith("pub fn "+frag["rust_symbol"]+"<") and root.count(".range()")==1 and root.count(".next()")==1,
            "different actual ordinary executable range/dispatch source")
    for c in cuts:
        rows=[x for x in ir["calls"] if x["symbol"]==c["symbol"]];r=rows[0]
        require(c["declaration"]==r["declaration"] and c["instance"]==r["instance"] and c["needs_independent_implementation"] is True and c["calls"]==len(rows) and
                re.fullmatch(r"cut_[0-9]+",c["rust_name"]) is not None and root.count("Cut::"+c["rust_name"]+"(")==len(rows) and trait.count("fn "+c["rust_name"]+"(")==1,
                "different exact emitted direct cut call roster/identity")
        require(all(x["instance"]==r["instance"] and x["declaration"]==r["declaration"] and len(x["results"])==len(c.get("results") or []) for x in rows),
                "different exact direct cut result ABI arity")
        name=c["declaration"]["function"]
        slice_u8="crate::go_memory::Slice<u8>"
        expected_abi={
            "leafColumnarPrefixV2EnsureMeta":(True,[],[errtype]),
            "leafColumnarV2MetaOffsets":(True,["u16"],["i64"]*5),
            "GetLeafValueView":(True,["u16"],[slice_u8,vp,"u8",errtype]),
            "Type":(True,[],["u16"]),
            "Count":(True,[],["u16"]),
            "leafColumnar":(True,[],["bool"]),
            "leafPrefixCompressed":(True,[],["bool"]),
            "leafPrefixV2":(True,[],["bool"]),
            "leafColumnarV2":(True,[],["bool"]),
            "leafPackedValuePtr":(True,[],["bool"]),
            "getUint16At":(False,[slice_u8,"i64"],["u16"]),
            "DecodePackedValuePtr":(False,[slice_u8],[vp]),
            "DecodeValuePtr":(False,[slice_u8],[vp]),
        }
        require(name in expected_abi,"unknown exact original cut ABI")
        method,params,results=expected_abi[name]
        require((isinstance(c.get("receiver"),dict) and c["receiver"]["rust_type"]==node if method else not c.get("receiver")) and
                [x["rust_type"] for x in c.get("params") or []]==params and [x["rust_type"] for x in c.get("results") or []]==results and
                all(len(x["inputs"])==len(params) for x in rows),"different exact original cut receiver/parameter/result ABI")
    er=frag.get("error_read_cuts")
    require(isinstance(er,list) and len(er)==2 and {x["declaration"]["name"] for x in er}=={"ErrInvalidType","ErrCorruptedNode"},
            "different exact live error ABI roster")
    for c in er:
        rows=[x for x in ir["same_owner_error_reads"] if x["symbol"]==c["symbol"]]
        require(rows and all(x["declaration"]==c["declaration"] for x in rows) and c["calls"]==len(rows) and c["needs_independent_implementation"] is True and
                c["result"]["rust_type"]==errtype and root.count("Cut::"+c["rust_name"]+"()")==len(rows) and trait.count("fn "+c["rust_name"]+"(")==1,
                "different exact live canonical error reads in emitted source")
    assets={"root.rs":root.encode(),"go_memory_types.rs":types.encode(),"go_root_cut_abi.rs":trait.encode()}
    expected={"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}
    runtime=frag.get("caller_runtime_sources");required=frag.get("runtime_assets")
    require(isinstance(runtime,list) and isinstance(required,list) and len(runtime)==len(required) and len(runtime) in (5,6),"different exact runtime roster")
    paths={x["path"] for x in runtime}
    require(paths in (expected,expected|{"typed_ir_runtime.rs"}) and len(paths)==len(runtime),"different exact caller runtime asset names")
    for item in runtime:
        b=item["source"].encode();p=item["path"]
        require(0<len(b)<=524288 and sha(b)==item["sha256"] and {"path":p,"sha256":item["sha256"]} in required,"different exact caller runtime source bytes")
        assets[p]=b
    return assets

def controls(ir,frag,source):
    checks={}
    for label,mutate,reason in (
      ("loop_join",lambda q:next(x for x in q["checked_iteration"]["callbacks"] if x["site"]["go_start"]==29525).__setitem__("join_block",next(x for x in q["checked_iteration"]["loops"] if x["kind"]=="slice_pair")["exit"]),"different exact source-rejoined iteration receipt"),
      ("wrong_cut_ordinal",lambda q:next(x for x in q["checked_iteration"]["cut_error_guards"] if x["error_ordinal"]==3).__setitem__("error_ordinal",0),"different exact cut error result ordinal/identity"),
      ("layout_grant",lambda q:q.__setitem__("full_go_layout",True),"different actual private ordinary iteration fragment authority"),
      ("wrong_error_carrier",lambda q:q["results"][0].__setitem__("rust_type","RootCutError"),"different exact root callback/error ABI"),
      ("wrong_cut_abi",lambda q:next(x for x in q["cuts"] if x["declaration"]["function"]=="Type")["results"][0].__setitem__("rust_type","i16"),"different exact original cut receiver/parameter/result ABI"),
      ("omitted_complete_field",lambda q:next(x for x in q["records"] if x["go_type"]=="treedb.dev/internal/node.Node")["fields"].pop(),"different exact complete checked record field ABI"),
    ):
        copyfrag=copy.deepcopy(frag);mutate(copyfrag)
        try:checked_iteration(ir,copyfrag,source)
        except RuntimeError as e:require(str(e)==reason,"different copied iteration contradiction")
        else:raise RuntimeError("accepted copied iteration contradiction")
        checks[label]=True
    # Rehash copied Rust with an executable direct cut hidden by a comment.
    changed=copy.deepcopy(frag);changed["rust_fragment"]="// copied false source\n"+changed["rust_fragment"];changed["rust_sha256"]=sha(changed["rust_fragment"].encode())
    try:checked_iteration(ir,changed,source)
    except RuntimeError as e:require(str(e)=="different actual ordinary executable range/dispatch source","different copied rehashed source contradiction")
    else:raise RuntimeError("accepted rehashed copied source contradiction")
    checks["comment_masked_source"]=True
    return checks


# Fixed verifier stage/status vocabulary; no raw diagnostics, private
# source or arbitrary exception messages escape the failure path.
VERIFY_STAGE={"stage":"before_actual_focused_receipt"}
VERIFIER_REASON_LITERALS=set()
KNOWN_JSON_FIELDS=set()
def collect_reason_literals(authenticated_raw):
    parsed=ast.parse(authenticated_raw)
    for n in ast.walk(parsed):
        if isinstance(n,ast.Subscript) and isinstance(n.slice,ast.Constant) and isinstance(n.slice.value,str) and re.fullmatch(r"[a-z_]{1,64}",n.slice.value):
            KNOWN_JSON_FIELDS.add(n.slice.value)
        if not isinstance(n,ast.Call) or not isinstance(n.func,ast.Name):continue
        name=n.func.id
        if name not in ("require","need","ProbeError","RuntimeError"):continue
        at=1 if name in ("require","need") else 0
        if len(n.args)<=at or not isinstance(n.args[at],ast.Constant) or not isinstance(n.args[at].value,str):continue
        val=n.args[at].value
        if 0<len(val)<=240 and all(32<=ord(x)<=126 for x in val):
            VERIFIER_REASON_LITERALS.add(val)
def checked_status(value,allowed):
    return value if isinstance(value,str) and value in allowed else None
def safe_integrity_reason(value,kind):
    if not isinstance(value,str):return None
    if kind=="KeyError":
        for field in KNOWN_JSON_FIELDS:
            if value==repr(field):return {"missing_known_field":field}
    if value in VERIFIER_REASON_LITERALS:return value
    return public_reason(value)
def classify_failure(report,raw):
    result={"schema":"rg-original-node-foreach-leaf-value-ptr-classified-failure/v1","stage":dict(VERIFY_STAGE),
            "raw_private_result":pin(raw),"outcome":"unverified_original_emission_observation","generated_assets_published":False,"native_executed":False,"rust_executed":False}
    result["failure_kind"]=checked_status(report.get("failure_kind"),{"ProbeError","RuntimeError","OSError","ValueError","KeyError","TimeoutExpired","BadZipFile"})
    result["reason"]=safe_integrity_reason(report.get("first_reason"),result["failure_kind"])
    result["compiler_stage"]=checked_status(report.get("compiler_stage"),{"source","lower","verify","emit","build"})
    for field in ("diagnostics_bytes","diagnostics_max_bytes"):
        if type(report.get(field)) is int and 0<=report[field]<=128<<20:result[field]=report[field]
    sha256=report.get("diagnostics_sha256")
    if isinstance(sha256,str) and re.fullmatch(r"[a-f0-9]{64}",sha256):result["diagnostics_sha256"]=sha256
    return result

def public_summary(report,out):
    # The base always stores its raw private result first. Publish only
    # a bounded independently reauthenticated receipt and actual generated
    # source assets after every requested check passed.
    raw=(out/"RESULT.json").read_bytes()
    f=(report.get("archive_admission") or {}).get("focused_source_calls")
    summary={"schema":"rg-original-node-foreach-leaf-value-ptr-iteration-emission-public/v1","compiler_parent":PARENT,
             "prior_actual_positive":PRIOR_POSITIVE,"raw_private_result":pin(raw),"native_executed":False,"rust_executed":False,"application_authority":False,
             "outcome":"unverified_original_emission_observation"}
    if isinstance(f,dict) and f.get("complete") is True:
        summary["source_receipt"]={k:f[k] for k in ("root","source_root","direct_cuts","source_calls","call_counts","callback_source","receipt_controls","provider_authority","execution_authority","emission_authority","layout_authority")}
        summary.update({"focused_source_complete":True,"method_local_ir_status":f["method_local_ir_status"],"local_ir_digest":f.get("local_ir_digest"),"local_ir_digest_rejoined":f.get("local_ir_digest_rejoined") is True,"local_ir_independently_verified":False,"iteration_receipt_independently_rejoined":f.get("iteration_receipt_independently_rejoined") is True})
        if f.get("fragment_verified") is True:
            assets=f["verified_public_assets"]
            manifest={"schema":"rg-original-node-foreach-leaf-value-ptr-iteration-fragment/v1","root":ROOT,"compiler_parent":PARENT,
                      "local_ir_digest":PRIOR_LOCAL,"prior_rendered_fragment_digest":PRIOR_RENDERED_FRAGMENT,"source_receipt":summary["source_receipt"],"fragment":f["method_fragment"],"controls":f["fragment_controls"],
                      "native_executed":False,"rust_executed":False,"application_authority":False,"assets":{k:pin(v.encode()) for k,v in sorted(assets.items())}}
            folder=out/"fragment-assets";folder.mkdir(mode=0o700)
            for path,data in assets.items():
                require(path in ("root.rs","go_memory_types.rs","go_root_cut_abi.rs","go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs","typed_ir_runtime.rs"),"different public generated asset location")
                with (folder/path).open("xb") as handle:handle.write(data.encode())
            encoded=canonical(manifest)+b"\n"
            with (folder/"manifest.json").open("xb") as handle:handle.write(encoded)
            summary.update({"outcome":"actual_original_fragment_independently_verified","fragment_verified":True,"fragment_controls":f["fragment_controls"],"prior_rendered_fragment_digest_rejoined":f.get("prior_rendered_fragment_digest_rejoined") is True,"prior_rendered_fragment_digest":PRIOR_RENDERED_FRAGMENT,"manifest":pin(encoded),"assets":manifest["assets"]})
        elif f.get("fragment_boundary") is not None:
            summary.update({"outcome":"actual_original_fragment_refusal_observed","fragment_verified":False,"exact_first_boundary":public_reason(f["fragment_boundary"])})
    if summary["outcome"]=="unverified_original_emission_observation":
        # Do not print arbitrary source diagnostics. Only local private
        # raw receipt digest and fixed outcome are public on failure.
        result=classify_failure(report,raw)
        encoded=canonical(result)+b"\n"
        with (out/"CLASSIFIED_FAILURE.json").open("xb") as handle:handle.write(encoded)
        print(json.dumps(result,sort_keys=True),flush=True)
        return
    data=canonical(summary)+b"\n"
    with (out/"PUBLIC_RESULT.json").open("xb") as handle:handle.write(data)
    print(json.dumps({"outcome":summary["outcome"],"public_result":pin(data),"raw_private_result":summary["raw_private_result"],"native_executed":False,"rust_executed":False},sort_keys=True),flush=True)

def main():
    path=HERE/PREVIOUS
    require(path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different actual prior Node source verifier")
    raw=path.read_bytes()
    tracked=subprocess.run(["git","--no-replace-objects","-C",str(HERE.parents[1]),"rev-parse","HEAD:scripts/verify/"+PREVIOUS],stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False)
    require(blob(raw)==PREVIOUS_BLOB and tracked.returncode==0 and not tracked.stderr and tracked.stdout.strip().decode()==PREVIOUS_BLOB,"different exact prior source witness bytes")
    collect_reason_literals(raw)
    # Both prior source verifiers are independently pinned; inspect only
    # their fixed literal exception reasons, never a dynamic raw value.
    base=HERE/"qualify-treedb-valuelog-summary-decoder-root-cut-source.py"
    require(base.resolve(strict=True)==base and base.is_file() and not base.is_symlink(),"different physical prior base classifier source")
    base_raw=base.read_bytes()
    require(blob(base_raw)=="dcffcdf72ff1ffd09c18cbfa6bb14ff7d26cba01","different exact prior base classifier source")
    collect_reason_literals(base_raw)
    current=Path(__file__).resolve(strict=True)
    current_raw=current.read_bytes()
    current_pin=subprocess.run(["git","--no-replace-objects","-C",str(HERE.parents[1]),"rev-parse","HEAD:scripts/verify/"+current.name],stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False)
    require(current_pin.returncode==0 and not current_pin.stderr and current_pin.stdout.strip().decode()==blob(current_raw),"different exact current classifier source")
    collect_reason_literals(current_raw)
    text=raw.decode()
    def replace(old,new):
        nonlocal text
        require(text.count(old)==1,"different exact original iteration specialization seam")
        text=text.replace(old,new,1)
    # Specialize the prior source-only driver in memory, not its pinned
    # source/cut census. Its compiler diagnostic request is now explicitly
    # local IR + private fragment, still not ordinary application output.
    replace("'\"--archive-admission-focus-cut-local-ir\"',1)","'\"--archive-admission-focus-cut-local-ir\",\"--archive-admission-focus-cut-fragment\"',1)")
    replace('and not admission.get("diagnostic_focus_cut_fragment") and not admission.get("diagnostic_focus_root_observation")','and admission.get("diagnostic_focus_cut_fragment") is True and not admission.get("diagnostic_focus_root_observation")')
    old='    scope={"__file__":str(path),"__name__":"retained_source_diagnostic_definitions"}\n    exec(compile(text,str(path),"exec"),scope,scope)'
    new='''    start=text.index('        selection = report.get("selection") or {}')
    end=text.index('\\n\\n\\nif __name__ == "__main__":',start)
    require(text.count('        selection = report.get("selection") or {}')==1 and text.count('\\n\\n\\nif __name__ == "__main__":')==1,"different exact prior private publication seam")
    text=text[:start]+"        public_summary(report,out)\\n"+text[end:]
    require(text.count('report["first_reason"] = str(error)')==1,"different exact base failure classification seam")
    text=text.replace('report["first_reason"] = str(error)','report["first_reason"] = str(error)\\n        report["failure_kind"] = type(error).__name__',1)
    scope={"__file__":str(path),"__name__":"retained_source_diagnostic_definitions","public_summary":public_summary}
    exec(compile(text,str(path),"exec"),scope,scope)'''
    replace(old,new)
    d={"__file__":str(path),"__name__":"retained_node_source_emission_definitions","public_summary":public_summary}
    exec(compile(text,str(path),"exec"),d,d)
    d["PARENT"]=PARENT
    old_matcher=d["matcher"]
    def matcher(ns,checked,receipt,source,pins):
        VERIFY_STAGE["stage"]="actual_focus_request"
        focus=checked.get("focused_source_calls")
        require(isinstance(focus,dict) and focus.get("root_cut_fragment_requested") is True and focus.get("root_cut_local_ir_requested") is True,
                "different actual explicit original local IR and fragment request")
        VERIFY_STAGE["stage"]="actual_local_and_fragment_status"
        actual_ir=focus.get("root_cut_local_ir")
        if isinstance(actual_ir,dict):
            projected=dict(actual_ir);fr=projected.pop("fragment",None)
            VERIFY_STAGE["local_status"]=checked_status(actual_ir.get("status"),{"local_ir_checked","refused"})
            VERIFY_STAGE["local_digest"]=pin(canonical(projected))
            if isinstance(fr,dict):
                VERIFY_STAGE["fragment_status"]=checked_status(fr.get("status"),{"fragment_rendered","refused"})
                VERIFY_STAGE["fragment_digest"]=pin(canonical(fr))
                if fr.get("status")=="refused":VERIFY_STAGE["fragment_boundary"]=public_reason(fr.get("failure"))
            if actual_ir.get("status")=="refused":VERIFY_STAGE["local_boundary"]=public_reason(actual_ir.get("failure"))
        require(isinstance(actual_ir,dict) and actual_ir.get("status")=="local_ir_checked" and isinstance(actual_ir.get("fragment"),dict),
                "different actual original local and fragment result")
        # Project only the new mode flag and fragment receipt before
        # running the exact authenticated historic source verifier.
        prior=copy.deepcopy(checked);pf=prior["focused_source_calls"]
        pf.pop("root_cut_fragment_requested",None);prior_ir=pf["root_cut_local_ir"];frag=prior_ir.pop("fragment")
        VERIFY_STAGE["stage"]="historic_source_and_local_rejoin"
        actual=old_matcher(ns,prior,receipt,source,pins)
        require(actual.get("complete") is True and actual.get("method_local_ir_status")=="local_ir_checked" and
                pin(canonical({k:actual[k] for k in ("source_root","direct_cuts","source_calls")}))=={"bytes":23126,"sha256":"87417f926ecde2139b6e22be30d841e8b1e9b22cc2d75ddb58b34d0caa5cb034"} and
                pin(canonical(prior_ir))==PRIOR_LOCAL,"different exact prior actual selected source and physical local IR")
        VERIFY_STAGE["stage"]="copied_prior_source_selection"
        changed=copy.deepcopy(actual);changed["source_calls"][0]["site"]["selection"]=[100000]
        def exact_prior_source(x):
            require(pin(canonical({k:x[k] for k in ("source_root","direct_cuts","source_calls")}))=={"bytes":23126,"sha256":"87417f926ecde2139b6e22be30d841e8b1e9b22cc2d75ddb58b34d0caa5cb034"},"different exact prior actual selected source receipt")
        exact_prior_source(actual)
        try:exact_prior_source(changed)
        except RuntimeError as e:require(str(e)=="different exact prior actual selected source receipt","different copied prior source refusal")
        else:raise RuntimeError("accepted copied prior source selection")
        actual["receipt_controls"]["strict_prior_source_selection"]=True
        actual["local_ir_digest"]=PRIOR_LOCAL;actual["local_ir_digest_rejoined"]=True;actual["local_ir_independently_verified"]=False
        VERIFY_STAGE["stage"]="actual_fragment_status"
        if frag.get("status")=="refused":
            require(frag.get("schema")=="go2rust-focused-root-cut-rust-fragment/v1" and frag.get("root")==ROOT and isinstance(frag.get("failure"),str) and 0<len(frag["failure"])<=4096 and
                    not any(frag.get(k) for k in ("rust_fragment","rust_types","cut_trait_rust","records","cuts","checked_iteration","caller_runtime_sources","runtime_assets","full_root_control","application_authority")),
                    "different closed private original fragment refusal")
            actual["fragment_verified"]=False;actual["fragment_boundary"]=frag["failure"]
            return actual
        VERIFY_STAGE["stage"]="actual_prior_rendered_fragment_digest_rejoin"
        require(pin(canonical(frag))==PRIOR_RENDERED_FRAGMENT,"different exact prior actual rendered fragment digest")
        actual["prior_rendered_fragment_digest_rejoined"]=True
        VERIFY_STAGE["stage"]="actual_iteration_and_generated_assets_rejoin"
        assets=checked_iteration(prior_ir,frag,source)
        VERIFY_STAGE["stage"]="copied_iteration_and_generated_assets_controls"
        c=controls(prior_ir,frag,source)
        compact={k:v for k,v in frag.items() if k not in ("rust_fragment","rust_types","cut_trait_rust","caller_runtime_sources")}
        actual["iteration_receipt_independently_rejoined"]=True;actual["fragment_verified"]=True;actual["fragment_controls"]=c;actual["method_fragment"]=compact
        actual["verified_public_assets"]={k:v.decode() for k,v in assets.items()}
        VERIFY_STAGE["stage"]="verified_actual_fragment"
        return actual
    d["matcher"]=matcher
    return d["main"]()
if __name__=="__main__":sys.exit(main())
