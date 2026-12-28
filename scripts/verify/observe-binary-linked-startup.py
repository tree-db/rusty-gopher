#!/usr/bin/env python3
"""Evidence only: observe a dormant binary dependency and sibling startup in two native links."""
import hashlib
import json
import os
from pathlib import Path
import re
import shlex
import shutil
import stat
import subprocess
import sys
import tempfile

REF = 'e9d5023e6a9746ecf4c8b69943628afb6e5ebc00'
READER = 'internal/compiler/typed_ir_native_linked_init_elf.go'
READER_BLOB = 'b7c5fe1a7d868451e069eae3326b2eaff04cacba'
MODULE = 'example.invalid/startupobserver'
BASE_GO_MOD = 'module ' + MODULE + '\n\ngo 1.26.3\n'
MAIN = '''package main
import (
    "example.invalid/startupobserver/a"
    "example.invalid/startupobserver/b"
)
func main() {
    if a.Value() + b.Value() != 23 { panic("startup state") }
}
'''
STEM = '''var state int
func init() { state = %d }
func Value() int { return state }
'''
A = 'package a\n' + STEM % 11
B = 'package b\n' + STEM % 12
A_BINARY = ('package a\nimport "encoding/binary"\n' + STEM % 11 + '''
func dormant() {
    var raw [8]byte
    binary.LittleEndian.PutUint64(raw[:], 17)
}
''')
WRAPPER = r'''package main

import (
    "encoding/json"
    "fmt"
    "io"
    "os"
)
func main() {
    if len(os.Args) != 3 { os.Exit(2) }
    f, err := os.Open(os.Args[1])
    if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(2) }
    defer f.Close()
    raw, err := io.ReadAll(io.LimitReader(f, (32 << 20) + 1))
    if err != nil || len(raw) > 32 << 20 {
        fmt.Fprintln(os.Stderr, "unreadable or over-limit ELF"); os.Exit(2)
    }
    proof, err := typedIRInspectNativeLinkedInitELF(raw, os.Args[2])
    if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(2) }
    enc := json.NewEncoder(os.Stdout)
    enc.SetIndent("", "  ")
    if enc.Encode(proof) != nil { os.Exit(2) }
}
'''
PROFILE = dict(GOVERSION='go1.26.3', GOHOSTOS='linux', GOHOSTARCH='amd64',
               GOOS='linux', GOARCH='amd64', GOAMD64='v1', CGO_ENABLED='0',
               GOTOOLCHAIN='local', GOFLAGS='', GOWORK='off', GOPROXY='off',
               GOSUMDB='off', GOEXPERIMENT='', GOENV='off')
LIMIT = 64 << 20
GO_FLAGS = ['-p=1', '-trimpath', '-mod=readonly', '-buildvcs=false']


def require(ok, detail):
    if not ok:
        raise RuntimeError(detail)


def regular_bytes(p, limit=LIMIT):
    # Paths are privately staged here, or controlled by the authenticated
    # SDK/isolated Go build cache; not arbitrary externally supplied trees.
    with p.open('rb') as f:
        st = os.fstat(f.fileno())
        require(stat.S_ISREG(st.st_mode) and not p.is_symlink()
                and st.st_size <= limit, f'bad regular input: {p}')
        data = f.read(limit + 1)
    require(len(data) == st.st_size, f'file changed or too large: {p}')
    return data


def sha(data):
    return hashlib.sha256(data).hexdigest()


def git_blob(data):
    return hashlib.sha1(('blob %d\0' % len(data)).encode('ascii') + data).hexdigest()


def snapshot(p):
    data = regular_bytes(p)
    return {'bytes': len(data), 'sha256': sha(data)}


def sdk_profile_receipt(profile, sdk, execution_goenv):
    # With GOENV=off, cmd/go reports the EnvFile path as "", not the
    # process input token "off". Keep the input override independently.
    expected = {**PROFILE, 'GOENV': '', 'GOROOT': str(sdk)}
    reported = {k: profile.get(k) for k in expected}
    mismatches = {}
    for field, want in expected.items():
        got = reported[field]
        matches = (isinstance(got, str) and Path(got) == sdk) if field == 'GOROOT' else (got == want)
        if field not in profile or not matches:
            mismatches[field] = {'expected': want, 'reported': got, 'field_present': field in profile}
    return {'input_goenv': execution_goenv, 'expected': expected, 'reported': reported,
            'mismatches': mismatches}


