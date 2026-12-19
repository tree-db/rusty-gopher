package guard

type Holder struct{ Slice []rune }

func Guard(dst Holder, v rune) Holder {
	dst.Slice = append(dst.Slice, v)
	return dst
}
