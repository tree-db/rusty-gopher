//go:build !linux || !amd64

package compiler

import "fmt"

func nativeEmbedAssets(_ string, _ []string, _ map[string]bool) (map[string][]byte, map[string][]string, error) {
	return nil, nil, fmt.Errorf("pinned embed asset reads need a Linux amd64 compiler host")
}
