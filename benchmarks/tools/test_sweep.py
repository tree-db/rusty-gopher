#!/usr/bin/env python3
"""Exercise receipt and source joins without starting a timing run."""
import copy
import csv
import itertools
import json
from pathlib import Path
import stat
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parent))
import sweep
import test_sweep_archive


class TestCompilerBuildCommand(unittest.TestCase):
    def test_pinned_build_recipe_uses_the_extracted_source_layout(self):
        historical = '-gcflags=example.invalid/go2rust=-l'
        relocated = '-gcflags=example.invalid/go2rust/...=-l'
        cases = (
            ('old archive', ('main.go',), historical),
            ('unrecognized layout', ('internal/compiler/main.go',), historical),
            ('root compiler with extra files',
             ('main.go', 'cli.go', 'internal/compiler/main.go'), historical),
            ('relocated compiler', ('cli.go', 'internal/compiler/main.go'), relocated),
        )
        for name, paths, flag in cases:
            with self.subTest(layout=name), tempfile.TemporaryDirectory() as tmp:
                source = Path(tmp)/'source'
                for path in paths:
                    file = source/path
                    file.parent.mkdir(parents=True, exist_ok=True)
                    file.touch()
                output = Path(tmp)/'compiler'
                self.assertEqual(sweep.compiler_build_command(source, output),
                                 ['go','build','-p','1','-trimpath','-buildvcs=false',
                                  flag,'-o',output,'.'])