def put(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2) + '\n', encoding='utf-8')


def run(argv, cwd, env, log, seconds=180):
    with log.with_suffix('.stdout').open('xb') as stdout, log.with_suffix('.stderr').open('xb') as stderr:
        got = subprocess.run([str(x) for x in argv], cwd=cwd, env=env,
                             stdin=subprocess.DEVNULL, stdout=stdout, stderr=stderr,
                             timeout=seconds, check=False)
    put(log.with_suffix('.command.json'), {'argv': [str(x) for x in argv], 'status': got.returncode})
    require(got.returncode == 0, f'command failed: {log}')
    return regular_bytes(log.with_suffix('.stdout'))


def decode_rows(raw, root, sdk, cache):
    # go list emits a JSON stream, not a JSON array.
    rows, decoder, rest = {}, json.JSONDecoder(), raw.decode('utf-8').lstrip()
    while rest:
        row, end = decoder.raw_decode(rest)
        rest = rest[end:].lstrip()
        name, directory = row['ImportPath'], Path(row['Dir']).resolve(strict=True)
        require(name not in rows and not row.get('Error') and not row.get('DepsErrors')
                and not row.get('Incomplete') and not row.get('ForTest')
                and not row.get('DefaultGODEBUG'), f'unsupported row: {name}')
        local = name in (MODULE, MODULE + '/a', MODULE + '/b')
        require((local and directory.is_relative_to(root) and row.get('Module', {}).get('Main')
                 and row['Module']['Path'] == MODULE and row['Module']['GoVersion'] == '1.26.3')
                or (not local and row.get('Standard') and row.get('Goroot')
                    and directory.is_relative_to(sdk / 'src') and not row.get('Module')), f'bad source owner: {name}')
        require(not row.get('CgoFiles') and not row.get('CFiles') and not row.get('CXXFiles')
                and not row.get('MFiles') and not row.get('SwigFiles') and not row.get('SwigCXXFiles')
                and not row.get('FFiles') and not row.get('SysoFiles') and not row.get('EmbedFiles'),
                f'unexpected selected source kind: {name}')
        imports = row.get('Imports', [])
        remaps = row.get('ImportMap', {})
        require(all(remaps.get(x, x) == x for x in imports) and
                all(key == value and key in imports for key, value in remaps.items()), f'remapped import: {name}')
        fields = {}
        for key in ('GoFiles', 'CompiledGoFiles', 'SFiles', 'HFiles'):
            fields[key] = []
            for listed in row.get(key, []):
                p = (directory / listed).resolve(strict=True)
                require(p.parent == directory, f'outside selected package directory: {name}/{listed}')
                fields[key].append({'file': p.name, **snapshot(p)})
        if local:
            wanted = {'a.go'} if name.endswith('/a') else {'b.go'} if name.endswith('/b') else {'main.go'}
            require(all({x['file'] for x in fields[k]} == wanted and len(fields[k]) == 1
                        for k in ('GoFiles', 'CompiledGoFiles')), f'unexpected authored package inventory: {name}')
        export = None
        if row.get('Export'):
            p = Path(row['Export']).resolve(strict=True)
            require(p.is_relative_to(cache), f'outside isolated build cache: {name}')
            export = {'file': str(p), **snapshot(p)}
        rows[name] = {'files': fields, 'imports': imports, 'archive': export}
    require(set((MODULE, MODULE + '/a', MODULE + '/b')).issubset(rows), 'missing authored selected rows')
    require(all(dep in rows for item in rows.values() for dep in item['imports']), 'incomplete selected imports')
    return rows


