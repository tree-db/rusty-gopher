package main

import (
	"errors"
	"example.com/catalogbyteprobe/catalog"
)

func main() {
	bad, badErr := catalog.Open(catalog.Options{Seed: 3, Enabled: false})
	println("disabled", bad == nil, errors.Is(badErr, catalog.ErrDisabled), errors.Is(badErr, catalog.ErrClosed))
	var nilCatalog *catalog.Catalog
	_, nilErr := nilCatalog.Read([]byte("a"))
	nilHas, nilHasErr := nilCatalog.Has([]byte{})
	println("nil-owner", nilCatalog.Close() == nil, errors.Is(nilErr, catalog.ErrClosed), nilHas, errors.Is(nilHasErr, catalog.ErrClosed))

	firstOwner, firstErr := catalog.Open(catalog.Options{Seed: 11, Enabled: true})
	secondOwner, secondErr := catalog.Open(catalog.Options{Seed: 23, Enabled: true})
	alias := firstOwner
	println("owners", firstErr == nil, secondErr == nil, firstOwner == alias, firstOwner == secondOwner)
	first, readErr := alias.Read([]byte("a"))
	println("first", readErr == nil, first != nil, len(first), cap(first), int(first[0]), int(first[1]))
	first[0] = 199
	again, againErr := firstOwner.Read([]byte("a"))
	println("fresh", againErr == nil, int(again[0]), &first[0] == &again[0])
	empty, emptyErr := firstOwner.Read([]byte{})
	missing, missingErr := firstOwner.Read(nil)
	hasEmpty, hasEmptyErr := alias.Has([]byte{})
	hasMissing, hasMissingErr := alias.Has(nil)
	println("empty-missing", emptyErr == nil, empty != nil, len(empty), cap(empty), missingErr == nil, missing == nil, hasEmpty, hasEmptyErr == nil, hasMissing, hasMissingErr == nil)
	binaryMiss, binaryErr := alias.Read([]byte{0xff, 0})
	binaryHas, binaryHasErr := alias.Has([]byte{0xff, 0})
	println("raw-miss", binaryMiss == nil, binaryErr == nil, binaryHas, binaryHasErr == nil)
	last, lastErr := alias.Read([]byte{'b'})
	println("last", lastErr == nil, len(last), int(last[0]))
	closeFirst := firstOwner.Close()
	closeAlias := alias.Close()
	closedRead, closedErr := alias.Read([]byte("a"))
	closedHas, closedHasErr := firstOwner.Has([]byte{})
	println("retired", closeFirst == nil, closeAlias == nil, closedRead == nil, errors.Is(closedErr, catalog.ErrClosed), closedHas, errors.Is(closedHasErr, catalog.ErrClosed))
	remaining, remainingErr := secondOwner.Read([]byte("a"))
	println("independent", remainingErr == nil, int(remaining[0]), secondOwner.Close() == nil)
	println("root-identity", errors.Is(errors.New("byte catalog closed"), catalog.ErrClosed))
}
