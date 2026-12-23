package compiler

import (
	_ "embed"
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

//go:embed runtime/borrowed_process_output.rs
var borrowedProcessOutputRuntime []byte

type borrowedProcessIOPlan struct {
	imports   map[*ast.ImportSpec]bool
	fields    map[*ast.SelectorExpr]borrowedProcessFieldUse
	hasOutput bool
	console   *borrowedProcessConsolePlan
}

// Only the combined process-role coordinator may call this after building
// all of the distinct owners' actual runtime plans. Pure role discovery
// alone never commits an os import. Function bodies continue to lower
// normally, including the genuine source of argv and typed field values.
func (c *Compiler) installBorrowedProcessIO(bindings []*borrowedProcessBindingPlan, readyOther map[*ast.SelectorExpr]processOSRole) bool {
	if c == nil {
		return false
	}
	p := c.prepareBorrowedProcessIOForInit(bindings, readyOther, c.closedPackageInit)
	if p == nil {
		return false
	}
	c.commitPreparedBorrowedProcessIO(p)
	return true
}

// Explicit owned-command startup can check the prospective initializer
// without first writing any of the native process role flags.
func (c *Compiler) prepareBorrowedProcessIOForInit(bindings []*borrowedProcessBindingPlan,
	readyOther map[*ast.SelectorExpr]processOSRole, init *closedPackageInitPlan) *borrowedProcessIOPlan {
	if c == nil || c.borrowedProcessIO != nil || !c.stockProcessOS ||
		init == nil || init.stockTestOnly || c.heapProfileName != heapMode ||
		c.heapClasses == "" || c.heapGoRoot == "" || c.stdlibCallAudit != nil ||
		c.byteReaderCapability || !c.literalNumericProfile() {
		return nil
	}
	return c.planBorrowedProcessIO(bindings, readyOther)
}

func (c *Compiler) commitPreparedBorrowedProcessIO(p *borrowedProcessIOPlan) {
	c.borrowedProcessIO = p
	c.usesReaderIO = true
	c.usesWriterIO = c.usesWriterIO || p.hasOutput
}

// Recheck the exact physical typed field census before forming the native
// plan. The owner of argv/other roles supplies its own prepared proof.
func (c *Compiler) planBorrowedProcessIO(bindings []*borrowedProcessBindingPlan, readyOther map[*ast.SelectorExpr]processOSRole) *borrowedProcessIOPlan {
	if len(bindings) == 0 {
		return nil
	}
	p := &borrowedProcessIOPlan{
		imports: make(map[*ast.ImportSpec]bool),
		fields:  make(map[*ast.SelectorExpr]borrowedProcessFieldUse),
	}
	validatedOther := make(map[*ast.SelectorExpr]bool)
	for _, group := range bindings {
		if group == nil || group.binding == nil || group.binding.binding == nil ||
			group.binding.spec == nil || len(group.fields) == 0 || p.imports[group.binding.spec] {
			return nil
		}
		b := group.binding
		owner := b.binding.Pkg()
		if owner == nil {
			return nil
		}
		pkg := c.pkgs[owner.Path()]
		if pkg == nil || pkg.Type != owner || pkg.Info == nil {
			return nil
		}
		var file *ast.File
		for _, candidate := range pkg.Files {
			if slices.Contains(candidate.Imports, b.spec) {
				if file != nil {
					return nil
				}
				file = candidate
			}
		}
		if file == nil || testImportObject(pkg, b.spec) != b.binding {
			return nil
		}
		claims := make([]processOSClaim, 0, len(b.sites))
		for site, role := range b.sites {
			claims = append(claims, processOSClaim{selector: site, role: role})
			if group.fields[site].value != nil {
				continue
			}
			if readyOther[site] != role || validatedOther[site] {
				return nil
			}
			validatedOther[site] = true
		}
		if c.sealProcessOSBinding(pkg, file, b.spec, claims) == nil {
			return nil
		}
		actual := borrowedProcessFieldUses(pkg, file)
		p.imports[b.spec] = true
		for site, field := range group.fields {
			if field.value == nil || actual[site] != field ||
				field.qualifier != b.binding || p.fields[site].value != nil {
				return nil
			}
			p.fields[site] = field
			switch field.role {
			case borrowedProcessStdin:
				if b.sites[site] != processOSStdin {
					return nil
				}
			case borrowedProcessStdout:
				if b.sites[site] != processOSStdout {
					return nil
				}
				p.hasOutput = true
			case borrowedProcessStderr:
				if b.sites[site] != processOSStderr {
					return nil
				}
				p.hasOutput = true
			default:
				return nil
			}
		}
	}
	if len(validatedOther) != len(readyOther) {
		return nil
	}
	if p.hasOutput {
		known := make(map[*ast.Ident]bool)
		hasStdout := false
		for sel, field := range p.fields {
			if field.role == borrowedProcessStdout || field.role == borrowedProcessStderr {
				known[sel.Sel] = true
				hasStdout = hasStdout || field.role == borrowedProcessStdout
			}
		}
		p.console = c.planBorrowedProcessConsole(known, hasStdout)
		if p.console == nil {
			return nil
		}
	}
	return p
}

func (c *Compiler) borrowedProcessImport(im *ast.ImportSpec) bool {
	return c.borrowedProcessIO != nil && c.borrowedProcessIO.imports[im]
}

func (c *Compiler) usesBorrowedProcessOutput() bool {
	return c.borrowedProcessIO != nil && c.borrowedProcessIO.hasOutput
}

func (e Emitter) borrowedProcessIOExpr(x ast.Expr, want types.Type) string {
	p := e.c.borrowedProcessIO
	if p == nil || !e.production() || e.genericName != "" {
		return ""
	}
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	known := p.fields[s]
	if known.value == nil {
		return ""
	}
	if want == nil || known.owner.Obj().Pkg() != e.p.Type || !types.Identical(known.field.Type(), want) {
		e.reject(x, "borrowed standard stream requires its proved exact I/O field target")
	}
	switch known.role {
	case borrowedProcessStdin:
		return "crate::go_live_input_file::numbered_stdin()"
	case borrowedProcessStdout:
		return "crate::go_io::Writer::from_borrowed_output(crate::go_borrowed_process_output::stdout())"
	case borrowedProcessStderr:
		return "crate::go_io::Writer::from_borrowed_output(crate::go_borrowed_process_output::stderr())"
	}
	return ""
}

func (c *Compiler) borrowedProcessFileSource() []byte {
	file := jsonV1LiveInputFile
	if c.processInput != nil && len(c.processInput.readFileText) != 0 {
		file = append(append([]byte(nil), file...), processReadFileTextRuntime...)
	}
	if !c.usesBorrowedProcessOutput() {
		return file
	}
	source := replaceJSONV1Live(string(file),
		"pub(crate) enum Cause {\n    Closed,",
		"pub(crate) enum Cause {\n    Closed,\n    UnexpectedEof,")
	source = replaceJSONV1Live(source,
		"    pub(super) fn wait_readable(fd: BorrowedFd<'_>) -> io::Result<()> {\n        const POLLIN: c_short = 0x001;",
		"    pub(super) fn wait_readable(fd: BorrowedFd<'_>) -> io::Result<()> { wait_fd(fd, 0x001) }\n\n    pub(super) fn wait_writable(fd: BorrowedFd<'_>) -> io::Result<()> { wait_fd(fd, 0x004) }\n\n    fn wait_fd(fd: BorrowedFd<'_>, requested: c_short) -> io::Result<()> {")
	source = replaceJSONV1Live(source, "events: POLLIN, revents: 0", "events: requested, revents: 0")
	source = replaceJSONV1Live(source, "(POLLIN | POLLHUP | POLLERR)", "(requested | POLLHUP | POLLERR)")
	source += "\npub(crate) fn wait_borrowed_output_write(fd: std::os::fd::BorrowedFd<'_>) -> io::Result<()> {\n    inherited_ready::wait_writable(fd)\n}\n"
	return []byte(source)
}

func (c *Compiler) emitBorrowedProcessModule(top *strings.Builder) {
	if c.borrowedProcessIO == nil {
		return
	}
	if _, present := c.files["src/go_live_input_file.rs"]; !present {
		top.WriteString("mod go_live_input_file;\n")
		c.files["src/go_live_input_file.rs"] = c.borrowedProcessFileSource()
	}
	if c.usesBorrowedProcessOutput() {
		top.WriteString("mod go_borrowed_process_output;\n")
		c.files["src/go_borrowed_process_output.rs"] = []byte(withStdoutSigpipe(string(borrowedProcessOutputRuntime)))
	}
}

func (c *Compiler) processOutputWriterSource(source string) string {
	if !c.usesBorrowedProcessOutput() {
		return source
	}
	source = replaceJSONV1Live(source,
		"pub struct Writer(Option<Rc<dyn Fn(Slice<u8>) -> WriteResult>>);",
		"pub struct Writer(Option<Rc<dyn Fn(Slice<u8>) -> WriteResult>>, Option<crate::go_borrowed_process_output::OutputFile>);")
	source = replaceJSONV1Live(source,
		"    pub fn from_fn(f: impl Fn(Slice<u8>) -> WriteResult + 'static) -> Self {\n        Self(Some(Rc::new(f)))",
		"    pub fn from_fn(f: impl Fn(Slice<u8>) -> WriteResult + 'static) -> Self {\n        Self(Some(Rc::new(f)), None)")
	return source + borrowedOutputWriterBridge
}

const borrowedOutputWriterBridge = `
impl Writer {
    pub(crate) fn from_borrowed_output(file: crate::go_borrowed_process_output::OutputFile) -> Self {
        let live = file.clone();
        Self(Some(Rc::new(move |bytes| live.write_go(bytes))), Some(file))
    }

    pub(crate) fn checked_borrowed_output(&self) -> Option<crate::go_borrowed_process_output::OutputFile> {
        self.1.clone()
    }
}
`

func (c *Compiler) borrowedProcessStatusSource() string {
	source := string(jsonV1LiveInputStatus)
	if c.usesBorrowedProcessOutput() {
		const flag = "            Cause::Closed => text.extend_from_slice(b\"file already closed\"),"
		source = replaceJSONV1Live(source, flag, flag+"\n            Cause::UnexpectedEof => text.extend_from_slice(b\"unexpected EOF\"),")
	}
	return source
}

func (c *Compiler) borrowedProcessPathErrorRuntime(rt string) string {
	rt = replaceJSONV1Live(rt, "    Text(Rc<Str>),\n",
		"    Text(Rc<Str>),\n    OsPath(OsPath),\n")
	rt = replaceJSONV1Live(rt, "            Self::Text(s) => s.as_ref().clone(),",
		"            Self::Text(s) => s.as_ref().clone(),\n            Self::OsPath(e) => e.display(),")
	rt = replaceJSONV1Live(rt, "pub fn int_payload(&self) -> Option<(&'static str, i64)> {\n        match self {",
		"pub fn int_payload(&self) -> Option<(&'static str, i64)> {\n        match self {\n            Self::OsPath(_) => None,")
	rt = replaceJSONV1Live(rt, "            (Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),",
		"            (Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),\n            (Self::OsPath(l), Self::OsPath(r)) => l.same(r),")
	key := "pub(crate) fn new_json_syntax("
	path, _, found := strings.Cut(c.borrowedProcessStatusSource(), key)
	if !found {
		fail("stdlib-profile", "wrong borrowed process status boundary")
	}
	return rt + exactLiveFileErrnoTable(c.heapGoRoot) + path
}
