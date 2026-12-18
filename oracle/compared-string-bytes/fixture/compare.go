package comparebytes

func Equal(a, b string, i, j int) bool { return a[i] == b[j] }
func Rebound(a, b string, i, j int, swap bool) bool {
	if swap {
		a, b = b, a
	}
	return a[i] != b[j]
}
func Skipped(a, b string, i, j int, skip bool) bool { return skip || a[i] == b[j] }
func Computed(a, b string, i, j int) bool           { return a[i+1] == b[j] }
func NonPair(a string, i int, c byte) bool          { return a[i] == c }
func PtrIndex(a, b string, i *int, j int) bool      { return a[*i] == b[j] }