def retain_link_cfg(stderr, temporary, cache, out, rows, wanted, linker):
    trace = stderr.decode('utf-8')
    roots = re.findall(r'^WORK=(.+)$', trace, re.MULTILINE)
    require(len(roots) == 1, 'missing or ambiguous actual Go work root')
    work = Path(roots[0]).resolve(strict=True)
    require(work.parent == temporary, 'Go work root outside isolated TMPDIR')

    def traced_path(raw):
        if raw.startswith('$WORK/'):
            raw = str(work) + raw[len('$WORK'):]
        p = Path(raw)
        require(p.is_absolute(), f'non-absolute linker input: {raw}')
        return p.resolve(strict=True)

    # Go driver shell.fmtCmd writes the displayed $WORK spelling;
    # under -trimpath the line may begin with a GOROOT= assignment.
    lines = []
    for raw_line in trace.splitlines():
        if ' -importcfg ' not in raw_line:
            continue
        tokens = shlex.split(raw_line)
        if str(linker) in tokens:
            tool_index = tokens.index(str(linker))
            require(all(re.fullmatch('[A-Za-z_][A-Za-z0-9_]*=.*', t) for t in tokens[:tool_index]),
                    'unexpected command prefix on linker trace')
            lines.append(tokens[tool_index + 1:])
    require(len(lines) == 1, 'missing or ambiguous exact SDK linker command')
    line = lines[0]
    require(len(line) >= 5 and line.count('-importcfg') == line.count('-o') == 1
            and line[0] == '-o' and line[2] == '-importcfg', 'unexpected stock linker argv layout')
    cfg = traced_path(line[3])
    require(cfg.is_relative_to(work) and cfg.name == 'importcfg.link', 'unexpected actual link config identity')
    link_main = traced_path(line[-1])
    data = regular_bytes(cfg)
    (out / 'importcfg.link').write_bytes(data)
    parsed = {}
    meta = []
    for raw in data.decode('utf-8').splitlines():
        if raw.startswith('modinfo '):
            meta.append(raw)
            continue
        require(raw.startswith('packagefile '), 'non-ordinary link config record')
        name, path = raw.removeprefix('packagefile ').split('=', 1)
        require(name not in parsed, f'duplicate link packagefile: {name}')
        require(Path(path).is_absolute(), f'non-absolute raw link packagefile: {name}')
        p = Path(path).resolve(strict=True)
        require(p.is_relative_to(work) or p.is_relative_to(cache), f'outside isolated link input: {name}')
        require(name in rows and rows[name]['archive'], f'link packagefile absent from selected exports: {name}')
        got = snapshot(p)
        planned = rows[name]['archive']
        require(got == {k: planned[k] for k in got}, f'linked archive bytes differ from selected export: {name}')
        parsed[name] = {'file': str(p), **got}
    require(len(meta) == 1 and wanted <= parsed.keys() and MODULE in parsed
            and str(link_main) == parsed[MODULE]['file'], 'missing actual link owner/root archive identity')
    put(out / 'joined-link-inputs.json', {'linker': str(linker), 'main_archive': str(link_main), 'owners': parsed})
    return parsed