class TestSweep(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory(); self.addCleanup(self.tmp.cleanup)
        self.root=Path(self.tmp.name); self.git=self.root/'repo';self.git.mkdir()
        def cmd(*args):
            return subprocess.check_output(['git','-C',str(self.git),'-c','user.name=Test','-c','user.email=test@example.invalid',*args],stderr=subprocess.DEVNULL,text=True).strip()
        cmd('init','-q');(self.git/'a').write_text('one');cmd('add','.');cmd('commit','-qm','before')
        before={'commit':cmd('rev-parse','HEAD'),'tree':cmd('rev-parse','HEAD^{tree}')}
        case='example'; app='synthetic';self.src=b'package p\n'; self.d=self.root/'result/receipts'/case
        (self.d/'source').mkdir(parents=True);(self.d/'source/input.go').write_bytes(self.src)
        manifest=self.git/'sources/SHA256SUMS';manifest.parent.mkdir()
        manifest.write_text(sweep.sha(self.d/'source/input.go')+'  input.go\n');d=sweep.sha(manifest)
        grid={'app':app,'source_manifest':d,'time_calls':{'a':100},'count_calls':11,'scaled_time':False}
        b=self.git/'benchmarks'/case;b.mkdir(parents=True);sweep.store(b/'verification-plan.json',grid)
        godriver=b'package main // bench\n'; rsdriver=b'use MODULE;\n'; prefix=b'// allocator\n'
        (b/'main.go.in').write_bytes(godriver);(b/'main.rs.in').write_bytes(rsdriver)
        (b.parent/'tools').mkdir();(b.parent/'tools/count_alloc.rs.in').write_bytes(prefix)
        (self.d/'source/cmd/bench').mkdir(parents=True);(self.d/'source/cmd/bench/main.go').write_bytes(godriver)
        for lane in sweep.LANES:
            crate=self.d/lane;(crate/'src/bin').mkdir(parents=True)
            (crate/'src/lib.rs').write_bytes(b'pub mod p_a1;\n')
            (crate/'src/bin/paired.rs').write_bytes(prefix+rsdriver.replace(b'MODULE',b'p_a1'))
            (crate/'src/translated.rs').write_text(lane+' generated code')
        cmd('add','.');cmd('commit','-qm','after')
        after={'commit':cmd('rev-parse','HEAD'),'tree':cmd('rev-parse','HEAD^{tree}')}
        pair={'before':'3'*64,'after':'4'*64}; self.out=self.root/'result'
        self.plan={'schema':'rusty-gopher-sweep/v1','go':'Go','rust':'Rust','before':before,'after':after,'rounds':6,'compiler_sha256':pair,'cases':{case:{'format':'app-plan','scale':1,'input':{app:d},'manifest':'sources/SHA256SUMS'}}}
        self.hashes={k:sweep.generated_digest(self.d/k) for k in sweep.LANES}
        self.plan['cases'][case]['generated_sha256']=self.hashes.copy()
        self.planfile=self.root/'plan.json';sweep.store(self.planfile,self.plan)
        self.prov={'plan_sha256':sweep.sha(self.planfile),'sources':{k:sweep.source_record(self.plan[k],self.plan[k]['commit']) for k in sweep.LANES},'cpu':0,'model':'cpu0','compiler_sha256':copy.deepcopy(pair)}
        self.prov['generated_sha256']={case:self.hashes.copy()}
        self.meta={'rounds':6,'go':'Go','rust':'Rust','model':'cpu0','scale':1,'cpu':0,'manifests':{app:d},'compiler_sha256':copy.deepcopy(pair)}
        self.write()
        with (self.d/'raw.csv').open('w') as r,(self.d/'summary.csv').open('w') as m:
            R=csv.writer(r);M=csv.writer(m);R.writerow('app case mode round position lane calls total checksum'.split());M.writerow('app case mode go before after'.split())
            for mode,N,n in [('time',6,100),('alloc',3,11)]:
                for i,order in enumerate(itertools.islice(itertools.permutations(['go','before','after']),N)):
                    for pos,lab in enumerate(order):R.writerow([app,'a',mode,i,pos,lab,n,11*n,622])
                M.writerow([app,'a',mode,11,11,11])
        sweep.store(self.out/'effects.json',self.check())
    def write(self):
        sweep.store(self.out/'provenance.json',self.prov);sweep.store(self.d/'environment.json',self.meta)
    def check(self):
        return sweep.audit(self.git,self.planfile,self.out)
    def test_valid(self):
        self.assertEqual(self.check()['example']['samples'],27)
    def test_stale_compiler_or_runtime_metadata(self):
        cases={'rounds':12,'go':'other','rust':'other','cpu':1,'model':'another','scale':3,'manifests':{'synthetic':'1'*64},'compiler_sha256':{'before':'5'*64,'after':'4'*64}}
        for key,val in cases.items():
            with self.subTest(key=key):
                old=self.meta[key];self.meta[key]=val;self.write()
                with self.assertRaises(ValueError):self.check()
                self.meta[key]=old
    def test_coherently_stale_binary_pair(self):
        for v in (self.meta,self.prov): v['compiler_sha256']['after']='b'*64
        self.write()
        with self.assertRaisesRegex(ValueError,'trusted plan'):self.check()
    def test_declared_tree_must_match(self):
        with self.assertRaisesRegex(ValueError,'wrong source tree'):
            sweep.pinned(self.git,self.plan['before'],self.plan['after']['commit'])
    def test_stale_plan_and_changed_input(self):
        self.planfile.write_text(self.planfile.read_text()+' ')
        with self.assertRaisesRegex(ValueError,'changed suite plan'):self.check()
        sweep.store(self.planfile,self.plan);(self.d/'source/input.go').write_bytes(b'package other\n')
        with self.assertRaisesRegex(ValueError,'actual Go source'):self.check()
    def test_source_set_and_nonregular(self):
        f=self.d/'source/untracked.go';f.write_text('package p')
        with self.assertRaisesRegex(ValueError,'extra or missing'):self.check()
        f.unlink();f.symlink_to(self.d/'source/input.go')
        with self.assertRaisesRegex(ValueError,'non-regular'):self.check()
    def test_nested_target_is_source_not_build_output(self):
        root=self.d/'before';original=sweep.generated_digest(root)
        scratch=root/'target';scratch.mkdir();(scratch/'obj').write_text('build')
        self.assertEqual(sweep.generated_digest(root),original)
        nested=root/'src/ported/target/file.rs';nested.parent.mkdir(parents=True);nested.write_text('source')
        self.assertNotEqual(sweep.generated_digest(root),original)
        dest=self.root/'copy';sweep.copy_snapshot(root,dest,True)
        self.assertTrue((dest/'src/ported/target/file.rs').exists());self.assertFalse((dest/'target').exists())
        go=self.root/'go-copy';sweep.copy_snapshot(root,go,False);self.assertTrue((go/'target/obj').exists())
    def test_benchmark_drivers(self):
        for rel in ('source/cmd/bench/main.go','before/src/bin/paired.rs','after/src/bin/paired.rs'):
            with self.subTest(rel=rel):
                f=self.d/rel;content=f.read_bytes();f.write_bytes(content+b' // different work')
                with self.assertRaisesRegex(ValueError,'benchmark driver differs'): self.check()
                f.write_bytes(content)
    def test_mutated_generated_tree_even_with_replaced_receipt_hash(self):
        (self.d/'before/src/translated.rs').write_text('wrong source')
        with self.assertRaisesRegex(ValueError,'generated source tree'):self.check()
        self.prov['generated_sha256']['example']['before']=sweep.generated_digest(self.d/'before')
        self.write()
        with self.assertRaisesRegex(ValueError,'trusted plan'):self.check()
    def test_stale_effects_report(self):
        self.assertTrue(sweep.verified(self.git,self.planfile,self.out))
        p=self.out/'effects.json';r=sweep.load(p);r['example']['effects'][0]['lower_after']=99;sweep.store(p,r)
        with self.assertRaisesRegex(ValueError,'persisted effects'):sweep.verified(self.git,self.planfile,self.out)
    def test_distinguishes_verified_canonical_from_only_a_tree_witness(self):
        expected=self.plan['before'];local=expected['commit']
        self.assertIn('canonical commit object verified',sweep.identity_note(self.git,expected,local))
        not_here=dict(expected,commit='1'*40)
        self.assertIn('not verified by this clone',sweep.identity_note(self.git,not_here,local))
        with self.assertRaisesRegex(ValueError,'different source tree'):
            sweep.identity_note(self.git,dict(expected,tree=self.plan['after']['tree']),local)
    def test_ordinary_source_paths_and_receipt_directory(self):
        sign=self.root/'broken';sign.symlink_to(self.root/'not-real')
        with self.assertRaisesRegex(ValueError,'already exists'):sweep.plain_path(sign,new=True)
        parent=self.root/'ancestor';parent.symlink_to(self.out,target_is_directory=True)
        with self.assertRaisesRegex(ValueError,'symlink'):sweep.plain_path(parent/'fresh',new=True)
        d=self.d;other=self.root/'elsewhere';d.rename(other);d.symlink_to(other,target_is_directory=True)
        with self.assertRaisesRegex(ValueError,'symlink'):self.check()
    def test_even_exempt_root_target_must_be_regular_directory(self):
        t=self.d/'before/target';t.symlink_to(self.d/'after',target_is_directory=True)
        with self.assertRaisesRegex(ValueError,'symlink'):sweep.generated_digest(self.d/'before')
    def test_archived_witness_status_and_absent_build_object(self):
        p=self.prov['sources']['before']; p['witness']='local-tree-surrogate'; self.write()
        with self.assertRaisesRegex(ValueError,'stale source'):self.check()
        absent='f'*40; e=self.plan['before']
        with self.assertRaisesRegex(ValueError,'unknown absent'):sweep.identity_note(self.git,e,absent)
        note=sweep.identity_note(self.git,dict(e,source_surrogates=[absent]),absent)
        self.assertIn('not verified by this clone',note)
    def test_conflicting_trees_for_one_commit(self):
        p=copy.deepcopy(self.plan);p['before']['commit']=p['after']['commit']
        with self.assertRaisesRegex(ValueError,'commits or trees'): sweep.validate(p)
    def test_snapshot_uses_original_git_bytes(self):
        e=self.plan['before']; blob=sweep.git(self.git,'rev-parse',e['tree']+':a').decode().strip()
        other=subprocess.check_output(['git','-C',str(self.git),'hash-object','-w','--stdin'],input=b'local override').decode().strip()
        subprocess.run(['git','-C',str(self.git),'replace',blob,other],check=True)
        self.assertEqual(sweep.git(self.git,'show',e['tree']+':a'),b'one')
        dest=self.root/'extracted';sweep.extract(self.git,e['tree'],dest)
        self.assertEqual((dest/'a').read_bytes(),b'one')
    def test_raw_annotated_tag_is_not_a_commit_witness(self):
        e=self.plan['before']
        subprocess.run(['git','-C',str(self.git),'-c','user.name=Test','-c','user.email=test@example.invalid','tag','-a','-m','tag','alias',e['commit']],check=True)
        tag=sweep.git(self.git,'rev-parse','refs/tags/alias').decode().strip()
        self.prov['sources']['before']=sweep.source_record(e,tag);self.write()
        with self.assertRaisesRegex(ValueError,'not a raw Git commit'):self.check()
    def test_missing_or_extra_app(self):
        (self.out/'receipts/extra').mkdir()
        with self.assertRaisesRegex(ValueError,'unexpected benchmark'):self.check()
    def test_missing_row(self):
        p=self.d/'raw.csv';p.write_text('\n'.join(p.read_text().splitlines()[:-1])+'\n')
        with self.assertRaises(ValueError):self.check()
    def test_pinned_app_plan_cannot_fall_back_to_legacy_grid(self):
        name='example'; used=self.git/'benchmarks'/name/'verification-plan.json'
        sweep.store(used,None)
        subprocess.run(['git','-C',str(self.git),'-c','user.name=Test','-c','user.email=test@example.invalid',
                        'commit','-qam','pin null app plan'],check=True)
        commit=sweep.git(self.git,'rev-parse','HEAD').decode().strip()
        tree=sweep.git(self.git,'rev-parse','HEAD^{tree}').decode().strip()
        self.plan['after']={'commit':commit,'tree':tree}
        sweep.store(self.planfile,self.plan)
        self.prov['plan_sha256']=sweep.sha(self.planfile)
        self.prov['sources']['after']=sweep.source_record(self.plan['after'],commit)
        self.write()
        with patch.object(sweep.paired,'audit',side_effect=AssertionError('legacy dispatch reached')):
            with self.assertRaisesRegex(ValueError,'pinned app verification plan must be a JSON object'):
                self.check()

    def test_archive_driver_mutation_does_not_change_read_only_input(self):
        source=self.d/'source/cmd/bench/main.go'
        original=source.read_bytes()
        source.chmod(0o444)
        test_sweep_archive.check(self.git,self.planfile,self.out)
        self.assertEqual(source.read_bytes(),original)
        self.assertEqual(stat.S_IMODE(source.stat().st_mode),0o444)

    def test_pgx_calls_match_the_pinned_driver_minimum(self):
        case=self.plan['cases']['example']
        case.update(format='pgx-append',calls=999,input=next(iter(case['input'].values())))
        with self.assertRaisesRegex(ValueError,'at least 1000 calls'):
            sweep.validate(self.plan)
        case['calls']=1000
        self.assertEqual(sweep.validate(self.plan)['cases']['example']['calls'],1000)

    def test_plan_refusals(self):
        for v in (None,[],{},dict(self.plan,rounds=1),dict(self.plan,rounds=True),dict(self.plan,rounds=7),dict(self.plan,cases={}),dict(self.plan,after=self.plan['before'])):
            with self.subTest(v=repr(v)[:75]),self.assertRaises(ValueError):sweep.validate(v)
        v=copy.deepcopy(self.plan);v['cases']['example']['manifest']='../../other'
        with self.assertRaises(ValueError):sweep.validate(v)

if __name__=='__main__': unittest.main()
