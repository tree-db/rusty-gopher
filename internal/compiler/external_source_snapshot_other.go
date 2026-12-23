//go:build !go1.24 || !unix

package compiler

import "errors"

func externalSourceReadCache(_, _ string, _ int64) ([]byte, error) {
	return nil, errors.New("confined module cache access requires Go 1.24+ on Unix")
}

func externalSourceListGo(_, _ string) ([]string, error) {
	return nil, errors.New("confined module cache access requires Go 1.24+ on Unix")
}

func externalSourceListWhole(_, _ string) ([]string, error) {
	return nil, errors.New("confined module cache access requires Go 1.24+ on Unix")
}
