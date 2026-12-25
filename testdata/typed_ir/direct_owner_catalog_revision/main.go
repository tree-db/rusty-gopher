package main

import (
	"errors"
	"example.com/catalogownerprobe/catalog"
)

func main() {
	bad, badErr := catalog.Open(catalog.Options{Seed: 3, Enabled: false})
	println("disabled", bad == nil, errors.Is(badErr, catalog.ErrDisabled), errors.Is(badErr, catalog.ErrClosed))
	var nilCatalog *catalog.Catalog
	_, nilErr := nilCatalog.Read(0)
	nilHas, nilHasErr := nilCatalog.Has(1)
	println("nil-owner", nilCatalog.Close() == nil, errors.Is(nilErr, catalog.ErrClosed), nilHas, errors.Is(nilHasErr, catalog.ErrClosed))

	firstOwner, firstErr := catalog.Open(catalog.Options{Seed: 67, Enabled: true})
	secondOwner, secondErr := catalog.Open(catalog.Options{Seed: 79, Enabled: true})
	alias := firstOwner
	println("owners", firstErr == nil, secondErr == nil, firstOwner == alias, firstOwner == secondOwner)
	first, readErr := alias.Read(0)
	println("first", readErr == nil, first != nil, len(first), cap(first), int(first[0]), int(first[1]))
	first[0] = 199
	again, againErr := firstOwner.Read(0)
	println("fresh", againErr == nil, int(again[0]), &first[0] == &again[0])
	empty, emptyErr := firstOwner.Read(1)
	missing, missingErr := firstOwner.Read(-3)
	hasEmpty, hasEmptyErr := alias.Has(1)
	hasMissing, hasMissingErr := alias.Has(-3)
	println("empty-missing", emptyErr == nil, empty != nil, len(empty), cap(empty), missingErr == nil, missing == nil, hasEmpty, hasEmptyErr == nil, hasMissing, hasMissingErr == nil)
	last, lastErr := alias.Read(2)
	println("last", lastErr == nil, len(last), int(last[0]))
	closeFirst := firstOwner.Close()
	closeAlias := alias.Close()
	closedRead, closedErr := alias.Read(0)
	closedHas, closedHasErr := firstOwner.Has(1)
	println("retired", closeFirst == nil, closeAlias == nil, closedRead == nil, errors.Is(closedErr, catalog.ErrClosed), closedHas, errors.Is(closedHasErr, catalog.ErrClosed))
	remaining, remainingErr := secondOwner.Read(0)
	println("independent", remainingErr == nil, int(remaining[0]), secondOwner.Close() == nil)
	println("root-identity", errors.Is(errors.New("catalog closed"), catalog.ErrClosed))
}
