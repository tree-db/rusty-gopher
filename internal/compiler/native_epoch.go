package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const nativeEpochFeature = "closed UTC epoch clock"
const epochMinSecond int64 = -62135596800
const epochMaxSecond int64 = 253402300799

type nativeEpochPlan struct {
	main                    *ast.FuncDecl
	body                    string
	imports                 map[*ast.ImportSpec]bool
	timeValues, timeLayouts bool
	ambient                 bool
}

type epochValue struct {
	code                     string
	stamp, mayMono, utcStamp bool
	facet                    epochFacet
	literalText              *string
	lo, hi                   int64 // whole seconds for stamps, exact conservative values for integers
}

type epochLowerer struct {
	p                                                 *Package
	stock                                             *types.Package
	timeType                                          types.Type
	locals                                            map[*types.Var]epochValue
	hasClock, hasStamp, hasTimeOps                    bool
	needsDuration, needsFloat, hasLayouts             bool
	ambientProfile, localDisplay, uncheckedLocalCivil bool
	inAmbientNumericFields                            bool
}

func epochFloor(v, unit int64) int64 {
	q := v / unit
	if v%unit < 0 {
		q--
	}
	return q
}

func (l *epochLowerer) value(x ast.Expr) (epochValue, bool) {
	info := l.p.Info
	tv := info.Types[x]
	if tv.Value != nil && tv.Value.Kind() == constant.String {
		if text, ok := l.literalEpochText(x); ok {
			v := epochText(text, epochString)
			v.literalText = &text
			return v, true
		}
	}
	x = ast.Unparen(x)
	if tv.Value != nil && tv.Value.Kind() == constant.Bool && types.Identical(types.Default(tv.Type), types.Typ[types.Bool]) {
		return epochValue{code: tv.Value.String(), facet: epochBool}, true
	}
	isDuration := tv.Type != nil && types.Identical(tv.Type, l.timeNamed("Duration"))
	if tv.Value != nil && tv.Value.Kind() == constant.Int &&
		(isDuration || types.Identical(tv.Type, types.Typ[types.Int64]) || types.Identical(tv.Type, types.Typ[types.Int]) ||
			types.Identical(tv.Type, types.Typ[types.UntypedInt])) {
		v, ok := constant.Int64Val(tv.Value)
		if ok {
			// i64::MIN cannot be spelled as a positive i64 literal plus unary minus.
			text := fmt.Sprintf("%di64", v)
			if v == math.MinInt64 {
				text = "i64::MIN"
			}
			r := epochValue{code: text, lo: v, hi: v}
			if isDuration {
				r.facet = epochDuration
			}
			return r, true
		}
	}
	if id, ok := x.(*ast.Ident); ok {
		v, _ := info.Uses[id].(*types.Var)
		bound, ok := l.locals[v]
		if ok && (bound.facet == epochString || bound.facet == epochParseError) {
			bound.code += ".clone()" // Go strings copy their immutable value, not Rust Vec ownership.
		}
		return bound, ok
	}
	if unary, ok := x.(*ast.UnaryExpr); ok {
		return l.durationNegation(unary)
	}
	call, _ := x.(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() {
		return epochValue{}, false
	}
	if v, ok := l.formatEpochCall(call); ok {
		return v, true
	}
	if v, ok := l.extendedTimeValue(call); ok {
		return v, true
	}
	if obj, name := exactFlagQualified(l.p, call.Fun, "time"); obj != nil {
		f, _ := obj.(*types.Func)
		switch name {
		case "Now", "Unix", "UnixMilli", "UnixMicro":
		default:
			return epochValue{}, false
		}
		if f == nil || f.Pkg() != l.stock || !types.Identical(tv.Type, l.timeType) {
			return epochValue{}, false
		}
		sig := f.Type().(*types.Signature)
		want := map[string]int{"Now": 0, "Unix": 2, "UnixMilli": 1, "UnixMicro": 1}[name]
		if sig.Recv() != nil || sig.Variadic() || len(call.Args) != want || sig.Params().Len() != want ||
			sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), l.timeType) {
			return epochValue{}, false
		}
		var args []epochValue
		for i, x := range call.Args {
			v, ok := l.value(x)
			if !ok || v.stamp || v.facet != epochInteger || !types.Identical(sig.Params().At(i).Type(), types.Typ[types.Int64]) {
				return epochValue{}, false
			}
			args = append(args, v)
		}
		r := epochValue{stamp: true, lo: epochMinSecond, hi: epochMaxSecond}
		switch name {
		case "Now":
			l.hasClock, r.mayMono = true, true
			r.code = "crate::go_utc_epoch::Stamp::now(&_g_epoch_boot)"
		case "Unix":
			base, ns := args[0], args[1]
			lo, hi := epochFloor(ns.lo, 1e9), epochFloor(ns.hi, 1e9)
			// Bounds are small even when ns spans all of int64. Check before
			// addition, so malformed constants cannot wrap the proof.
			if base.lo < epochMinSecond-lo || base.hi > epochMaxSecond-hi {
				return epochValue{}, false
			}
			r.lo, r.hi = base.lo+lo, base.hi+hi
			r.code = "crate::go_utc_epoch::Stamp::from_unix(" + base.code + ", " + ns.code + ")"
		case "UnixMilli", "UnixMicro":
			arg := args[0]
			var divisor int64 = 1000
			if name == "UnixMicro" {
				divisor = 1e6
			}
			r.lo, r.hi = epochFloor(arg.lo, divisor), epochFloor(arg.hi, divisor)
			if r.lo < epochMinSecond || r.hi > epochMaxSecond {
				return epochValue{}, false
			}
			r.code = fmt.Sprintf("crate::go_utc_epoch::Stamp::from_split(%s, %di64)", arg.code, divisor)
		}
		l.hasStamp = true
		return r, true
	}

	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	m := info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 ||
		len(call.Args) != 0 || !types.Identical(m.Recv(), l.timeType) {
		return epochValue{}, false
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil || f.Pkg() != l.stock {
		return epochValue{}, false
	}
	switch f.Name() {
	case "Unix", "UnixMilli", "UnixMicro", "UnixNano":
	default:
		return epochValue{}, false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), l.timeType) || sig.Variadic() ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int64]) {
		return epochValue{}, false
	}
	host, ok := l.value(sel.X)
	if !ok || !host.stamp {
		return epochValue{}, false
	}
	method := map[string]string{"Unix": "unix", "UnixMilli": "unix_milli", "UnixMicro": "unix_micro", "UnixNano": "unix_nano"}[f.Name()]
	r := epochValue{code: "(" + host.code + ")." + method + "()", lo: host.lo, hi: host.hi}
	switch f.Name() {
	case "UnixMilli":
		r.lo, r.hi = host.lo*1000, host.hi*1000+999
	case "UnixMicro":
		r.lo, r.hi = host.lo*1e6, host.hi*1e6+999999
	case "UnixNano":
		// Go documents overflow as undefined. The pinned implementation
		// uses signed wrapping; the meaningful value is the i64 domain.
		r.lo, r.hi = math.MinInt64, math.MaxInt64
	}
	return r, true
}

