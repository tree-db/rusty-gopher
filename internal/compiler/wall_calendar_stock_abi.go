package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// This is the stock call vocabulary, not an import grant. A separate closed
// use plan must certify all nominal Time and Location values and the error
// observation of an MST call before dispatch may emit a call below.
type wallStockABI struct {
	stock *types.Package
	stamp types.Type
	location types.Type
	month types.Type
	weekday types.Type
}

type wallStockCall struct {
	op string
	receiver ast.Expr
	args []ast.Expr
	argTypes []types.Type
	sealedMST bool
	sealedTimestamp bool
}

func newWallStockABI(stock *types.Package) *wallStockABI {
	if stock == nil || stock.Path() != "time" {
		return nil
	}
	t := wallFixtureStockType(stock, "Time")
	l := wallFixtureStockType(stock, "Location")
	m := wallFixtureStockType(stock, "Month")
	w := wallFixtureStockType(stock, "Weekday")
	if t == nil || l == nil || m == nil || w == nil {
		return nil
	}
	return &wallStockABI{
		stock: stock, stamp: t, location: types.NewPointer(l), month: m, weekday: w,
	}
}

func sameWallStockTuple(actual *types.Tuple, expected []types.Type) bool {
	if actual.Len() != len(expected) {
		return false
	}
	for i, typ := range expected {
		if !types.Identical(actual.At(i).Type(), typ) {
			return false
		}
	}
	return true
}