def observe(which, root, out, env, go, sdk, cache, tmp, inspector, linker):
    root.mkdir()
    out.mkdir()
    for rel, data in {'go.mod': BASE_GO_MOD, 'main.go': MAIN, 'a/a.go': A_BINARY if which == 'dormant' else A,
                      'b/b.go': B}.items():
        dest = root / rel
        dest.parent.mkdir(exist_ok=True)
        dest.write_bytes(data.encode('ascii'))
    sources = sorted(root.rglob('*.go')) + [root / 'go.mod']
    def authored():
        return {str(p.relative_to(root)): snapshot(p) for p in sources}
    def selected(label):
        raw = run([go, 'list', *GO_FLAGS, '-deps', '-compiled', '-export', '-json', '.'],
                  root, env, out / label)
        return decode_rows(raw, root, sdk, cache)
    before = authored()
    rows = selected('selected-before')
    expected_imports = ['encoding/binary'] if which == 'dormant' else []
    require(rows[MODULE + '/a']['imports'] == expected_imports and
            rows[MODULE + '/b']['imports'] == [] and
            rows[MODULE]['imports'] == [MODULE + '/a', MODULE + '/b'] and
            ('encoding/binary' in rows) == (which == 'dormant'), 'dormant/control selected cut differs')
    put(out / 'selected-census.json', rows)
    shutil.copytree(root, out / 'original')
    elf = out / 'native.elf'
    run([go, 'build', *GO_FLAGS, '-work', '-x', '-o', elf, '.'], root, env, out / 'linked-build')
    watched = {MODULE + '/a': 'a', MODULE + '/b': 'b'}
    if which == 'dormant':
        watched['encoding/binary'] = 'encoding-binary'
    joined = retain_link_cfg(regular_bytes(out / 'linked-build.stderr'), tmp, cache, out, rows, watched.keys(), linker)
    require(authored() == before and selected('selected-after') == rows and authored() == before,
            'source/selected export drift')
    task_archive = {}
    for name, label in sorted(watched.items()):
        export = rows[name]['archive']
        archive = out / (label + '.a')
        archive.write_bytes(regular_bytes(Path(export['file'])))
        require(snapshot(archive) == {k: joined[name][k] for k in ('bytes', 'sha256')}, 'wrong retained archive')
        nm = run([go, 'tool', 'nm', '-size', archive], root, env, out / (label + '-archive-nm'))
        wanted = name + '..inittask'
        # The pinned compiler serializes state+nfn header (8 bytes),
        # then 8-byte target PCs. nm is size metadata, not relocations.
        symbols = []
        for line in nm.decode('utf-8').splitlines():
            tokens = line.split()
            if tokens and tokens[-1] == wanted:
                require(len(tokens) >= 4 and re.fullmatch('[0-9a-fA-F]+', tokens[-4])
                        and tokens[-3].isdigit(), f'unknown nm task row: {line}')
                symbols.append(int(tokens[-3]))
        if name == 'encoding/binary' and not symbols:
            task_archive[name] = {'symbol': wanted, 'bytes': None, 'size_only_class': 'not-observed-by-nm'}
            continue
        require(len(symbols) == 1 and symbols[0] >= 8 and (symbols[0] - 8) % 8 == 0,
                f'missing/ambiguous exact compiled task size: {name}')
        task_archive[name] = {'symbol': wanted, 'bytes': symbols[0],
                              'size_only_class': 'header-only' if symbols[0] == 8 else 'has-function-slots'}
    # Do not invoke elf. Only the separate, source-pinned inspector runs.
    image = snapshot(elf)
    task_bytes = run([inspector, elf, MODULE], root, env, out / 'linked-init-inspector', seconds=40)
    tasks = json.loads(task_bytes)
    require(snapshot(elf) == image and tasks['binary_sha256'] == image['sha256']
            and tasks['binary_bytes'] == image['bytes'] and tasks['build_path'] == MODULE
            and tasks['go_version'] == 'go1.26.3', 'different linked snapshot')
    arrays = {key: [t['symbol'] for t in tasks[key]['tasks']] for key in ('runtime_list', 'main_list')}
    local_tasks = {MODULE + '/a..inittask', MODULE + '/b..inittask'}
    sibling_order = [sym for sym in arrays['main_list'] if sym in local_tasks]
    require(len(sibling_order) == 2 and set(sibling_order) == local_tasks
            and not local_tasks.intersection(arrays['runtime_list']), 'missing actual local linked sibling tasks')
    for package, found in task_archive.items():
        memberships = [(series, i) for series, items in arrays.items()
                       for i, sym in enumerate(items) if sym == found['symbol']]
        require(len(memberships) <= 1, f'ambiguous task list owner: {package}')
        if package != 'encoding/binary':
            require(len(memberships) == 1 and memberships[0][0] == 'main_list'
                    and found['size_only_class'] == 'has-function-slots', 'different owned local task')
        if memberships:
            series, i = memberships[0]
            row = tasks[series]['tasks'][i]
            require(found['bytes'] == row['record']['size'] and row['nfns'] > 0,
                    f'archive/link task size differs: {package}')
        found['linked_membership'] = memberships
    put(out / 'observation.json', {'original': before, 'arrays': arrays,
                                   'local_sibling_order': sibling_order,
                                   'watched_archive_tasks': task_archive,
                                   'native_elf_not_launched': True})
    return sibling_order


