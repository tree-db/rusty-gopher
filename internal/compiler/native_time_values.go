package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"time"
)

type epochFacet uint8

const (
	epochInteger epochFacet = iota
	epochDuration
	epochBool
	epochFloat
	epochMonth
	epochWeekday
	epochLocation
	epochString
	epochParseError
)

func (l *epochLowerer) timeNamed(name string) types.Type {
	t, _ := l.stock.Scope().Lookup(name).(*types.TypeName)
	if t == nil || t.IsAlias() {
		return nil
	}
	return t.Type()
}

func (l *epochLowerer) stockUTC(x ast.Expr) bool {
	o, n := exactFlagQualified(l.p, x, "time")
	v, _ := o.(*types.Var)
	loc := l.timeNamed("Location")
	return v != nil && v.Pkg() == l.stock && n == "UTC" && loc != nil && types.Identical(v.Type(), types.NewPointer(loc))
}

func (l *epochLowerer) timeDate(call *ast.CallExpr, f *types.Func) (epochValue, bool) {
	if len(call.Args) != 8 || !l.stockUTC(call.Args[7]) {
		return epochValue{}, false
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.Variadic() || s.Params().Len() != 8 ||
		s.Results().Len() != 1 || !types.Identical(s.Results().At(0).Type(), l.timeType) {
		return epochValue{}, false
	}
	var a [7]int
	limits := [7][2]int64{{1, 9999}, {1, 12}, {1, 31}, {0, 23}, {0, 59}, {0, 59}, {0, 999999999}}
	for i := range a {
		typeAt := types.Type(types.Typ[types.Int])
		if i == 1 {
			typeAt = l.timeNamed("Month")
		}
		cv := l.p.Info.Types[ast.Unparen(call.Args[i])].Value
		if cv == nil || cv.Kind() != constant.Int || !types.Identical(s.Params().At(i).Type(), typeAt) {
			return epochValue{}, false
		}
		n, ok := constant.Int64Val(cv)
		if !ok || n < limits[i][0] || n > limits[i][1] {
			return epochValue{}, false
		}
		a[i] = int(n)
	}
	// A checked compile-time call into our pinned Go's stock UTC calendar.
	// Go may normalize an invalid day (February 30); this seam rejects it.
	t := time.Date(a[0], time.Month(a[1]), a[2], a[3], a[4], a[5], a[6], time.UTC)
	if t.Year() != a[0] || int(t.Month()) != a[1] || t.Day() != a[2] {
		return epochValue{}, false
	}
	sec := t.Unix()
	l.hasStamp, l.hasTimeOps = true, true
	ctor := "from_unix"
	if l.ambientProfile {
		ctor = "from_utc_date"
	}
	return epochValue{code: fmt.Sprintf("crate::go_utc_epoch::Stamp::%s(%di64, %di64)", ctor, sec, t.Nanosecond()),
		stamp: true, utcStamp: true, lo: sec, hi: sec}, true
}

func (l *epochLowerer) extendedTimeValue(call *ast.CallExpr) (epochValue, bool) {
	if obj, name := exactFlagQualified(l.p, call.Fun, "time"); name == "Date" {
		f, _ := obj.(*types.Func)
		if f == nil || f.Pkg() != l.stock {
			return epochValue{}, false
		}
		return l.timeDate(call, f)
	}
	info := l.p.Info
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	m := info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 {
		return epochValue{}, false
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil || f.Pkg() != l.stock {
		return epochValue{}, false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), m.Recv()) || sig.Variadic() ||
		sig.Results().Len() != 1 || sig.Params().Len() != len(call.Args) {
		return epochValue{}, false
	}
	dur := l.timeNamed("Duration")
	result := sig.Results().At(0).Type()
	if dur != nil && types.Identical(m.Recv(), dur) && len(call.Args) == 0 {
		var divisor int64
		switch f.Name() {
		case "Nanoseconds":
			v, ok := l.value(sel.X)
			if !ok || v.facet != epochDuration || !types.Identical(result, types.Typ[types.Int64]) {
				return epochValue{}, false
			}
			v.facet = epochInteger
			return v, true
		case "Hours":
			divisor = 3600 * 1e9
		case "Minutes":
			divisor = 60 * 1e9
		case "Seconds":
			divisor = 1e9
		default:
			return epochValue{}, false
		}
		v, ok := l.value(sel.X)
		if !ok || v.facet != epochDuration || !types.Identical(result, types.Typ[types.Float64]) {
			return epochValue{}, false
		}
		l.hasTimeOps, l.needsFloat = true, true
		return epochValue{code: fmt.Sprintf("crate::go_utc_epoch::duration_units(%s, %di64)", v.code, divisor), facet: epochFloat}, true
	}
	if !types.Identical(m.Recv(), l.timeType) {
		return epochValue{}, false
	}
	name := f.Name()
	switch name {
	case "Year", "Month", "Day", "Hour", "Minute", "Second", "Nanosecond", "Weekday", "Location", "Before", "After", "Equal", "Sub", "Add":
	default:
		return epochValue{}, false
	}
	host, ok := l.value(sel.X)
	if !ok || !host.stamp {
		return epochValue{}, false
	}
	r := epochValue{}
	if len(call.Args) == 0 {
		var want types.Type = types.Typ[types.Int]
		switch name {
		case "Year":
			r.lo, r.hi = 1, 9999
			if host.lo < epochMinSecond {
				r.lo = 0 // Closed Parse may create a valid year-zero Stamp.
			}
		case "Day":
			r.lo, r.hi = 1, 31
		case "Hour":
			r.lo, r.hi = 0, 23
		case "Minute", "Second":
			r.lo, r.hi = 0, 59
		case "Nanosecond":
			r.lo, r.hi = 0, 999999999
		case "Month":
			want, r.facet = l.timeNamed("Month"), epochMonth
		case "Weekday":
			want, r.facet = l.timeNamed("Weekday"), epochWeekday
		case "Location":
			loc := l.timeNamed("Location")
			if loc == nil {
				return epochValue{}, false
			}
			want, r.facet = types.NewPointer(loc), epochLocation
		default:
			return epochValue{}, false
		}
		if want == nil || !types.Identical(result, want) {
			return epochValue{}, false
		}
		// Only the stock allowlist above reaches this generated Rust method name.
		names := map[string]string{"Year": "year", "Month": "month", "Day": "day", "Hour": "hour", "Minute": "minute",
			"Second": "second", "Nanosecond": "nanosecond", "Weekday": "weekday", "Location": "location_utc"}
		method := names[name]
		if !host.utcStamp {
			if l.ambientProfile && l.inAmbientNumericFields &&
				(name == "Year" || name == "Month" || name == "Day" ||
					name == "Hour" || name == "Minute" || name == "Second") {
				method = "layout_local_" + method
				l.localDisplay = true
			} else {
				// Standalone Local calendar getters and Location are
				// still outside this profile's narrow numeric recipe.
				l.uncheckedLocalCivil = true
			}
		}
		r.code = "(" + host.code + ")." + method + "()"
		l.hasTimeOps = true
		return r, true
	}
	if len(call.Args) != 1 {
		return epochValue{}, false
	}
	arg, ok := l.value(call.Args[0])
	if !ok {
		return epochValue{}, false
	}
	var method string
	switch name {
	case "Before", "After", "Equal", "Sub":
		if !arg.stamp || !types.Identical(sig.Params().At(0).Type(), l.timeType) {
			return epochValue{}, false
		}
		method = map[string]string{"Before": "before", "After": "after", "Equal": "equal", "Sub": "sub"}[name]
		if name == "Sub" {
			if dur == nil || !types.Identical(result, dur) {
				return epochValue{}, false
			}
			r.facet, r.lo, r.hi = epochDuration, math.MinInt64, math.MaxInt64
		} else {
			if !types.Identical(result, types.Typ[types.Bool]) {
				return epochValue{}, false
			}
			r.facet = epochBool
		}
	case "Add":
		if host.mayMono || arg.stamp || arg.facet != epochDuration || dur == nil ||
			!types.Identical(sig.Params().At(0).Type(), dur) || !types.Identical(result, l.timeType) {
			return epochValue{}, false
		}
		low, high := epochFloor(arg.lo, 1e9), epochFloor(arg.hi, 1e9)
		if arg.hi%1e9 != 0 {
			high++ // Possible carry from the stamp's original fractional second.
		}
		r.lo, r.hi = host.lo+low, host.hi+high
		if r.lo < epochMinSecond || r.hi > epochMaxSecond {
			return epochValue{}, false
		}
		r.stamp, r.utcStamp, method = true, host.utcStamp, "add_wall"
	default:
		return epochValue{}, false
	}
	r.code = "(" + host.code + ")." + method + "(" + arg.code + ")"
	l.hasTimeOps = true
	return r, true
}

func (l *epochLowerer) epochCanBind(t types.Type, v epochValue) bool {
	if v.stamp {
		return types.Identical(t, l.timeType)
	}
	switch v.facet {
	case epochString:
		return types.Identical(t, types.Typ[types.String])
	case epochParseError:
		return false // Only the authentic Parse tuple creates this printable facet.
	case epochDuration:
		return types.Identical(t, l.timeNamed("Duration"))
	case epochFloat:
		return types.Identical(t, types.Typ[types.Float64])
	case epochBool:
		return types.Identical(t, types.Typ[types.Bool])
	case epochMonth:
		return types.Identical(t, l.timeNamed("Month"))
	case epochWeekday:
		return types.Identical(t, l.timeNamed("Weekday"))
	case epochLocation:
		loc := l.timeNamed("Location")
		return loc != nil && types.Identical(t, types.NewPointer(loc))
	}
	return types.Identical(t, types.Typ[types.Int64]) || types.Identical(t, types.Typ[types.Int])
}

func (l *epochLowerer) durationNegation(x *ast.UnaryExpr) (epochValue, bool) {
	if x.Op != token.SUB || !types.Identical(l.p.Info.TypeOf(x), l.timeNamed("Duration")) {
		return epochValue{}, false
	}
	r, ok := l.value(x.X)
	if !ok || r.stamp || r.facet != epochDuration {
		return epochValue{}, false
	}
	r.code = "(" + r.code + ").wrapping_neg()"
	if r.lo == math.MinInt64 {
		if r.hi != r.lo {
			r.hi = math.MaxInt64
		}
	} else {
		r.lo, r.hi = -r.hi, -r.lo
	}
	return r, true
}

func (l *epochLowerer) epochPrint(v epochValue) string {
	if v.stamp && !v.utcStamp {
		l.localDisplay = true
	}
	switch v.facet {
	case epochString, epochParseError:
		l.hasLayouts = true
		return "crate::go_utc_epoch::layout_line(&(" + v.code + "));\n"
	case epochDuration:
		l.needsDuration = true
		v.code = "crate::go_string::duration_text(" + v.code + ")"
	case epochMonth:
		v.code = "crate::go_utc_epoch::month_text(" + v.code + ")"
	case epochWeekday:
		v.code = "crate::go_utc_epoch::weekday_text(" + v.code + ")"
	case epochFloat:
		return "{ let _g_f64 = " + v.code + "; let mut _g_line = Vec::<u8>::new(); crate::go_string::append_go_shortest_f64(&mut _g_line, _g_f64); _g_line.push(b'\\n'); crate::go_string::write_default_float_stdout(&_g_line); }\n"
	}
	return fmt.Sprintf("println!(\"{}\", %s);\n", v.code)
}

const nativeTimeValuesRuntime = `
impl Stamp {
    pub(crate) fn year(self) -> i64 { civil(self.unix().div_euclid(86_400)).0 }
    pub(crate) fn month(self) -> i64 { civil(self.unix().div_euclid(86_400)).1 }
    pub(crate) fn day(self) -> i64 { civil(self.unix().div_euclid(86_400)).2 }
    pub(crate) fn hour(self) -> i64 { self.unix().rem_euclid(86_400) / 3600 }
    pub(crate) fn minute(self) -> i64 { self.unix().rem_euclid(3600) / 60 }
    pub(crate) fn second(self) -> i64 { self.unix().rem_euclid(60) }
    pub(crate) fn nanosecond(self) -> i64 { self.ns.rem_euclid(B) as i64 }
    pub(crate) fn weekday(self) -> i64 { (self.unix().div_euclid(86_400) + 4).rem_euclid(7) }
    pub(crate) fn location_utc(self) -> &'static str { "UTC" }

    fn difference(self, rhs: Self) -> i128 {
        match (self.monotonic, rhs.monotonic) {
            (Some(a),Some(b)) => (a as i128) - (b as i128),
            _ => self.ns - rhs.ns,
        }
    }
    pub(crate) fn before(self, rhs: Self) -> bool { self.difference(rhs) < 0 }
    pub(crate) fn after(self, rhs: Self) -> bool { self.difference(rhs) > 0 }
    pub(crate) fn equal(self, rhs: Self) -> bool { self.difference(rhs) == 0 }
    pub(crate) fn sub(self, rhs: Self) -> i64 {
        self.difference(rhs).clamp(i64::MIN as i128, i64::MAX as i128) as i64
    }
    pub(crate) fn add_wall(self, d: i64) -> Self {
        assert!(self.monotonic.is_none(), "proved wall-only stamp");
        Self::checked(self.ns + i128::from(d), None)
    }
}

pub(crate) fn month_text(m: i64) -> &'static str {
    ["January","February","March","April","May","June","July","August",
     "September","October","November","December"][(m-1) as usize]
}
pub(crate) fn weekday_text(d: i64) -> &'static str {
    ["Sunday","Monday","Tuesday","Wednesday","Thursday","Friday","Saturday"][d as usize]
}
pub(crate) fn duration_units(value: i64, unit: i64) -> f64 {
    (value / unit) as f64 + ((value % unit) as f64) / (unit as f64)
}
`
