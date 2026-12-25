package sample

import "errors"

var persistent = errors.New("same")

// Fresh produces a nil header or independently owned bytes. No result
// aliases an input, a previous call or pre-existing source backing.
func Fresh(mode int) ([]byte, error) {
	if mode == 0 {
		return nil, nil
	}
	if mode == 1 {
		return []byte{}, nil
	}
	backing := []byte{11, 22, 33, 44}
	return backing[:2:4], errors.New("same")
}

func Persistent() error {
	return persistent
}