def main():
    require(len(sys.argv) == 4, 'usage: observer.py /approved/sdk/bin/go exact-elf-reader.go absent-evidence-dir')
    go = Path(sys.argv[1]).resolve(strict=True)
    sdk = go.parent.parent
    require(go == sdk / 'bin/go' and go.is_file(), 'stock resolved SDK bin/go required')
    reader = regular_bytes(Path(sys.argv[2]).absolute(), 24 << 10)
    require(git_blob(reader) == READER_BLOB and reader.startswith(b'package compiler\n'),
            f'exact reader bytes required from {REF}:{READER}')
    dest = Path(sys.argv[3]).absolute()
    os.umask(0o077)
    dest.mkdir(mode=0o700)  # Must not already exist, including symlinks.
    with tempfile.TemporaryDirectory(prefix='rg-native-startup-') as block:
        scratch = Path(block).resolve()
        cache, tmp = scratch / 'gocache', scratch / 'tmp'
        home, mod, gopath = scratch / 'home', scratch / 'gomodcache', scratch / 'gopath'
        for d in (cache, tmp, home, mod, gopath):
            d.mkdir()
        env = {k: v for k, v in PROFILE.items() if k not in ('GOVERSION', 'GOHOSTOS', 'GOHOSTARCH')}
        env.update(GOROOT=str(sdk), HOME=str(home), GOCACHE=str(cache), GOMODCACHE=str(mod),
                   GOPATH=str(gopath), TMPDIR=str(tmp), PATH=str(go.parent), GOVCS='*:off', LC_ALL='C')
        raw = run([go, 'env', '-json', *PROFILE.keys(), 'GOTOOLDIR', 'GOROOT'], scratch, env, dest / 'sdk-env')
        profile = json.loads(raw)
        receipt = sdk_profile_receipt(profile, sdk, env['GOENV'])
        put(dest / 'sdk-profile-check.json', receipt)
        require(not receipt['mismatches'], 'not the pinned stock Linux/amd64/v1/cgo-off profile: '
                + json.dumps(receipt['mismatches'], sort_keys=True))
        tools = Path(profile['GOTOOLDIR']).resolve(strict=True)
        require(tools == sdk / 'pkg/tool/linux_amd64', 'different resolved SDK host tools')
        # The stock SDK ships cmd/nm source, not a prebuilt nm binary.
        # go tool nm builds the SDK builtin on demand in the isolated Go cache.
        fingerprints = {'go': snapshot(go), **{name: snapshot(tools / name) for name in ('compile', 'link')}}
        (dest / 'exact-reader.go.txt').write_bytes(reader)
        put(dest / 'provenance.json', {'reference_commit_for_reader': REF, 'reader_path': READER,
                                      'reader_git_blob': READER_BLOB, 'reader_sha256': sha(reader),
                                      'sdk_tool_fingerprints': fingerprints,
                                      'sdk_trust': 'from separately authenticated provisioned SDK; fingerprints are not origin proof'})
        inspector_source = scratch / 'inspector'
        inspector_source.mkdir()
        (inspector_source / 'go.mod').write_text('module example.invalid/linkobserver\n\ngo 1.26.3\n', encoding='ascii')
        (inspector_source / 'reader.go').write_bytes(reader.replace(b'package compiler\n', b'package main\n', 1))
        (inspector_source / 'main.go').write_text(WRAPPER, encoding='ascii')
        (dest / 'inspector-wrapper.go.txt').write_text(WRAPPER, encoding='ascii')
        inspector = scratch / 'linked-inspector'
        run([go, 'build', *GO_FLAGS, '-o', inspector, '.'], inspector_source, env, dest / 'inspector-build')
        put(dest / 'inspector-digests.json', {'executable': snapshot(inspector),
                                             'derived_reader': snapshot(inspector_source / 'reader.go'),
                                             'wrapper': snapshot(inspector_source / 'main.go')})
        control = observe('control', scratch / 'control', dest / 'control',
                          env, go, sdk, cache, tmp, inspector, tools / 'link')
        dormant = observe('dormant', scratch / 'dormant', dest / 'dormant',
                          env, go, sdk, cache, tmp, inspector, tools / 'link')
        require(all(snapshot(p) == fingerprints[k]
                    for k, p in {'go': go, **{k: tools / k for k in ('compile', 'link')}}.items()),
                'SDK binaries changed')
        put(dest / 'comparison.json', {'control_order': control, 'dormant_order': dormant,
                                       'order_changed': control != dormant,
                                       'verdict': 'physical linked evidence only',
                                       'non_claims': ['no native command run', 'no stdout comparison',
                                                      'no decoder for archive relocation edges or source effects',
                                                      'no Rust translation, provider, startup, or admission authority']})
        manifest = {str(p.relative_to(dest)): snapshot(p) for p in sorted(dest.rglob('*')) if p.is_file()}
        put(dest / 'SHA256-MANIFEST.json', manifest)


if __name__ == '__main__':
    main()
