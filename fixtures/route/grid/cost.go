package grid

import edge "example.net/traversal/limits"

func label(up bool) string {
	if up {
		return "north"
	}
	return "south"
}
func Signed(x int8, y int8) int8 { return edge.Add(x, y) }
