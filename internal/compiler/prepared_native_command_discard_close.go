package compiler

import "go/ast"

// This close route is narrower than Reader or Closer. At these particular
// physical checks a nonnil view can only be the unique inherited *os.File
// lease or a successful original read-only Open. An unrelated in-memory
// Reader origin must not be taken as a nominal Closer.
type preparedNativeCommandCloses struct {
	files *preparedNativeCommandFiles
	sites map[*ast.IfStmt]*nativeInputFileCloseSite
}

func prepareNativeCommandDiscardCloses(files *preparedNativeCommandFiles) *preparedNativeCommandCloses {
	if files == nil || files.argv == nil || files.pkg == nil || files.origins == nil || files.binding == nil ||
		files.binding.open == nil || len(files.binding.closes) == 0 || len(files.origins.seed) == 0 {
		return nil
	}
	for _, seed := range files.origins.seed {
		if seed != 0 && seed != inputInheritedLease {
			return nil
		}
	}
	q := &preparedNativeCommandCloses{files: files, sites: make(map[*ast.IfStmt]*nativeInputFileCloseSite)}
	for st, site := range files.binding.closes {
		if site == nil || site.statement != st || site.assertion == nil || site.call == nil ||
			site.file != files.origins.file || site.stdin != files.origins.stdin ||
			nativeInputReaderField(files.pkg, site.assertion.X, site.owner) != site.file {
			return nil
		}
		q.sites[st] = site
	}
	return q
}

// Called only for an installed whole-command file role, after the holder
// and actual borrowed Reader lease have been certified together. The
// assertion and comparison do not escape; both original field reads are
// passive reads of the same stable receiver with no intervening effects.
func (e Emitter) preparedNativeCommandDiscardClose(q *preparedNativeCommandCloses, st *ast.IfStmt) string {
	if q == nil || q.files == nil || e.p != q.files.pkg || e.c == nil || e.c.borrowedProcessIO == nil ||
		e.c.processInput != q.files.argv.input || !e.production() || e.genericName != "" {
		return ""
	}
	site := q.sites[st]
	if site == nil {
		return ""
	}
	arm, _ := ast.Unparen(st.Cond).(*ast.BinaryExpr)
	if arm == nil {
		e.reject(st, "checked native file close has lost its original identity guard")
	}
	inherited, _ := ast.Unparen(arm.Y).(*ast.BinaryExpr)
	if inherited == nil || nativeInputReaderField(e.p, inherited.Y, site.owner) != site.stdin {
		e.reject(st, "checked native file close has lost its inherited Reader slot")
	}
	file := e.eval(site.assertion.X, site.file.Type())
	stdin := e.eval(inherited.Y, site.stdin.Type())
	return "{ let _g_open_reader = " + file + "; " +
		"if let Some(_g_open_file) = _g_open_reader.checked_os_file() { " +
		"let _g_lease = (" + stdin + ").checked_os_file(); " +
		"let _ = _g_open_file.close_after_proved_discard(_g_lease.as_ref()); } }\n"
}
