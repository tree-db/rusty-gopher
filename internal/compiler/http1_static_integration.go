package compiler

import (
	_ "embed"
	"go/ast"
	"go/types"
	"strings"
)

const staticHTTP1Profile = "http1-static-hyper-v1"

//go:embed runtime/http1_static.rs
var http1StaticRuntime []byte

//go:embed runtime/http1_backend.rs
var http1StaticBackend string

//go:embed runtime/profiles/http1-static-hyper-v1/Cargo.toml
var http1StaticCargo []byte

//go:embed runtime/profiles/http1-static-hyper-v1/Cargo.lock
var http1StaticLock []byte

func (c *Compiler) collectHTTP1Static() {
	if c.http1Profile == "" { return }
	if !c.stockHTTP1 || !c.standardFmtErrors || c.pkgs["net/http"] != nil ||
		c.pkgs["fmt"] != nil || len(c.pkgs) != 1 || c.heapProfileName != "" || !c.literalNumericProfile() {
		fail("http1-profile", "requires a single stock Go Linux amd64-v1 command importing net/http and fmt")
	}
	for k,p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[k] || len(p.Files)==0 {
			fail("http1-profile","requires an explicit non-test command package")
		}
		plan,err:=bindHTTP1Static(p.Files,p.Info)
		if err!=nil { c.bad(p.Files[0].Pos(),"http1-profile",err.Error()) }
		c.workerStockProfile(plan.entry,"HTTP1 static profile requires pinned Go 1.26.3 and no build overrides")
		c.http1Package,c.http1Static=k,plan
	}
}

func (e Emitter) renderHTTP1Function(d *ast.FuncDecl) (string,bool) {
	p:=e.c.http1Static
	if p==nil {return "",false}
	name:=e.c.readableName(e.p.Info.Defs[d.Name],d.Name.Name)
	if d==p.entry {
		return p.renderEntry(name,quote,func(f *types.Func) string {
			return "crate::"+e.c.layoutPackageMember(e.c.http1Package,f,f.Name())
		}),true
	}
	if h,ok:=p.handlers[d];ok {return h.render(name,rustLiteralByteString),true}
	return "",false
}

func (c *Compiler) emitHTTP1Static(top *strings.Builder) {
	if c.http1Static==nil {return}
	top.WriteString("#[cfg(not(all(target_arch=\"x86_64\",target_os=\"linux\",target_env=\"gnu\")))] compile_error!(\"HTTP1 static profile requires Linux x86-64 GNU\");\n")
	top.WriteString("pub mod go_http1;\n")
	c.files["src/go_http1.rs"]=http1StaticRuntime
	c.files["src/go_http1/backend.rs"]=[]byte(withStdoutSigpipe(http1StaticBackend))
}