func (c *Compiler) collectNativeEpoch() {
	if len(c.pkgs) != 1 || c.pkgs["time"] != nil || c.pkgs["fmt"] != nil || !c.stockWorkerTime || !c.standardFmtErrors {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		file := p.Files[0]
		physical := c.fs.File(file.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			return
		}
		for _, group := range file.Comments {
			for _, x := range group.List {
				if strings.HasPrefix(x.Text, "//go:") {
					return
				}
			}
		}
		l := &epochLowerer{p: p, locals: map[*types.Var]epochValue{}, ambientProfile: !c.utcClock}
		plan := &nativeEpochPlan{imports: map[*ast.ImportSpec]bool{}}
		for _, d := range file.Decls {
			switch n := d.(type) {
			case *ast.GenDecl:
				if n.Tok != token.IMPORT {
					return
				}
				for _, item := range n.Specs {
					im := item.(*ast.ImportSpec)
					b := testImportObject(p, im)
					if b == nil || b.Name() == "_" || b.Name() == "." {
						return
					}
					switch b.Imported().Path() {
					case "fmt":
					case "time":
						l.stock = b.Imported()
					default:
						return
					}
					plan.imports[im] = true
				}
			case *ast.FuncDecl:
				if plan.main != nil || n.Name.Name != "main" || n.Recv != nil || n.Body == nil || n.Type.TypeParams != nil {
					return
				}
				plan.main = n
			default:
				return
			}
		}
		if plan.main == nil || l.stock == nil || len(plan.main.Body.List) == 0 || len(plan.main.Body.List) > 64 {
			return
		}
		t, _ := l.stock.Scope().Lookup("Time").(*types.TypeName)
		if t == nil || t.IsAlias() {
			return
		}
		l.timeType = t.Type()
		var body strings.Builder
		bind := func(obj *types.Var, v epochValue) {
			symbol := fmt.Sprintf("_g_epoch_v%d", len(l.locals))
			fmt.Fprintf(&body, "let %s = %s;\n", symbol, v.code)
			v.code = symbol
			l.locals[obj] = v
		}
		aliases := map[*types.Var]bool{}
		for _, stmt := range plan.main.Body.List {
			switch n := stmt.(type) {
			case *ast.EmptyStmt:
			case *ast.AssignStmt:
				if n.Tok != token.DEFINE || len(n.Rhs) != 1 {
					return
				}
				if len(n.Lhs) == 2 {
					values, ok := l.parseEpochPair(n.Rhs[0])
					if !ok {
						return
					}
					for i, lhs := range n.Lhs {
						id, ok := lhs.(*ast.Ident)
						if !ok {
							return
						}
						if id.Name == "_" {
							continue
						}
						o, _ := p.Info.Defs[id].(*types.Var)
						if o == nil || i == 0 && !types.Identical(o.Type(), l.timeType) ||
							i == 1 && !types.Identical(o.Type(), types.Universe.Lookup("error").Type()) {
							return
						}
						bind(o, values[i])
					}
					continue
				}
				if len(n.Lhs) != 1 {
					return
				}
				id, _ := n.Lhs[0].(*ast.Ident)
				obj, _ := p.Info.Defs[id].(*types.Var)
				if obj == nil || id.Name == "_" {
					return
				}
				if x, _ := exactFlagQualified(p, n.Rhs[0], "fmt"); x != nil {
					fn, _ := x.(*types.Func)
					if !plainPrintlnIdentity(fn) || !types.Identical(obj.Type(), fn.Type()) {
						return
					}
					// A fresh exact function binding with zero capture; no
					// grammar path exists to reassign or escape the value.
					aliases[obj] = true
					continue
				}
				v, ok := l.value(n.Rhs[0])
				if !ok || !l.epochCanBind(obj.Type(), v) {
					return
				}
				bind(obj, v)
			case *ast.ExprStmt:
				call, _ := ast.Unparen(n.X).(*ast.CallExpr)
				if call == nil || call.Ellipsis.IsValid() {
					return
				}
				if l.printEpochFields(Emitter{c: c, p: p}, call, &body) {
					continue
				}
				if len(call.Args) != 1 {
					return
				}
				if !plainPrintlnIdentity(c.standardImportedFunc(p, call)) {
					id, _ := ast.Unparen(call.Fun).(*ast.Ident)
					obj, _ := p.Info.Uses[id].(*types.Var)
					if !aliases[obj] {
						return
					}
				}
				v, ok := l.value(call.Args[0])
				if !ok {
					return
				}
				body.WriteString(l.epochPrint(v))
			default:
				return
			}
		}
		if !l.hasStamp {
			return
		}
		plan.ambient = !c.utcClock && !l.uncheckedLocalCivil
		if !c.utcClock && !plan.ambient {
			c.bad(plan.main.Pos(), "unsupported", nativeEpochFeature+" requires explicit --utc-clock")
		}
		if c.heapProfileName != "" || c.stdlibCallAudit != nil || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", nativeEpochFeature+" requires pinned Go1.26.3 Linux amd64-v1 without another profile or stdlib audit")
		}
		head := "pub fn g_main() {\n#[cfg(not(all(target_os=\"linux\", target_arch=\"x86_64\")))]\ncompile_error!(\"closed UTC epoch requires Linux x86_64\");\n"
		if l.hasClock {
			head += "let _g_epoch_boot = std::time::Instant::now();\n"
		}
		if plan.ambient && (l.localDisplay || !l.hasTimeOps && !l.hasLayouts) {
			head += "crate::go_utc_epoch::check_ambient_profile();\n"
		}
		plan.body = head + body.String() + "}\n"
		plan.timeValues, plan.timeLayouts = l.hasTimeOps, l.hasLayouts
		if l.needsDuration {
			c.usesStockDurationText = true
		}
		if l.needsFloat {
			c.usesFloat, c.floatProduction = true, true
			c.usesGoShortestFloat, c.usesDefaultFloatPrint64 = true, true
		}
		c.stampNativeEpoch(plan.timeLayouts, plan.ambient)
		c.nativeEpoch = plan
	}
}

