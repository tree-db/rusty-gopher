package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTypedIRPrivateOrdinaryFlagLogPairedSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	simple := func(body string) map[string]string {
		return map[string]string{"go.mod": "module example.test/paired\n\ngo 1.26.3\n", "main.go": body}
	}
	write := func(t *testing.T, dir string, files map[string]string) {
		t.Helper()
		for name, data := range files {
			dst := filepath.Join(dir, name)
			if e := os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
				t.Fatal(e)
			}
			if e := os.WriteFile(dst, []byte(data), 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
	for _, fixture := range []struct {
		name                      string
		files                     map[string]string
		main                      string
		counterparts, prior, regs int
	}{
		{"neutral", simple(strings.Replace(typedIRMixedFlagLogNeutral, "name:=\"world\"\n if len(flag.Args())>0{name=flag.Args()[0]}", "args:=flag.Args()\n name:=\"world\"\n if len(args)>0{name=args[0]}", 1)), "main.go", 1, 0, 1},
		{"original-hello", typedIRMixedFlagLogOriginalHelloInputs(), "hello.go", 2, 1, 2},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			for _, readable := range []bool{false, true} {
				layout := "default"
				if readable {
					layout = "readable"
				}
				t.Run(layout, func(t *testing.T) {
					dir := t.TempDir()
					write(t, dir, fixture.files)
					before := typedIRFlagOrdinaryTree(t, dir)
					p, e := loadTypedIR(dir, ".", "omit")
					if e != nil {
						t.Fatal(e)
					}
					p.Compiler.typedIRReadableLocals = readable
					p.Compiler.typedIRReadableModules = readable
					q, s, e := typedIRErrorsJoinPrepareOrdinary(p)
					if e != nil || q == nil || s == nil || s.flagBool == nil || s.flagBool.generic == nil || q.ordinaryLog == nil || s.processExit == nil {
						t.Fatal("missing actual paired ordinary flag/log transaction", e)
					}
					flag, log, u := s.flagBool, q.ordinaryLog, s.processExit
					g := flag.generic
					m := log.plan.mixed
					if m == nil || !m.matches(p, s.bindings) || len(m.prior) != fixture.prior || !flag.genericFinalOwner(s) || !log.finalOwner() || flag.revalidate() != nil || log.revalidate() != nil ||
						!typedIRFlagLogPairedActions(s) || !typedIRFlagLogPairedExit(s, g) || len(g.registrations) != fixture.regs || g.usage == nil || g.usage.target != m.exit.frame ||
						len(g.usage.calls) != 0 || len(g.usage.defaults) != 1 || !u.exit || u.independent != nil || u.internalFlag != g || u.streams == nil || u.streams != q.processStreams ||
						u.args == nil || u.args.internalFlag != g || len(u.args.source) != 0 || len(u.args.folded) != 0 || len(u.args.physical) != 0 ||
						len(log.plan.operations) != 3 || len(log.formats) != 1 || len(m.dynamic) != 1 || q.inheritedFile != nil || !q.ownsStandardImport(g.source.Type, m.flag) || !q.ownsStandardImport(g.source.Type, m.log) || !q.ownsStandardImport(g.source.Type, m.osPkg) || !q.ownsStandardImport(g.source.Type, m.fmtPkg) {
						t.Fatal("different actual paired flag/logger/process/stream source and selected archive task authority")
					}
					order := append([]string(nil), log.actionOrder.actions...)
					reject := func(name string, change func() func()) {
						t.Helper()
						undo := change()
						a, b := flag.revalidate(), log.revalidate()
						undo()
						if a == nil || b == nil || flag.revalidate() != nil || log.revalidate() != nil {
							t.Fatal("different actual paired proof refusal/restoration", name, a, b)
						}
					}
					reject("wrong archived startup order", func() func() {
						old := log.actionOrder.actions
						v := append([]string(nil), old...)
						v[1], v[2] = v[2], v[1]
						log.actionOrder.actions = v
						return func() { log.actionOrder.actions = old }
					})
					reject("different private archive custody", func() func() {
						old:=log.actionOrder.custodyFingerprint
						log.actionOrder.custodyFingerprint[0]^=1
						return func(){log.actionOrder.custodyFingerprint=old}
					})
					reject("different emitted archive identity", func() func() {
						old:=log.actionOrder.fingerprint
						log.actionOrder.fingerprint[0]^=1
						return func(){log.actionOrder.fingerprint=old}
					})
					reject("half-ready owner", func() func() { old := log.ready; log.ready = false; return func() { log.ready = old } })
					reject("missing direct user exit", func() func() { old := u.exit; u.exit = false; return func() { u.exit = old } })
					reject("missing independent inherited stream", func() func() {
						old := q.processStreams
						q.processStreams = nil
						return func() { q.processStreams = old }
					})
					reject("different callback target", func() func() { old := g.usage.target; g.usage.target = nil; return func() { g.usage.target = old } })
	                savedContact:=flag.effects.logContact
                if savedContact==nil||savedContact.owner!=log||savedContact.variable!=m.streamVariable{t.Fatal("missing actual selected logger stderr contact")}
                flag.effects.logContact=nil
                errContact:=flag.revalidate()
                flag.effects.logContact=savedContact
                if errContact==nil||flag.revalidate()!=nil||log.revalidate()!=nil{t.Fatal("different copied logger contact refusal/restoration",errContact)}
				if e = emitTypedIR(p, q); e != nil {
						t.Fatal("actual paired ordinary flag/log source emission", e)
					}
					out := p.Compiler.files
					var rs []byte
					for _, row := range p.Compiler.manifest {
						if row.Go == fixture.main {
							rs = out[row.Rust]
						}
					}
					if len(rs) == 0 || len(p.Compiler.manifest) != fixture.counterparts || !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
						t.Fatal("different untouched original source counterpart roster")
					}
					for marker, count := range map[string]int{
						"crate::go_typed_flag_bool::flag_usage_store(": 1, "crate::go_typed_flag_bool::flag_print_defaults(": 1, "crate::go_process_stream::write_discard(": 1,
						"crate::go_ordinary_log::set_flags(": 1, "crate::go_ordinary_log::set_prefix(": 1, "crate::go_ordinary_log::write_discard(": 1,
						"::std::process::exit(__rg_exit_status)": 1, "::std::process::exit(1)": 1,
					} {
						if bytes.Count(rs, []byte(marker)) != count {
							t.Fatal("different actual paired emitted operation", marker, bytes.Count(rs, []byte(marker)))
						}
					}
					markers := map[string]string{"iter": "crate::go_iter_startup::initialize();", "flag": "crate::go_typed_flag_bool::initialize_flag_command(", "log": "crate::go_ordinary_log::initialize();"}
					root := out["src/main.rs"]
					last := -1
					for _, name := range order {
						marker := []byte(markers[name])
						at := bytes.Index(root, marker)
						if at <= last || bytes.Count(root, marker) != 1 {
							t.Fatal("different actual emitted paired archive action order", name, at, last)
						}
						last = at
					}
					if !bytes.Equal(out["src/go_typed_flag_bool.rs"], typedIRFlagBoolRuntime) || !bytes.Equal(out["src/go_ordinary_log.rs"], typedIROrdinaryLogRuntime) || len(out["src/go_process_args.rs"]) == 0 || len(out["src/go_process_stream.rs"]) == 0 {
						t.Fatal("different actual independent runtime asset ownership")
					}
					var command, logger struct {
						Schema  string
						Order   []string `json:"startup_action_order"`
						Archive string   `json:"paired_archive_order_sha256"`
						Direct  bool     `json:"direct_user_os_owner"`
					}
					var process struct {
						Schema     string
						Operations []string
						Direct     bool `json:"direct_user_os_owner"`
						Source     *int `json:"args_actual_checked_source_sites"`
						Physical   *int `json:"args_actual_physical_loads"`
					}
					if e = json.Unmarshal(out["go2rust-stock-flag-command.json"], &command); e != nil {
						t.Fatal(e)
					}
					if e = json.Unmarshal(out["go2rust-stock-ordinary-log.json"], &logger); e != nil {
						t.Fatal(e)
					}
					if e = json.Unmarshal(out["go2rust-stock-process-exit.json"], &process); e != nil {
						t.Fatal(e)
					}
					if command.Schema != "go2rust-stock-flag-command/v2" || logger.Schema != "go2rust-stock-ordinary-log/paired-v1" || process.Schema != "go2rust-ordinary-flag-private-backing-with-exit-stream-log/v1" ||
						!reflect.DeepEqual(command.Order, order) || !reflect.DeepEqual(logger.Order, order) || command.Archive != fmt.Sprintf("%x", log.actionOrder.fingerprint) || logger.Archive != command.Archive ||
						!command.Direct || !logger.Direct || !process.Direct || !reflect.DeepEqual(process.Operations, []string{"os.Exit(int)", "fmt.Fprintf(inherited standard stream)"}) || process.Source == nil || *process.Source != 0 || process.Physical == nil || *process.Physical != 0 {
						t.Fatal("different actual paired source receipts")
					}
					t.Logf("ACTUAL_PAIRED_FLAG_LOG_SOURCE source=%s layout=%s prior=%d archive_order=%s exit=1 stream=1 private_args=1 log=3 dynamic=1 copied=8", fixture.name, layout, fixture.prior, strings.Join(order, ","))
				})
			}
		})
	}
	earlier := simple(strings.Replace(typedIRMixedFlagLogNeutral, "import (", "import ( _ \"example.test/paired/other\";", 1))
	earlier["other/other.go"] = "package other\nvar V = value()\nfunc value()int{return 1}\n"
	for _, c := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"direct-args", simple(strings.Replace(typedIRMixedFlagLogNeutral, "name:=\"world\"", "name:=os.Args[0]", 1)), "zero direct Args"},
		{"earlier-initializer", earlier, "earlier local observable initializer"},
		{"dynamic-expression", simple(strings.Replace(typedIRMixedFlagLogNeutral, "\"invalid %q\",name", "\"invalid %q\",name+\"!\"", 1)), "scalar lexical operand"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, c.files)
			before := typedIRFlagOrdinaryTree(t, dir)
			p, e := loadTypedIR(dir, ".", "omit")
			if e != nil {
				t.Fatal(e)
			}
			q, s, e := typedIRErrorsJoinPrepareOrdinary(p)
			if e == nil || !strings.Contains(e.Error(), c.want) || s != nil || q != nil && q.stock != nil || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 || !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
				t.Fatal("different actual paired provider scope refusal", e)
			}
			t.Logf("ACTUAL_PAIRED_FLAG_LOG_SOURCE_REFUSAL case=%s actual=%v", c.name, e)
		})
	}

}

