package compiler

import (
	"go/ast"
	"strings"
	"testing"
)

const checkedCoreRegexpFmtControl = `package ordinary
import (text "fmt"; rx "regexp")
func compile(pattern, flags string) (*rx.Regexp, error) {
	if flags == "not supported" {
		return nil, text.Errorf("unknown flag %q", flags)
	}
	out, err := rx.Compile(pattern)
	if err != nil {
		return nil, text.Errorf("regexp %% %q: %s", pattern, err)
	}
	return out, nil
}
func fake(pattern string) (*rx.Regexp, error) { return nil, nil }
`

func TestCoreRegexpFmtProspectRequiresEveryOriginalTypedOperand(t *testing.T) {
	for _, row:=range []struct{ before,after string }{
		{"",""},
		{"err != nil","err == nil"},
		{"regexp %% %q: %s","regexp %% %q: %w"},
		{"rx.Compile(pattern)", "fake(pattern)"},
		{"if err != nil {", "if err != nil { _ = err.Error();"},
		{"return out, nil", "text.Println(flags); return out, nil"},
		{"unknown flag %q","unknown flag %v"},
	}{
		src:=checkedCoreRegexpFmtControl
		if row.before!="" { src=strings.Replace(src,row.before,row.after,1) }
		p:=startupStrconvTestPackage(t,src)
		f:=p.Files[0]
		var fmtSpec *ast.ImportSpec
		for _, im:=range f.Imports {
			if b:=checkedInitImport(p,im); b!=nil && b.Imported().Path()=="fmt" {
				fmtSpec=im
			}
		}
		if fmtSpec==nil { t.Fatal("missing exact physical fmt") }
		c:=&Compiler{standardFmtErrors:true}
		q:=c.checkStartupRegexpErrorfBinding(p,f,fmtSpec)
		if (q!=nil)!=(row.before=="") { t.Fatalf("wrong diagnostic-only admission: %q %#v",row.after,q) }
		if q!=nil {
			if len(q.pairs)!=1 { t.Fatal("quoted string sibling gained a different role") }
			for _,site:=range q.pairs {
				if site.leading!="regexp % " || site.middle!=": " || site.trailing!="" ||
					!c.checkedRegexpCompileProducer(p,site.producer) {
					t.Fatalf("format order or exact error origin changed: %#v",site)
				}
			}
		}
	}
}
