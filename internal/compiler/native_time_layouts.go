package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
	"time"
)

const epochParsedMinSecond int64 = -62167219200 // 0000-01-01T00:00:00Z
const epochNumericLayout = "%d-%02d-%02dT%02d:%02d:%02d-00:00\n"

func epochText(v string, facet epochFacet) epochValue {
	return epochValue{code: "{ let _g_epoch_bytes: &[u8] = " + rustByteLiteral(v) + "; _g_epoch_bytes.to_vec() }", facet: facet}
}

func (l *epochLowerer) literalEpochText(x ast.Expr) (string, bool) {
	tv := l.p.Info.Types[x]
	if tv.Value != nil && tv.Value.Kind() == constant.String && types.Identical(types.Default(tv.Type), types.Typ[types.String]) {
		s := constant.StringVal(tv.Value)
		return s, len(s) <= 1024
	}
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		obj, _ := l.p.Info.Uses[id].(*types.Var)
		if v := l.locals[obj]; v.literalText != nil {
			return *v.literalText, true
		}
	}
	return "", false
}

func (l *epochLowerer) formatEpochCall(call *ast.CallExpr) (epochValue, bool) {
	var no epochValue
	if len(call.Args) != 1 {
		return no, false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	m := l.p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 || !types.Identical(m.Recv(), l.timeType) {
		return no, false
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil || f.Pkg() != l.stock || f.Name() != "Format" {
		return no, false
	}
	s := f.Type().(*types.Signature)
	str := types.Typ[types.String]
	if s.Recv() == nil || !types.Identical(s.Recv().Type(), l.timeType) || s.Variadic() ||
		s.Params().Len() != 1 || !types.Identical(s.Params().At(0).Type(), str) ||
		s.Results().Len() != 1 || !types.Identical(s.Results().At(0).Type(), str) {
		return no, false
	}
	layout, ok := l.literalEpochText(call.Args[0])
	if !ok {
		return no, false
	}
	method := map[string]string{
		time.RFC3339:                       "layout_rfc3339",
		"3:04PM":                           "layout_clock",
		"Mon Jan _2 15:04:05 2006":         "layout_calendar",
		"2006-01-02T15:04:05.999999-07:00": "layout_frac_utc",
	}[layout]
	if method == "" {
		return no, false
	}
	host, ok := l.value(sel.X)
	if !ok || !host.stamp {
		return no, false
	}
	l.hasLayouts = true
	if !host.utcStamp {
		l.localDisplay = true
	}
	return epochValue{code: "(" + host.code + ")." + method + "().into_bytes()", facet: epochString}, true
}

func (l *epochLowerer) parseEpochPair(x ast.Expr) ([2]epochValue, bool) {
	var result [2]epochValue
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return result, false
	}
	obj, name := exactFlagQualified(l.p, call.Fun, "time")
	f, _ := obj.(*types.Func)
	if name != "Parse" || f == nil || f.Pkg() != l.stock {
		return result, false
	}
	s := f.Type().(*types.Signature)
	str, errorType := types.Typ[types.String], types.Universe.Lookup("error").Type()
	if s.Recv() != nil || s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 2 ||
		!types.Identical(s.Params().At(0).Type(), str) || !types.Identical(s.Params().At(1).Type(), str) ||
		!types.Identical(s.Results().At(0).Type(), l.timeType) || !types.Identical(s.Results().At(1).Type(), errorType) {
		return result, false
	}
	layout, a := l.literalEpochText(call.Args[0])
	input, b := l.literalEpochText(call.Args[1])
	if !a || !b {
		return result, false
	}
	switch layout {
	case time.RFC3339, "3 04 PM", "Mon Jan _2 15:04:05 2006", "3:04PM", "2006-01-02T15:04:05.999999-07:00":
	default:
		return result, false
	}
	// Only literal/proved immutable literal aliases enter pinned Go's
	// pure parser. Passing UTC explicitly avoids the compiler process's
	// Local setting while matching source time.Parse under TZ=UTC.
	t, err := time.ParseInLocation(layout, input, time.UTC)
	name, offset := t.Zone()
	sec := t.Unix()
	if name != "UTC" || offset != 0 || sec < epochParsedMinSecond || sec > epochMaxSecond {
		return result, false
	}
	text := "<nil>"
	if err != nil {
		p, ok := err.(*time.ParseError)
		if !ok {
			return result, false
		}
		text = p.Error()
	}
	ctor := "from_parse_utc"
	utc := true
	if l.ambientProfile && err == nil {
		switch layout {
		case time.RFC3339:
			if strings.HasSuffix(input, "+00:00") || strings.HasSuffix(input, "-00:00") {
				// Only the zero-offset numeric RFC3339 case needs a
				// bounded runtime Local-offset match. A Z marker stays
				// explicitly UTC. Do not expand the numeric offset or
				// local lookup domain to general Parse.
				if sec < -31_536_000 || sec > 2_145_916_799 {
					return result, false
				}
				ctor, utc, l.localDisplay = "from_parse_numeric_zero", false, true
			} else if !strings.HasSuffix(input, "Z") {
				return result, false
			}
		case "2006-01-02T15:04:05.999999-07:00":
			// A second numeric-zone grammar is not admitted by this
			// profile just because the UTC reference could parse it.
			return result, false
		}
	}
	result[0] = epochValue{
		code:  fmt.Sprintf("crate::go_utc_epoch::Stamp::%s(%di64, %di64)", ctor, sec, t.Nanosecond()),
		stamp: true, utcStamp: utc, lo: sec, hi: sec,
	}
	result[1] = epochText(text, epochParseError)
	l.hasStamp, l.hasLayouts = true, true
	return result, true
}

func (l *epochLowerer) printEpochFields(e Emitter, call *ast.CallExpr, out *strings.Builder) bool {
	f := e.c.standardImportedFunc(l.p, call)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Printf" || f.Pkg().Scope().Lookup("Printf") != f ||
		len(call.Args) != 7 || call.Ellipsis.IsValid() {
		return false
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || !s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 2 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(s.Params().At(1).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) ||
		!types.Identical(s.Results().At(1).Type(), types.Universe.Lookup("error").Type()) {
		return false
	}
	format, ok := l.literalEpochText(call.Args[0])
	if !ok || format != epochNumericLayout {
		return false
	}
	var body strings.Builder
	body.WriteString("{\n")
	was := l.inAmbientNumericFields
	l.inAmbientNumericFields = true
	defer func() { l.inAmbientNumericFields = was }()
	for i, arg := range call.Args[1:] {
		v, ok := l.value(arg)
		t := types.Default(l.p.Info.TypeOf(arg))
		if !ok || v.stamp || v.facet != epochInteger && v.facet != epochMonth ||
			!types.Identical(t, types.Typ[types.Int]) && !types.Identical(t, types.Typ[types.Int64]) && !types.Identical(t, l.timeNamed("Month")) {
			return false
		}
		fmt.Fprintf(&body, "let f%d = %s;\n", i, v.code)
	}
	body.WriteString("crate::go_utc_epoch::layout_line(format!(\"{f0}-{f1:02}-{f2:02}T{f3:02}:{f4:02}:{f5:02}-00:00\").as_bytes());\n}\n")
	l.hasLayouts = true
	out.WriteString(body.String())
	return true
}

const nativeTimeLayoutsRuntime = `
impl Stamp {
    pub(crate) fn from_parse_utc(sec: i64, nsec: i64) -> Self {
        // Go Parse without a year returns year 0000. The general
        // constructors and Add retain their original 0001..9999 proof.
        assert!((-62_167_219_200..=253_402_300_799).contains(&sec));
        assert!((0..1_000_000_000).contains(&nsec));
        Self { ns: i128::from(sec) * B + i128::from(nsec), monotonic: None }
    }

    fn layout_parts(self) -> (i64, i64, i64, i64, i64, i64) {
        let secs = self.unix();
        let (y, m, d) = civil(secs.div_euclid(86_400));
        let t = secs.rem_euclid(86_400);
        (y, m, d, t / 3600, t / 60 % 60, t % 60)
    }

    pub(crate) fn layout_rfc3339(self) -> String {
        let (y, m, d, hh, mm, ss) = self.layout_parts();
        format!("{y:04}-{m:02}-{d:02}T{hh:02}:{mm:02}:{ss:02}Z")
    }

    pub(crate) fn layout_clock(self) -> String {
        let (_, _, _, hh, mm, _) = self.layout_parts();
        let shown = match hh % 12 { 0 => 12, n => n };
        let ampm = if hh < 12 {"AM"} else {"PM"};
        format!("{shown}:{mm:02}{ampm}")
    }

    pub(crate) fn layout_calendar(self) -> String {
        let (y, m, d, hh, mm, ss) = self.layout_parts();
        let months = ["Jan","Feb","Mar","Apr","May","Jun","Jul","Aug","Sep","Oct","Nov","Dec"];
        let weekdays = ["Sun","Mon","Tue","Wed","Thu","Fri","Sat"];
        let wk = weekdays[(self.unix().div_euclid(86_400) + 4).rem_euclid(7) as usize];
        let mon = months[(m - 1) as usize];
        format!("{wk} {mon} {d:2} {hh:02}:{mm:02}:{ss:02} {y:04}")
    }

    pub(crate) fn layout_frac_utc(self) -> String {
        let (y, m, d, hh, mm, ss) = self.layout_parts();
        // Layout .999999 truncates to six digits then strips trailing
        // zeros, including the decimal point when all six are zero.
        let us = self.ns.rem_euclid(B) / 1000;
        let mut s = format!("{y:04}-{m:02}-{d:02}T{hh:02}:{mm:02}:{ss:02}");
        if us != 0 {
            let frac = format!("{us:06}");
            s.push('.');
            s.push_str(frac.trim_end_matches('0'));
        }
        s.push_str("+00:00");
        s
    }
}

pub(crate) fn layout_line(bytes: &[u8]) {
    use std::io::Write as _;
    let mut out = std::io::stdout().lock();
    let _ = out.write_all(bytes);
    let _ = out.write_all(b"\n");
}
`

// Specialize only the native ambient variant. The independent UTC
// library is embedded byte-for-byte as before.
func ambientTimeLayoutsRuntime(layouts string) string {
	layouts = replaceAmbientRuntimeOnce(layouts,
		"Self { ns: i128::from(sec) * B + i128::from(nsec), monotonic: None }",
		"Self { ns: i128::from(sec) * B + i128::from(nsec), monotonic: None, local: false, unnamed_zero: false }")
	layouts = replaceAmbientRuntimeOnce(layouts, "let secs = self.unix();", "let secs = self.layout_wall_seconds();")
	layouts = replaceAmbientRuntimeOnce(layouts, "self.unix().div_euclid(86_400)", "self.layout_wall_seconds().div_euclid(86_400)")
	layouts = replaceAmbientRuntimeOnce(layouts, `format!("{y:04}-{m:02}-{d:02}T{hh:02}:{mm:02}:{ss:02}Z")`, `let suffix = if self.layout_offset() == 0 { "Z".to_owned() } else { self.layout_numeric_offset() };
        format!("{y:04}-{m:02}-{d:02}T{hh:02}:{mm:02}:{ss:02}{suffix}")`)
	layouts = replaceAmbientRuntimeOnce(layouts, `s.push_str("+00:00");`,
		`s.push_str(&self.layout_numeric_offset());`)
	return layouts + `
impl Stamp {
    pub(crate) fn from_parse_numeric_zero(sec: i64, nsec: i64) -> Self {
        let local = ambient_epoch_zone(sec).0 == 0;
        Self { local, unnamed_zero: !local, ..Self::from_parse_utc(sec, nsec) }
    }

    fn layout_offset(self) -> i64 {
        if self.local { ambient_epoch_zone(self.unix()).0 } else { 0 }
    }
    fn layout_wall_seconds(self) -> i64 { self.unix() + self.layout_offset() }

    fn layout_numeric_offset(self) -> String {
        let mins = self.layout_offset() / 60;
        let sign = if mins < 0 { '-' } else { '+' };
        let m = mins.abs();
        format!("{sign}{:02}:{:02}", m / 60, m % 60)
    }

    pub(crate) fn layout_local_year(self) -> i64 { self.layout_parts().0 }
    pub(crate) fn layout_local_month(self) -> i64 { self.layout_parts().1 }
    pub(crate) fn layout_local_day(self) -> i64 { self.layout_parts().2 }
    pub(crate) fn layout_local_hour(self) -> i64 { self.layout_parts().3 }
    pub(crate) fn layout_local_minute(self) -> i64 { self.layout_parts().4 }
    pub(crate) fn layout_local_second(self) -> i64 { self.layout_parts().5 }
}
`
}
