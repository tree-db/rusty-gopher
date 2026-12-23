package compiler

import (
	"go/ast"
	"go/build/constraint"
	"path/filepath"
	"regexp"
	"strings"
)

// A bounded, ordinary diagnostic line position. It is never a path to
// read, a source selection rule or a generated output filename.
var closedInitDiagnosticLine = regexp.MustCompile(`^//line [A-Za-z0-9_][A-Za-z0-9_.-]*:[1-9][0-9]{0,8}(:[1-9][0-9]{0,8})?$`)

func (c *Compiler) explicitInitSelectedFile(p *Package, at int, file *ast.File) bool {
	if p == nil || file == nil || at < 0 || at >= len(p.GoFiles) || c.fs == nil ||
		p.State != 2 || p.Type == nil || p.ForTest != "" || c.entryFile != nil ||
		p.Goroot || p.Standard || p.Module == nil || !p.Module.Main || p.Module.Dir != c.root ||
		c.pkgs[p.ImportPath] != p || !filepath.IsAbs(p.Dir) {
		return false
	}
	physical := c.fs.File(file.Package)
	name := p.GoFiles[at]
	return physical != nil && name != "" && name == filepath.Base(name) && strings.HasSuffix(name, ".go") &&
		!strings.HasSuffix(name, "_test.go") && physical.Name() == filepath.Join(p.Dir, name) &&
		in(c.root, physical.Name())
}

// go list already selected this physical module file. We may ignore only
// build-time processing which cannot alter the admitted runtime. In
// particular, generating source, adding a new build root, linkname and
// embed are never enabled by this rule.
func (c *Compiler) checkExplicitInitComments(p *Package, at int, file *ast.File) bool {
	var selected, build bool
	for _, group := range file.Comments {
		for _, cm := range group.List {
			text := cm.Text
			if !strings.HasPrefix(text, "//go:") && !strings.HasPrefix(text, "//line ") &&
				!strings.HasPrefix(text, "/*line ") {
				continue
			}
			if !selected {
				if !c.explicitInitSelectedFile(p, at, file) {
					return false
				}
				selected = true
			}
			// A line directive can change adjusted filenames and columns.
			// Check placement only against the actual lexical source file.
			pos := c.fs.PositionFor(cm.Pos(), false)
			if pos.Column != 1 || pos.Filename != filepath.Join(p.Dir, p.GoFiles[at]) {
				return false
			}
			switch {
			case strings.HasPrefix(text, "//go:generate ") || strings.HasPrefix(text, "//go:generate\t"):
				// go build does not run this directive. Neither does the
				// translator; its command is not interpreted or read.
				continue
			case strings.HasPrefix(text, "//go:build ") || strings.HasPrefix(text, "//go:build\t"):
				// Let the actual Go loader choose. A nonempty GoVersion
				// can change file-specific language semantics: fail closed.
				if build || cm.Pos() >= file.Package || file.GoVersion != "" {
					return false
				}
				if _, err := constraint.Parse(text); err != nil {
					return false
				}
				build = true
			case closedInitDiagnosticLine.MatchString(text):
				continue
			default:
				return false
			}
		}
	}
	return true
}
