package compiler

import (
	"fmt"
	"slices"
	"strings"
)

// Issue #802: a sequential native Rust harness for the actual original
// Go Test roots. Standard Rust libtest uses worker threads; the current
// single-thread Go value/Place carrier must instead preserve one actual
// package-global state and the original Go initialization/root order.
func(e irRustEmitter) writePackageInitializers(root *strings.Builder,captures ...*typedIRArchivedStartupCapture)error{
	if e.p!=nil&&e.p.dependencyCapsuleInput!=nil{
		if len(captures)!=0{return fmt.Errorf("archive capture on dependency capsule startup")}
		return e.writeDependencyCapsuleInitializers(root)
	}
	// Stock packages with real prepared initialization effects use
	// this same source-package initialization boundary. A dependency
	// action runs once before the first actual local dependent package,
	// even if that package has no translated initializer functions.
	var actions []typedIRStockStartupAction
	if e.interfaces!=nil&&e.interfaces.stock!=nil{
		s:=e.interfaces.stock
		if !s.matches(e.p,e.interfaces){return fmt.Errorf("different prepared stock initialization owner")}
		actions=s.initializationActions()
	}
	done:=make([]bool,len(actions))
	for _,action:=range actions{
		if action==nil{return fmt.Errorf("missing prepared stock initialization action")}
		if err:=action.revalidate();err!=nil{return err}
	}
	if e.p.archiveSource!=nil{
		if len(captures)!=1{return fmt.Errorf("missing actual archived stock action emission capture")}
		if err:=e.writeArchivedStockActionInitializers(root,actions,captures[0]);err!=nil{return err}
		if e.p.externalValueStartup!=nil&&(e.p.externalValueEmission==nil||!e.p.externalValueEmission.emitted){return fmt.Errorf("external initialized value has no actual source dependency boundary")}
		return nil
	}
	if len(captures)!=0{return fmt.Errorf("archive capture on ordinary startup")}
	if e.p.Entry != 0 || len(e.p.TestRoots) != 0 {
		order, err := e.p.ordinaryInitOrder()
		if err != nil {
			return err
		}
		if !slices.Equal(order, e.p.InitPackages) {
			return fmt.Errorf("stale typed package initialization order")
		}
	}
	for _,id:=range e.p.InitPackages{
		if id==0||int(id)>=len(e.p.Packages)||e.p.Packages[id].ID!=id{
			return fmt.Errorf("invalid typed initialization package")
		}
		for j,action:=range actions{
			if done[j]||!action.dueFor(id){continue}
			code,err:=action.startupCode(e);if err!=nil{return err}
			if strings.TrimSpace(code)==""||!strings.HasSuffix(code,"\n"){return fmt.Errorf("malformed prepared stock initialization statement")}
			root.WriteString(code)
			done[j]=true
		}
		if err:=e.writeSourcePackageInitializer(root,id);err!=nil{return err}
	}
	for _,emitted:=range done{
		if !emitted{return fmt.Errorf("prepared stock initialization has no actual source dependency boundary")}
	}
	if e.p.externalValueStartup!=nil&&(e.p.externalValueEmission==nil||!e.p.externalValueEmission.emitted){return fmt.Errorf("external initialized value has no actual source dependency boundary")}
	return nil
}

func(e irRustEmitter) writeSourcePackageInitializer(root *strings.Builder,id IRPackageID)error{
	if id==0||int(id)>=len(e.p.Packages)||e.p.Packages[id].ID!=id{
		return fmt.Errorf("invalid typed initialization package")
	}
	if err:=emitTypedIRExternalValueStartup(e,root,id);err!=nil{return err}
	pkg:=e.p.Packages[id]
	var calls []IRSymbolID
	if pkg.InitFunction!=0{calls=append(calls,pkg.InitFunction)}
	calls=append(calls,pkg.InitFuncs...)
	for _,s:=range calls{
		f:=e.p.Function(s);if f==nil||f.Package!=pkg.ID||len(f.Params)!=0||len(f.Results)!=0||f.Receiver!=0{return fmt.Errorf("invalid typed package initializer")}
		fmt.Fprintf(root,"    %s();\n",e.symbol(s))
	}
	return nil
}

