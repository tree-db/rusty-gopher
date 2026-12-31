"""Synthetic local tests for private root partition draft. Never invokes Go."""
import base64
import copy
import json
import unittest
import zlib
import importlib.util
from pathlib import Path

spec=importlib.util.spec_from_file_location("core_go_roots",Path(__file__).with_name("core_go_roots.py"))
q=importlib.util.module_from_spec(spec)
spec.loader.exec_module(q)

PKG=q.COMPILER
OTHER="example.invalid/go2rust"
EMPTY="example.invalid/go2rust/licenses"
ID={"commit":"a"*40,"tree":"b"*40,"compiler":"c"*64}
SOURCE="d"*64
META={PKG:False,OTHER:False,EMPTY:True}
NAMES={PKG:sorted([q.CAPACITY,"Example","ExampleAlpha","FuzzAlpha","Test"]+
                 ["TestCase"+str(i) for i in range(25)]),OTHER:["TestCase0","TestOther"],EMPTY:[]}

def event(p,a,**kw):
    return {"Package":p,"Action":a,**kw}

def listing():
    # Interleave package streams; this is legal under go test -json.
    out=[event(p,"start") for p in META]
    for p in META:
        for n in NAMES[p]:
            out.append(event(p,"output",Output=n+"\n"))
        out.append(event(p,"output",Output=("?   \t"+p+"\t[no test files]\n" if META[p] else
                                              "ok\t"+p+"\t0.001s\n")))
        out.append(event(p,"skip" if META[p] else "pass"))
    return out

def actual(mapping):
    out=[event(p,"start") for p in mapping]
    for p,ns in mapping.items():
        for n in ns:
            child=n+"/nested"
            out.extend([event(p,"run",Test=n),event(p,"run",Test=child),
                        event(p,"pause",Test=child),event(p,"cont",Test=child),event(p,"pass",Test=child),
                        event(p,"pass",Test=n)])
        out.append(event(p,"skip" if META[p] else "pass"))
    return out

def mutate(rows,pred,replace):
    rows=copy.deepcopy(rows); i=next(i for i,r in enumerate(rows) if pred(r)); rows[i:i+1]=replace(rows[i])
    return rows