func TestTypedIRMixedFlagLogArchiveFingerprintRelocation(t *testing.T) {
 names:=[]string{"example.test/paired","flag","log"}
 locals:=map[string]IRPackageID{"example.test/paired":1}
 tasks:=map[string]typedIRSelectedStartupArchiveTask{
  "example.test/paired":{path:"example.test/paired",export:"/cache/one/main.a",symbol:"main..inittask",bytes:51,size:16,digest:[32]byte{1}},
  "flag":{path:"flag",export:"/cache/one/flag.a",symbol:"flag..inittask",bytes:52,size:16,digest:[32]byte{2}},
  "log":{path:"log",export:"/cache/one/log.a",symbol:"log..inittask",bytes:53,size:16,digest:[32]byte{3}},
 }
 deps:=map[string][]string{"example.test/paired":{"flag","log"}}
 order:=[]string{"flag","log","example.test/paired"}
 projected:=[]string{"flag","log"}
 localOrder:=[]IRPackageID{1}
 a,c:=typedIRMixedFlagLogFingerprints(names,locals,tasks,deps,order,localOrder,projected)
 for path,row:=range tasks{row.export=strings.Replace(row.export,"/cache/one/","/cache/two/",1);tasks[path]=row}
 b,d:=typedIRMixedFlagLogFingerprints(names,locals,tasks,deps,order,localOrder,projected)
 if a!=b||c==d{t.Fatal("archive relocation changed emitted identity or failed to change private custody")}
 row:=tasks["flag"];row.digest[0]++;tasks["flag"]=row
 b2,d2:=typedIRMixedFlagLogFingerprints(names,locals,tasks,deps,order,localOrder,projected)
 if b2==b||d2==d{t.Fatal("different archive bytes retained old fingerprint")}
 b3,d3:=typedIRMixedFlagLogFingerprints(names,locals,tasks,deps,[]string{"log","flag","example.test/paired"},localOrder,[]string{"log","flag"})
 if b3==b2||d3==d2{t.Fatal("different action order retained old fingerprint")}
}