func (c *Compiler) stampNativeEpoch(layouts, ambient bool) {
	cmd := c.literalNumericDriver("env", "GOROOT")
	b, err := cmd.Output()
	root := strings.TrimSpace(string(b))
	if err != nil || !filepath.IsAbs(root) {
		fail("utc-clock-profile", "cannot locate the stock Go root")
	}
	sources := map[string]string{
		"time/time.go":   "e8b6ea9e6e7cb890aeed1d24ee7163a2237b6fa78ffc564efb8688dba717f02a",
		"time/format.go": "f288c56858ab25828551681778f006b591ed140fc12e60122b6a9a7e35b07eb7",
	}
	paths := []string{"time/time.go", "time/format.go"}
	if layouts {
		sources["time/format_rfc3339.go"] = "14b2a58fa295cca1a4f99467f5a5059418ed266a2298316124af97ffa014f271"
		sources["time/zoneinfo.go"] = "03bc9ba0ed7f4657121992620a83621f2ac7c5a6eb8b559d46600829e618211c"
		paths = append(paths, "time/format_rfc3339.go", "time/zoneinfo.go")
	}
	if ambient {
		sources["time/zoneinfo.go"] = "03bc9ba0ed7f4657121992620a83621f2ac7c5a6eb8b559d46600829e618211c"
		sources["time/zoneinfo_unix.go"] = "d2001a2351a080f1a47ebb3999be74f99caceb4a8f1ea6369a3c843fa0442f08"
		sources["time/zoneinfo_read.go"] = "47e6cc315fbf5ba3eea95043fe7ec5e982d14b98574e60da22ac9b4f774f254b"
		paths = append(paths, "time/zoneinfo.go", "time/zoneinfo_unix.go", "time/zoneinfo_read.go")
	}
	for _, path := range paths {
		data, err := os.ReadFile(filepath.Join(root, "src", path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != sources[path] {
			fail("utc-clock-profile", "toolchain source differs: "+path)
		}
	}
	if ambient {
		data, _ := json.MarshalIndent(struct {
			Profile string            `json:"profile"`
			Sources map[string]string `json:"go_source_sha256"`
		}{"closed Linux/glibc ambient epoch", sources}, "", "  ")
		c.files["go2rust-ambient-epoch-profile.json"] = append(data, '\n')
		return
	}
	data, _ := json.MarshalIndent(struct {
		Profile     string            `json:"profile"`
		ReferenceTZ string            `json:"reference_tz"`
		Sources     map[string]string `json:"go_source_sha256"`
	}{nativeEpochFeature, "UTC", sources}, "", "  ")
	c.files["go2rust-utc-clock-profile.json"] = append(data, '\n')
}

func (c *Compiler) emitNativeEpoch(top *strings.Builder) {
	if c.nativeEpoch != nil {
		top.WriteString("mod go_utc_epoch;\n")
		runtime := nativeEpochRuntime
		if c.nativeEpoch.ambient {
			runtime = ambientEpochRuntime(runtime, c.nativeEpoch.timeValues, c.nativeEpoch.timeLayouts)
		}
		if c.nativeEpoch.timeValues {
			values := nativeTimeValuesRuntime
			if c.nativeEpoch.ambient {
				values = ambientTimeValuesRuntime(values, c.nativeEpoch.timeLayouts)
			}
			runtime += values
		}
		if c.nativeEpoch.timeLayouts {
			layouts := nativeTimeLayoutsRuntime
			if c.nativeEpoch.ambient {
				layouts = ambientTimeLayoutsRuntime(layouts)
			}
			runtime += layouts
		}
		c.files["src/go_utc_epoch.rs"] = []byte(runtime)
	}
}

const nativeEpochRuntime = `
use std::fmt;
use std::time::{Instant, SystemTime, UNIX_EPOCH};

const B: i128 = 1_000_000_000;

#[derive(Clone, Copy)]
pub(crate) struct Stamp {
    ns: i128,
    monotonic: Option<u128>,
}

impl Stamp {
    fn checked(ns: i128, monotonic: Option<u128>) -> Self {
        let seconds = ns.div_euclid(B);
        assert!((-62_135_596_800..=253_402_300_799).contains(&seconds), "UTC calendar outside 0001..9999");
        Self { ns, monotonic }
    }

    pub(crate) fn now(start: &Instant) -> Self {
        let wall = SystemTime::now();
        let monotonic = start.elapsed().as_nanos();
        let ns = match wall.duration_since(UNIX_EPOCH) {
            Ok(d) => d.as_nanos() as i128,
            Err(e) => -(e.duration().as_nanos() as i128),
        };
        // Stock Go retains a monotonic value only in its 33-bit wall
        // seconds window anchored at 1885-01-01 UTC.
        let sec = ns.div_euclid(B);
        let mono = (-2_682_288_000..(-2_682_288_000 + (1i128 << 33))).contains(&sec).then_some(monotonic);
        Self::checked(ns, mono)
    }

    pub(crate) fn from_unix(sec: i64, ns: i64) -> Self {
        Self::checked(i128::from(sec) * B + i128::from(ns), None)
    }
    pub(crate) fn from_split(units: i64, per_second: i64) -> Self {
        Self::checked(i128::from(units) * (B / i128::from(per_second)), None)
    }
    pub(crate) fn unix(self) -> i64 { self.ns.div_euclid(B) as i64 }
    pub(crate) fn unix_milli(self) -> i64 { self.ns.div_euclid(1_000_000) as i64 }
    pub(crate) fn unix_micro(self) -> i64 { self.ns.div_euclid(1_000) as i64 }
    pub(crate) fn unix_nano(self) -> i64 { self.ns as i64 }
}

// Gregorian days from Unix epoch, using March-based 400-year cycles.
// Positive day-of-era arithmetic also covers dates before the epoch.
fn civil(days: i64) -> (i64, i64, i64) {
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let d = z.rem_euclid(146_097);
    let y = (d - d / 1_460 + d / 36_524 - d / 146_096) / 365;
    let doy = d - (365 * y + y / 4 - y / 100);
    let march_month = (5 * doy + 2) / 153;
    let m = march_month + if march_month < 10 { 3 } else { -9 };
    (era * 400 + y + if m <= 2 { 1 } else { 0 }, m, doy - (153 * march_month + 2) / 5 + 1)
}

impl fmt::Display for Stamp {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let sec = self.unix();
        let (y, m, d) = civil(sec.div_euclid(86_400));
        let t = sec.rem_euclid(86_400);
        write!(f, "{y:04}-{m:02}-{d:02} {:02}:{:02}:{:02}", t / 3600, t / 60 % 60, t % 60)?;
        let mut ns = self.ns.rem_euclid(B);
        if ns != 0 {
            let mut digits = 9_usize;
            while ns % 10 == 0 {
                ns /= 10;
                digits -= 1;
            }
            write!(f, ".{ns:0digits$}")?;
        }
        f.write_str(" +0000 UTC")?;
        if let Some(ns) = self.monotonic {
            write!(f, " m=+{}.{:09}", ns / (B as u128), ns % (B as u128))?;
        }
        Ok(())
    }
}
`