func(e irRustEmitter) writeOriginalTestMain(root *strings.Builder,captures ...*typedIRArchivedStartupCapture)error{
	p:=e.p
	if len(p.TestRoots)==0||p.TestingType==nil||p.TestingPackage==nil||p.Entry!=0{return fmt.Errorf("missing actual original test harness roots")}
	root.WriteString("fn main() {\n")
	if err:=e.writePackageInitializers(root,captures...);err!=nil{return err}
	root.WriteString("    let suite = crate::go_testing::Suite::default();\n    let mut results = Vec::new();\n    let mut failed = false;\n")
	for _,t:=range p.TestRoots{
		f:=p.Function(t.Symbol)
		if f==nil||f.Package!=t.Package||f.File!=t.File||len(f.Params)!=1||len(f.Results)!=0||f.Receiver!=0{return fmt.Errorf("invalid concrete original test root: %s",t.Name)}
		formal:=p.Symbols[f.Params[0]].Type
		if !testingActualHandle(p,p.Types[formal].Go){return fmt.Errorf("original test lost canonical opaque *testing.T receiver: %s",t.Name)}
		file,pkg:=p.Files[t.File],p.Packages[t.Package]
		fmt.Fprintf(root,"    { let actual = suite.root(%s);\n",irByteString(t.Name))
		fmt.Fprintf(root,"      let passed = actual.execute(|t| %s(t));\n",e.symbol(t.Symbol))
		root.WriteString("      let report = actual.report();\n      failed |= !passed || report.failed || !report.finished;\n")
		fmt.Fprintf(root,"      results.push(crate::go_test_report::Original { symbol: %d, package: %s, source: %s, declared_name: %s, report });\n    }\n",t.Symbol,quote(pkg.Path),quote(file.Path),quote(t.Name))
	}
	root.WriteString("    crate::go_test_report::finish(&results, &suite.events());\n    if failed { std::process::exit(1); }\n}\n")
	return nil
}

const typedIRTestReportRuntime = `
// Structured raw completion receipt. Name/log bytes use hex to retain
// exact Go bytes even when not valid UTF-8. No generated test output is
// mistaken for a harness event; the verifier asks for a new separate file.
use crate::go_testing::{Report, TestEvent};
use std::fmt::Write as _;
pub struct Original {
    pub symbol: u32,
    pub package: &'static str,
    pub source: &'static str,
    pub declared_name: &'static str,
    pub report: Report,
}

fn hex(out: &mut String, bytes: &[u8]) {
    out.push('"');
    for byte in bytes { write!(out, "{:02x}", byte).unwrap(); }
    out.push('"');
}
fn report(out: &mut String, r: &Report) {
    out.push_str("{\"name_hex\":");
    hex(out, &r.name);
    write!(out, ",\"failed\":{},\"skipped\":{},\"finished\":{},\"logs\":[",
           r.failed, r.skipped, r.finished).unwrap();
    for (i, entry) in r.logs.iter().enumerate() {
        if i != 0 { out.push(','); }
        write!(out, "{{\"symbol\":{},\"file\":{},\"offset\":{},\"text_hex\":",
               entry.site.symbol, entry.site.file, entry.site.offset).unwrap();
        hex(out, &entry.text);
        out.push('}');
    }
    out.push_str("],\"children\":[");
    for (i, child) in r.children.iter().enumerate() {
        if i != 0 { out.push(','); }
        report(out, child);
    }
    out.push_str("]}");
}

pub fn finish(roots: &[Original], events: &[TestEvent]) {
    let mut out = String::from("{\"schema\":\"go2rust-generic-tests/v1\",\"roots\":[");
    for (i, root) in roots.iter().enumerate() {
        if i != 0 {out.push(',');}
        write!(&mut out, "{{\"symbol\":{},\"package_hex\":", root.symbol).unwrap();
        hex(&mut out, root.package.as_bytes());
        out.push_str(",\"source_hex\":");
        hex(&mut out, root.source.as_bytes());
        out.push_str(",\"declared_name_hex\":");
        hex(&mut out, root.declared_name.as_bytes());
        out.push_str(",\"report\":");
        report(&mut out, &root.report);
        out.push('}');
    }
    out.push_str("],\"events\":[");
    for (i, event) in events.iter().enumerate() {
        if i != 0 { out.push(','); }
        out.push_str("{\"name_hex\":");
        hex(&mut out, &event.name);
        write!(&mut out, ",\"action\":\"{}\"}}", event.action).unwrap();
    }
    out.push_str("]}\n");
    if let Some(path) = std::env::var_os("GO2RUST_TEST_RECEIPT") {
        use std::io::Write;
        let mut receipt = std::fs::OpenOptions::new().write(true).create_new(true)
            .open(path).expect("new original test receipt");
        receipt.write_all(out.as_bytes()).expect("write original test receipt");
    } else {
        for root in roots {
            let status = if root.report.failed || !root.report.finished { "FAIL" }
                else if root.report.skipped { "SKIP" } else { "PASS" };
            eprintln!("{} {}", status, String::from_utf8_lossy(&root.report.name));
        }
    }
}
`