func (p *wallStockABI) directStockCall(info *types.Info, n *ast.CallExpr) (wallStockCall, bool) {
	f, ok := wallFixtureQualified(info, n.Fun, "time").(*types.Func)
	if !ok || f.Pkg() != p.stock || p.stock.Scope().Lookup(f.Name()) != f || n.Ellipsis.IsValid() {
		return wallStockCall{}, false
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 || s.Params().Len() != len(n.Args) {
		return wallStockCall{}, false
	}
	i, v, t := types.Typ[types.Int], types.Typ[types.Int64], types.Typ[types.String]
	var params, results []types.Type
	op := ""
	switch f.Name() {
	case "Date":
		op, params, results = "date_in", []types.Type{i, p.month, i, i, i, i, i, p.location}, []types.Type{p.stamp}
	case "Unix":
		op, params, results = "unix_local", []types.Type{v, v}, []types.Type{p.stamp}
	case "FixedZone":
		op, params, results = "fixed", []types.Type{t, i}, []types.Type{p.location}
	case "Parse":
		op = "parse_short_timestamp"
		params, results = []types.Type{t, t}, []types.Type{p.stamp, types.Universe.Lookup("error").Type()}
	case "ParseInLocation":
		if len(n.Args) != 3 {
			return wallStockCall{}, false
		}
		fmt := info.Types[ast.Unparen(n.Args[0])].Value
		if fmt == nil || fmt.Kind() != constant.String || constant.StringVal(fmt) != "MST" {
			return wallStockCall{}, false
		}
		op = "mst"
		params, results = []types.Type{t, t, p.location}, []types.Type{p.stamp, types.Universe.Lookup("error").Type()}
	default:
		return wallStockCall{}, false
	}
	if !sameWallStockTuple(s.Params(), params) || !sameWallStockTuple(s.Results(), results) {
		return wallStockCall{}, false
	}
	return wallStockCall{op: op, args: n.Args, argTypes: params}, true
}

func (p *wallStockABI) stockLocation(info *types.Info, x ast.Expr) string {
	if v, ok := wallFixtureQualified(info, x, "time").(*types.Var); ok &&
		v.Pkg() == p.stock && p.stock.Scope().Lookup(v.Name()) == v && types.Identical(v.Type(), p.location) {
		switch v.Name() {
		case "UTC":
			return "utc"
		case "Local":
			return "pinned_local_utc"
		}
	}
	return ""
}

func (p *wallStockABI) stockMethod(info *types.Info, n *ast.CallExpr) (wallStockCall, bool) {
	fun, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || n.Ellipsis.IsValid() {
		return wallStockCall{}, false
	}
	m := info.Selections[fun]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 ||
		!types.Identical(m.Recv(), p.stamp) {
		return wallStockCall{}, false
	}
	fn, ok := m.Obj().(*types.Func)
	if !ok || fn.Pkg() != p.stock {
		return wallStockCall{}, false
	}
	s := fn.Type().(*types.Signature)
	if s.Recv() == nil || !types.Identical(s.Recv().Type(), p.stamp) || s.Variadic() || s.Params().Len() != len(n.Args) {
		return wallStockCall{}, false
	}
	i, v, t := types.Typ[types.Int], types.Typ[types.Int64], types.Typ[types.String]
	var params, results []types.Type
	op := ""
	switch fn.Name() {
	case "Date":
		op, results = "date", []types.Type{i, p.month, i}
	case "Clock":
		op, results = "clock", []types.Type{i, i, i}
	case "AddDate":
		op, params, results = "add_date", []types.Type{i, i, i}, []types.Type{p.stamp}
	case "Zone":
		op, results = "zone", []types.Type{t, i}
	case "Location":
		op, results = "location", []types.Type{p.location}
	case "ISOWeek":
		op, results = "iso_week", []types.Type{i, i}
	case "Weekday":
		op, results = "weekday", []types.Type{p.weekday}
	case "Year":
		op, results = "year", []types.Type{i}
	case "Month":
		op, results = "month", []types.Type{p.month}
	case "Day":
		op, results = "day", []types.Type{i}
	case "Hour":
		op, results = "hour", []types.Type{i}
	case "Minute":
		op, results = "minute", []types.Type{i}
	case "Second":
		op, results = "second", []types.Type{i}
	case "YearDay":
		op, results = "year_day", []types.Type{i}
	case "Nanosecond":
		op, results = "nanosecond", []types.Type{i}
	case "Unix":
		op, results = "unix", []types.Type{v}
	case "UnixNano":
		op, results = "unix_nano", []types.Type{v}
	case "UTC":
		op, results = "utc", []types.Type{p.stamp}
	case "In":
		op, params, results = "in_location", []types.Type{p.location}, []types.Type{p.stamp}
	case "Equal":
		op, params, results = "equal", []types.Type{p.stamp}, []types.Type{types.Typ[types.Bool]}
	case "IsZero":
		op, results = "is_zero", []types.Type{types.Typ[types.Bool]}
	case "String":
		op, results = "go_text", []types.Type{t}
	case "Format":
		if len(n.Args) != 1 {
			return wallStockCall{}, false
		}
		layout := info.Types[ast.Unparen(n.Args[0])].Value
		if layout == nil || layout.Kind() != constant.String {
			return wallStockCall{}, false
		}
		switch constant.StringVal(layout) {
		case "2006-01-02T15:04:05Z07:00":
			op = "format_rfc3339"
		case "2006-01-02T15:04:05.999999999Z07:00":
			op = "format_rfc3339_nano"
		default:
			return wallStockCall{}, false
		}
		params, results = []types.Type{t}, []types.Type{t}
	default:
		return wallStockCall{}, false
	}
	if !sameWallStockTuple(s.Params(), params) || !sameWallStockTuple(s.Results(), results) {
		return wallStockCall{}, false
	}
	if op == "utc" || op == "in_location" && p.stockLocation(info, n.Args[0]) == "utc" {
		if u, ok := ast.Unparen(fun.X).(*ast.CallExpr); ok {
			if site, ok := p.directStockCall(info, u); ok && site.op == "unix_local" {
				site.op = "unix_utc"
				return site, true
			}
		}
	}
	return wallStockCall{op: op, receiver: fun.X, args: n.Args, argTypes: params}, true
}

func (e Emitter) renderWallStockCall(p *wallStockABI, site wallStockCall) string {
	if site.op == "mst" && !site.sealedMST || site.op == "parse_short_timestamp" && !site.sealedTimestamp {
		return ""
	}
	var text strings.Builder
	text.WriteString("{ ")
	if site.receiver != nil {
		fmt.Fprintf(&text, "let _rg_wall_recv = %s; ", e.eval(site.receiver, p.stamp))
	}
	args := make([]string, len(site.args))
	for i, x := range site.args {
		args[i] = fmt.Sprintf("_rg_wall_arg_%d", i)
		fmt.Fprintf(&text, "let %s = %s; ", args[i], e.eval(x, site.argTypes[i]))
	}
	switch site.op {
	case "date_in":
		fmt.Fprintf(&text, "crate::go_wall_calendar::Wall::date_in([%s], %s)", strings.Join(args[:7], ", "), args[7])
	case "fixed":
		fmt.Fprintf(&text, "crate::go_wall_calendar::Location::fixed(%s, %s)", args[0], args[1])
	case "unix_local", "unix_utc":
		fmt.Fprintf(&text, "crate::go_wall_calendar::Wall::from_unix_utc(%s, %s)", args[0], args[1])
		if site.op == "unix_local" {
			text.WriteString(".in_location(crate::go_wall_calendar::Location::pinned_local_utc())")
		}
	case "mst":
		fmt.Fprintf(&text, "let (_rg_wall_result, _rg_wall_mst_detail) = crate::go_wall_calendar::parse_zone_mst(&%s, %s); ", args[1], args[2])
		fmt.Fprintf(&text, "(_rg_wall_result, match _rg_wall_mst_detail { Some(v) => %s, None => None })", e.newTextError("v"))
	case "parse_short_timestamp":
		fmt.Fprintf(&text, "let (_rg_wall_result, _rg_wall_parse_detail) = crate::go_wall_calendar::parse_short_timestamp(&%s, &%s); ", args[0], args[1])
		fmt.Fprintf(&text, "(_rg_wall_result, match _rg_wall_parse_detail { Some(v) => %s, None => None })", e.newTextError("v"))
	case "format_rfc3339", "format_rfc3339_nano":
		fmt.Fprintf(&text, "_rg_wall_recv.format_rfc3339(%t)", site.op == "format_rfc3339_nano")
	case "utc":
		text.WriteString("_rg_wall_recv.in_location(crate::go_wall_calendar::Location::utc())")
	case "equal":
		fmt.Fprintf(&text, "_rg_wall_recv.equal(&%s)", args[0])
	default:
		fmt.Fprintf(&text, "_rg_wall_recv.%s(%s)", site.op, strings.Join(args, ", "))
	}
	text.WriteString(" }")
	return text.String()
}
