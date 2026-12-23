package owner

type Record struct{ Number int }

var before = marker
var registry = map[string][]*Record{
	"live":  {{Number: 19}},
	"empty": {},
	"nil":   nil,
}
var marker = 23

func init() { marker = 31 }

func Report() {
	live, present := registry["live"]
	empty, presentEmpty := registry["empty"]
	nilValue, presentNil := registry["nil"]
	missing, presentMissing := registry["missing"]
	println(before, marker, live[0].Number, live[0] == registry["live"][0])
	println(present, presentEmpty, presentNil, presentMissing, empty == nil, nilValue == nil, missing == nil)
}