class Check(unittest.TestCase):
    def setUp(self):
        self.roster=q.discover_list(META,listing());self.parts=q.split(self.roster,"split")
        self.wire=q.pack_roster(self.roster)
        self.receipts=[q.receipt(self.roster,"split",role,ID,SOURCE,actual(self.parts[i]))
                       for i,role in enumerate(q.ROLES)]

    def test_positive_and_whole(self):
        self.assertEqual(q.unpack_roster(self.wire),self.roster)
        self.assertEqual(q.gate(self.wire,self.receipts,"split",ID)["roots"],len(NAMES[PKG])+2)
        whole=q.split(self.roster,"whole")
        self.assertEqual(whole[1:], [{},{}])
        rs=[q.receipt(self.roster,"whole",role,ID,SOURCE,actual(whole[i])) for i,role in enumerate(q.ROLES)]
        self.assertEqual(q.gate(self.wire,rs,"whole",ID)["parts"],[len(NAMES[PKG])+2,0,0])
        # Same lexical root in different packages is not a duplicate identity.
        self.assertIn([OTHER,"TestCase0"],q.flatten(self.parts[0]))
        self.assertIn([PKG,"TestCase0"],sum([q.flatten(x) for x in self.parts],[]))
        selector=q.exact_selector(NAMES[PKG]);self.assertTrue(selector.startswith("^(") and selector.endswith(")$"))

    def test_event_mode(self):
        self.assertEqual(q.event_mode("pull_request","refs/pull/1/merge"),"split")
        self.assertEqual(q.event_mode("merge_group","refs/heads/gh-readonly-queue/main/pr-1"),"split")
        self.assertEqual(q.event_mode("push","refs/heads/main"),"whole")
        self.assertEqual(q.event_mode("workflow_dispatch","refs/heads/feature"),"whole")
        for event,ref in [("push","refs/heads/feature"),("schedule","refs/heads/main"),("","")]:
            with self.subTest(event=event),self.assertRaises(ValueError):q.event_mode(event,ref)

    def test_source_registry_and_unicode(self):
        names = sorted(NAMES[PKG] + ["TestMain", "TestÉtat", "Test中2_١", "Test外", "FuzzÉtat"])
        docs = {}
        for pkg, ns in {**NAMES, PKG:names}.items():
            docs[pkg] = {"roots":ns, "tests":[n for n in ns if n.startswith("Test")],
                         "fuzz":[n for n in ns if n.startswith("Fuzz")],
                         "examples":[n for n in ns if n.startswith("Example")],
                         "benchmarks":[], "custom":False}
        r = q.source_registry(META, docs, "split")
        self.assertEqual(r["roots"][PKG], names)
        self.assertIn("TestMain", q.exact_selector(names))
        self.assertIn("Test中2_١", q.exact_selector(names))
        self.assertEqual(q.unpack_roster(q.pack_roster(r)), r)
        for bad in ("TestⅧ", "Test²", "Test🙂", "TestA|B", "Test A", "Testé", "Test\ud800"):
            with self.subTest(bad=repr(bad)): self.assertFalse(q.root_name(bad))
        with self.assertRaises(ValueError):
            q.exact_selector(["Test" + "中" * (q.MAX_WIRE // 3 + 1)])
        custom = copy.deepcopy(docs)
        custom[PKG]["custom"] = True
        with self.assertRaises(ValueError): q.source_registry(META, custom, "split")
        self.assertEqual(q.source_registry(META, custom, "whole"), r)
        bad_rows = []
        for key,value in (("custom",1), ("roots",names+["TestBad"]), ("tests",["TestMain","TestMain"]),
                          ("fuzz",["TestWrong"]), ("examples",["FuzzWrong"])):
            x=copy.deepcopy(docs);x[PKG][key]=value;bad_rows.append(x)
        x=copy.deepcopy(docs);x[EMPTY]["custom"]=True;bad_rows.append(x)
        x=copy.deepcopy(docs);x.pop(OTHER);bad_rows.append(x)
        for x in bad_rows:
            with self.assertRaises(ValueError):q.source_registry(META,x,"whole")

    def test_list_negatives(self):
        rs=listing();pred=lambda r:r.get("Output")==q.CAPACITY+"\n"
        controls=[
            mutate(rs,pred,lambda r:[r,r]), # duplicate root
            mutate(rs,pred,lambda r:[{**r,"Output":"BenchmarkIgnored\n"}]),
            mutate(rs,pred,lambda r:[{**r,"Output":"TestMain\n"}]),
            mutate(rs,pred,lambda r:[{**r,"Output":"unrecognized init output\n"}]),
            mutate(rs,pred,lambda r:[{**r,"Package":"bad/package"}]),
            mutate(rs,pred,lambda r:[]), # missing required capacity
            [r for r in rs if r["Package"]!=EMPTY],
            mutate(rs,lambda r:r["Package"]==EMPTY and r["Action"]=="skip",lambda r:[{**r,"Action":"pass"}]),
            mutate(rs,lambda r:r["Package"]==PKG and r["Action"]=="pass",lambda r:[{**r,"Action":"fail"}]),
            mutate(rs,lambda r:r["Package"]==PKG and r["Action"]=="start",lambda r:[r,r]),
        ]
        for i,rows in enumerate(controls):
            with self.subTest(case=i),self.assertRaises(ValueError):q.discover_list(META,rows)

    def test_execution_negatives(self):
        m=self.parts[0];rs=actual(m)
        n=m[PKG][0];other=next(x for x in NAMES[PKG] if x not in m[PKG])
        first=lambda r:r.get("Test")==n and r["Package"]==PKG and r["Action"]=="run"
        end=lambda r:r.get("Test")==n and r["Package"]==PKG and r["Action"]=="pass"
        child=lambda r:r.get("Test")==n+"/nested" and r["Action"]=="pass"
        controls=[
            mutate(rs,first,lambda r:[r,r]), mutate(rs,end,lambda r:[r,r]),
            mutate(rs,first,lambda r:[]),
            [r for r in rs if not (r.get("Test")==n or r.get("Test","").startswith(n+"/"))],
            mutate(rs,first,lambda r:[{**r,"Test":other}]),
            mutate(rs,end,lambda r:[{**r,"Action":"skip"}]),
            mutate(rs,child,lambda r:[{**r,"Action":"skip"}]),
            mutate(rs,child,lambda r:[{**r,"Action":"fail"}]),
            mutate(rs,child,lambda r:[]),
            mutate(rs,lambda r:r["Package"]==PKG and r["Action"]=="pass" and "Test" not in r,lambda r:[]),
            mutate(rs,lambda r:r["Package"]==EMPTY and r["Action"]=="skip",lambda r:[{**r,"Action":"pass"}]),
            rs+[event(PKG,"output",Output="after terminal\n")],
            mutate(rs,first,lambda r:[r,event(PKG,"output",Test=n+"/stray",Output="not a run\n")]),
            mutate(rs,first,lambda r:[r,event(PKG,"cont",Test=n+"/stray")]),
            mutate(rs,first,lambda r:[{**r,"Package":"wrong/pkg"}]),
        ]
        for i,rows in enumerate(controls):
            with self.subTest(case=i),self.assertRaises(ValueError):q.check_actual(m,set(self.roster["no_tests"]),rows)
        skipped=mutate(rs,child,lambda r:[{**r,"Action":"skip"}])
        with self.assertRaises(ValueError) as cm:
            q.check_actual(m,set(self.roster["no_tests"]),skipped)
        self.assertIn(f"package={PKG!r}",str(cm.exception))
        self.assertIn(f"test={n+'/nested'!r}",str(cm.exception))
        self.assertIn("action=skip",str(cm.exception))

    def test_gate_negatives(self):
        bad=[]
        for key,value in [("role","core_b"),("mode","whole"),("schema","bad"),("algorithm","bad"),
                          ("actual_count",0),("actual_count",True),("actual_sha256","0"*64),("skip_count",1),
                          ("roster_sha256","0"*64),("parts_count",[1,1,1]),("parts_sha256",["0"*64]*3),
                          ("packages_sha256","0"*64),("source_sha256","0"*64),("identity",{**ID,"compiler":"d"*64})]:
            x=copy.deepcopy(self.receipts);x[0][key]=value;bad.append(x)
        bad.extend([self.receipts[:2],self.receipts+[self.receipts[0]],list(reversed(self.receipts))])
        for i,rs in enumerate(bad):
            with self.subTest(case=i),self.assertRaises(ValueError):q.gate(self.wire,rs,"split",ID)
        for wire in ["!", "A"*(q.MAX_WIRE+1), base64.b64encode(base64.b64decode(self.wire)+b"tail").decode(),
                     base64.b64encode(zlib.compress(json.dumps(self.roster,indent=1).encode())).decode(),
                     base64.b64encode(zlib.compress(b"x"*(q.MAX_RAW+1))).decode()]:
            with self.subTest(wire=len(wire)),self.assertRaises((ValueError,zlib.error)):q.unpack_roster(wire)

def sibling(name):
    spec=importlib.util.spec_from_file_location(name,Path(__file__).with_name(name+".py"))
    result=importlib.util.module_from_spec(spec)
    spec.loader.exec_module(result)
    return result


class IntegrationBoundary(unittest.TestCase):
    def test_selected_source_projection(self):
        import tempfile
        ci=sibling("check")
        with tempfile.TemporaryDirectory(prefix="core-go-source-unit-") as scratch:
            root=Path(scratch).resolve()
            pkg=root/"internal/compiler"
            pkg.mkdir(parents=True)
            (root/"go.mod").write_text("module example.invalid/go2rust\n")
            (root/"main.go").write_text("package main\n")
            (pkg/"source.go").write_text("package compiler\n")
            tst=pkg/"source_test.go"
            tst.write_text("package compiler\nfunc TestExample(t *testing.T){}\n")
            mod={"Main":True,"Dir":str(root)}
            meta=[{"Dir":str(root),"ImportPath":OTHER,"Module":mod,"GoFiles":["main.go"]},
                  {"Dir":str(pkg),"ImportPath":PKG,"Module":mod,"GoFiles":["source.go"],
                   "TestGoFiles":["source_test.go"]}]
            paths=[".","./internal/compiler"]
            def run(m):
                return ci.go_root_source_snapshot(root,paths,("\n".join(json.dumps(r) for r in m)).encode(),q)
            before=run(meta)
            self.assertEqual(before[:2],({".":OTHER,"./internal/compiler":PKG},{OTHER:True,PKG:False}))
            tst.write_text("package compiler\nfunc TestDifferent(t *testing.T){}\n")
            self.assertNotEqual(before[2],run(meta)[2])
            controls=[
                [meta[0]],meta+[meta[1]],
                [meta[0],{**meta[1],"ImportPath":"wrong/package"}],
                [meta[0],{**meta[1],"Module":{"Main":False,"Dir":str(root)}}],
                [meta[0],{**meta[1],"TestGoFiles":["../source_test.go"]}],
                [meta[0],{**meta[1],"TestGoFiles":["source_test.go","source_test.go"]}],
                [meta[0],{**meta[1],"TestGoFiles":False}],
                [meta[0],{**meta[1],"Error":{"Err":"failed"}}],
                [meta[0],{**meta[1],"GoFiles":["missing.go"]}],
            ]
            for i,m in enumerate(controls):
                with self.subTest(case=i),self.assertRaises((RuntimeError,ValueError,FileNotFoundError)):
                    run(m)
            tst.write_text("package compiler\nfunc TestMain(m *testing.M){}\n")
            # Physical source projection is not entrypoint classification.
            # Only the actual Go registry's custom marker controls split.
            self.assertNotEqual(before[2],run(meta)[2])
            tst.unlink()
            tst.symlink_to(root/"main.go")
            with self.assertRaises(RuntimeError):
                run(meta)
            with self.assertRaises(RuntimeError):
                ci.go_root_json_objects(b'{"Action":"run","Action":"pass"}')

    def test_source_registry_physical_selection(self):
        import hashlib, tempfile
        from unittest.mock import patch
        ci=sibling("check")
        with tempfile.TemporaryDirectory(prefix="core-go-registry-unit-") as scratch:
            root=Path(scratch).resolve()
            pkg=root/"internal/compiler";pkg.mkdir(parents=True)
            (root/"go.mod").write_text("module example.invalid/go2rust\n")
            (root/"main.go").write_text("package main\n")
            (pkg/"source.go").write_text("package compiler\n")
            (pkg/"source_test.go").write_text("package compiler\n")
            (pkg/"embedded.txt").write_text("actual fixture payload\n")
            paths=[".","./internal/compiler"]
            mod={"Main":True,"Dir":str(root)}
            direct=[{"Dir":str(root),"ImportPath":OTHER,"Module":mod,"GoFiles":["main.go"]},
                    {"Dir":str(pkg),"ImportPath":PKG,"Module":mod,"GoFiles":["source.go"],
                     "TestGoFiles":["source_test.go"],"TestEmbedPatterns":["embedded.txt"]}]
            def wire(rows):return "\n".join(json.dumps(r) for r in rows).encode()
            plain_raw=wire(direct)
            tracked_paths={"go.mod","main.go","internal/compiler/source.go",
                           "internal/compiler/source_test.go","internal/compiler/embedded.txt"}
            dirs,meta,source_sha=ci.go_root_source_snapshot(root,paths,plain_raw,q)
            resolved=[direct[0],{**direct[1],"TestEmbedFiles":["embedded.txt"]}]
            resolved_sha=ci.go_root_source_snapshot(root,paths,wire(resolved),q)[2]
            self.assertNotEqual(source_sha,resolved_sha)
            cache=root/"cache";cache.mkdir()
            src=b"// authored synthetic metadata fixture, not executable\n"
            digest=hashlib.sha256(src).hexdigest()
            generated=cache/digest[:2]/(digest+"-d");generated.parent.mkdir();generated.write_bytes(src)
            main={"Dir":str(pkg),"ImportPath":PKG+".test","Name":"main","GoFiles":[str(generated)]}
            variant={"Dir":str(pkg),"ImportPath":PKG+" ["+PKG+".test]","ForTest":PKG}
            doc={"roots":[q.CAPACITY],"tests":[q.CAPACITY],"fuzz":[],"examples":[],"benchmarks":[],"custom":False}
            def invoke(rows,mode="split",data=None):
                calls=[]
                def capture(label,args,env,timeout,cwd=None):
                    self.assertEqual(cwd,root)
                    calls.append(label)
                    if args[0]=="go":return wire(rows)
                    self.assertEqual(args,[root/"observer",generated,PKG,OTHER])
                    return wire([doc if data is None else data])
                with patch.object(ci,"go_root_capture",capture):
                    result=ci.go_root_registry_snapshot(root,paths,dirs,meta,source_sha,plain_raw,tracked_paths,
                                                        root/"observer",cache,{},q,mode)
                self.assertEqual(len(calls),2)
                return result
            rows=resolved+[main,variant]
            result=invoke(rows)
            self.assertEqual(result[0]["roots"][PKG],[q.CAPACITY])
            self.assertEqual(result[2]["source_sha256"],resolved_sha)
            self.assertEqual(result[2]["embed_patterns_sha256"],q.sha({
                OTHER:{"EmbedPatterns":[],"TestEmbedPatterns":[],"XTestEmbedPatterns":[]},
                PKG:{"EmbedPatterns":[],"TestEmbedPatterns":["embedded.txt"],"XTestEmbedPatterns":[]}}))
            self.assertEqual(result[2]["test_embed_files_sha256"],q.sha({
                OTHER:{"TestEmbedFiles":[],"XTestEmbedFiles":[]},
                PKG:{"TestEmbedFiles":["embedded.txt"],"XTestEmbedFiles":[]}}))
            self.assertEqual(invoke(rows,"whole",{**doc,"custom":True})[0]["roots"][PKG],[q.CAPACITY])
            with self.assertRaises(ValueError):invoke(rows,"split",{**doc,"custom":True})
            negatives=[direct,resolved+[main,main],resolved+[main,{**variant,"ForTest":OTHER}],
                       resolved+[main,{**main,"ImportPath":OTHER+".test"}],
                       resolved+[{**main,"Name":"not-main"}],resolved+[{**main,"GoFiles":["not-absolute"]}],
                       resolved+[{**main,"GoFiles":[str(root/"main.go")]}],
                       [{**resolved[0],"GoFiles":[]},resolved[1],main],
                       direct+[main,variant],  # actual test embed patterns but no resolved files
                       [resolved[0],{**resolved[1],"TestEmbedPatterns":["other.txt"]},main],
                       [resolved[0],{**resolved[1],"XTestEmbedFiles":["embedded.txt"]},main]]
            for i,case in enumerate(negatives):
                with self.subTest(case=i),self.assertRaises(RuntimeError):invoke(case)
            tracked_paths.remove("internal/compiler/embedded.txt")
            with self.assertRaises(RuntimeError):invoke(rows)
            tracked_paths.add("internal/compiler/embedded.txt")
            (pkg/"embedded.txt").write_text("changed actual payload\n")
            self.assertNotEqual(invoke(rows)[2]["source_sha256"],resolved_sha)
            generated.write_bytes(src+b"changed")
            with self.assertRaises(RuntimeError):invoke(rows)

    def test_installed_migration_topology(self):
        import hashlib
        topology=sibling("check_core_shard_topology")
        root=Path(__file__).resolve().parents[2]
        raw=(root/topology.INSTALLED_WORKFLOW).read_bytes()
        plan=json.loads((root/topology.PLAN_FILE).read_bytes())
        kwargs={"paired_custody":True,"mirror_custody":True,"go_root_custody":True}
        topology.verify_installed(raw,plan,**kwargs)
        # Recompute editable manifest pins after each mutation. Checker-owned
        # old/new step and config pins must still refuse the changed topology.
        _,jobs=topology.split_installed(raw)
        b=jobs["core_b"][1][4].encode()
        mutations=[
            (b,b""),(b,b+b),
            (b"--role core_b\n",b"--role core_a\n"),
            (b"go_roster: ${{ steps.build_go_compiler.outputs.go_roster }}",
             b"go_roster: ${{ steps.build_go_compiler.outputs.go_receipt }}"),
            (b"CORE_C_GO_RECEIPT: ${{ needs.core_c.outputs.go_receipt }}",
             b"CORE_C_GO_RECEIPT: ${{ needs.core_b.outputs.go_receipt }}"),
            (b'check.py go-shard "$RUNNER_TEMP/go2rust" --role core_a',
             b'check.py go "$RUNNER_TEMP/go2rust"'),
            (b"      - name: Verify unchanged generic pointer package and original examples",
             b"      - name: Unreviewed renamed generic package work"),
            (b"    needs: [core_a, core_b, core_c]",b"    needs: [core_a, core_b]"),
            (b"  merge_group:\n",b""),
            (b"))) && 50 || 35 }}",b"))) && 51 || 35 }}"),
        ]
        for i,(before,after) in enumerate(mutations):
            self.assertIn(before,raw)
            changed=raw.replace(before,after,1)
            header,changed_jobs=topology.split_installed(changed)
            edited=copy.deepcopy(plan)
            edited["workflow_sha256"]=hashlib.sha256(changed).hexdigest()
            edited["header_sha256"]=topology.digest(header)
            edited["jobs_sha256"]={n:{"configuration":topology.digest(h),
                                     "steps":[topology.digest(s) for s in lines]}
                                   for n,(h,lines) in changed_jobs.items()}
            with self.subTest(case=i),self.assertRaises(ValueError):
                topology.verify_installed(changed,edited,**kwargs)

    def test_receipt_wire(self):
        r=Check();r.setUp()
        wire=q.canonical(r.receipts[0]).decode("ascii")
        self.assertEqual(q.receipt_from_wire(wire),r.receipts[0])
        for bad in [wire+"\n", "{"+'"role":"core_b",'+wire[1:], "[]", " "*(q.MAX_WIRE+1)]:
            with self.subTest(case=len(bad)),self.assertRaises(ValueError):
                q.receipt_from_wire(bad)


if __name__=="__main__":unittest.main(verbosity=2)
