package main

import (
	"errors"
	"example.com/rosterprobe/roster"
)

func main() {
	regenerationMarker := int64(7)
	_ = regenerationMarker
	bad, badErr := roster.Open(roster.Options{Seed: 0, Enabled: false})
	println("disabled", bad == nil, errors.Is(badErr, roster.ErrDisabled), errors.Is(badErr, roster.ErrClosed))
	var nilRoster *roster.Roster
	_, nilReadErr := nilRoster.Read(0)
	println("nil-owner", nilRoster.Close() == nil, errors.Is(nilReadErr, roster.ErrClosed))

	a, aErr := roster.Open(roster.Options{Seed: 17, Enabled: true})
	b, bErr := roster.Open(roster.Options{Seed: 29, Enabled: true})
	alias := a
	println("owners", aErr == nil, bErr == nil, a == alias, a == b)
	first, firstErr := alias.Read(0)
	println("first", firstErr == nil, first != nil, len(first), int(first[0]), int(first[1]))
	first[0] = 99
	again, againErr := a.Read(0)
	println("fresh", againErr == nil, int(again[0]), &first[0] == &again[0])
	empty, emptyErr := a.Read(1)
	missing, missingErr := a.Read(9)
	h1, h1Err := a.Has(1)
	h9, h9Err := a.Has(9)
	println("empty-missing", emptyErr == nil, empty != nil, len(empty), missingErr == nil, missing == nil, h1, h1Err == nil, h9, h9Err == nil)

	c, cErr := a.Cursor()
	d, dErr := a.Cursor()
	cAlias := c
	_, concrete := c.(*roster.RosterCursor)
	println("cursors", cErr == nil, dErr == nil, c == cAlias, c == d, concrete)
	view, viewErr := c.View()
	println("view", viewErr == nil, view != nil, int(view[0]))
	dst := make([]byte, 0, 8)
	backing := dst[:8]
	out, outErr := c.Copy(dst)
	println("copy", outErr == nil, len(out), cap(out), int(out[0]), int(out[1]), &out[0] == &backing[0])
	nextErr := cAlias.Next()
	current, currentErr := c.Read()
	other, otherErr := d.Read()
	println("next", nextErr == nil, currentErr == nil, current != nil, len(current), otherErr == nil, int(other[0]))
	seekErr := c.Seek(2)
	last, lastErr := c.Read()
	println("seek", seekErr == nil, lastErr == nil, int(last[0]))
	seekMiss := c.Seek(99)
	no, noErr := c.Has()
	noRead, noReadErr := c.Read()
	println("cursor-miss", seekMiss == nil, no, noErr == nil, noRead == nil, noReadErr == nil)

	closeA := a.Close()
	closeAlias := alias.Close()
	_, parentReadErr := alias.Read(0)
	_, cursorReadErr := c.Read()
	closedCursor, closedCursorErr := alias.Cursor()
	println("retired", closeA == nil, closeAlias == nil, errors.Is(parentReadErr, roster.ErrClosed), errors.Is(cursorReadErr, roster.ErrClosed), closedCursor == nil, errors.Is(closedCursorErr, roster.ErrClosed))
	println("close-cursor", c.Close() == nil, cAlias.Close() == nil, d.Close() == nil)
	remaining, remainingErr := b.Read(0)
	println("independent", remainingErr == nil, int(remaining[0]), b.Close() == nil)
	println("root-identity", errors.Is(errors.New("roster closed"), roster.ErrClosed))
}
