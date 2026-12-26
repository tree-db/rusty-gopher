package main

// Actual original readonly API probe on the complete frozen writer fixture.
// The separate generated key list contains keys only, never expected values.
import (
    "errors"
    "treedb.dev/engine/iterator"
    "treedb.dev/readonly"
)

func hexBytes(value []byte) string {
    const digits = "0123456789abcdef"
    out := make([]byte, len(value)*2)
    for i, b := range value {
        out[2*i] = digits[b>>4]
        out[2*i+1] = digits[b&15]
    }
    return string(out)
}

func scan(db *readonly.DB, verify bool, tag string, start, end []byte, reverse, keysOnly bool) bool {
    var it iterator.Iterator
    var err error
    if reverse {
        it, err = db.ReverseIterator(start, end)
    } else {
        it, err = db.Iterator(start, end)
    }
    if err != nil {
        println("scan_open_error", verify, tag, err.Error())
        return false
    }
    n := 0
    for ; it.Valid(); it.Next() {
        if keysOnly {
            println("scan_key", verify, tag, hexBytes(it.Key()))
        } else {
            // Exact original assertDBParity copy-based full scans.
            println("scan_row", verify, tag, hexBytes(it.KeyCopy(nil)), hexBytes(it.ValueCopy(nil)))
        }
        n++
    }
    scanErr := it.Error()
    closeErr := it.Close()
    println("scan_done", verify, tag, n, scanErr == nil, closeErr == nil)
    return scanErr == nil && closeErr == nil
}

func runReader(verify bool) bool {
    db, err := readonly.Open(readonly.Options{Dir: ".", VerifyChecksums: verify})
    if err != nil {
        println("reader_open_error", verify, err.Error())
        return false
    }
    if db == nil {
        println("reader_open", verify, false)
        return false
    }
    println("reader_open", verify, true)
    for _, k := range liveKeys {
        v, getErr := db.Get([]byte(k))
        ok, hasErr := db.Has([]byte(k))
        if getErr != nil || hasErr != nil {
            println("point_error", verify, hexBytes([]byte(k)), getErr == nil, hasErr == nil)
            _ = db.Close()
            return false
        }
        // Values come exclusively from the actual database, including
        // nonnil empty values; no expected value is present in the program.
        println("point", verify, hexBytes([]byte(k)), hexBytes(v), v != nil, ok)
    }

    // Exact original local parity missing/deleted key roster.
    misses := []string{"", "0000", "alpha/9999", "zzz/missing", "alpha/0005", "beta/0042", "gamma/0199"}
    for _, k := range misses {
        v, getErr := db.Get([]byte(k))
        ok, hasErr := db.Has([]byte(k))
        if getErr != nil || hasErr != nil {
            println("miss_error", verify, hexBytes([]byte(k)), getErr == nil, hasErr == nil)
            _ = db.Close()
            return false
        }
        println("miss", verify, hexBytes([]byte(k)), v == nil, ok)
    }

    if !scan(db, verify, "forward", nil, nil, false, false) ||
        !scan(db, verify, "prefix_forward", []byte("beta/"), []byte("beta0"), false, true) ||
        !scan(db, verify, "reverse", nil, nil, true, false) ||
        !scan(db, verify, "prefix_reverse", []byte("beta/"), []byte("beta0"), true, true) {
        _ = db.Close()
        return false
    }

    close1 := db.Close()
    close2 := db.Close()
    _, closedGet := db.Get([]byte("alpha/0000"))
    _, closedHas := db.Has([]byte("alpha/0000"))
    _, closedIterator := db.Iterator(nil, nil)
    getClosed := errors.Is(closedGet, readonly.ErrClosed)
    hasClosed := errors.Is(closedHas, readonly.ErrClosed)
    iteratorClosed := errors.Is(closedIterator, readonly.ErrClosed)
    println("reader_closed", verify, close1 == nil, close2 == nil, getClosed, hasClosed, iteratorClosed)
    return close1 == nil && close2 == nil && getClosed && hasClosed && iteratorClosed
}

func main() {
    checked := runReader(true)
    unchecked := runReader(false)
    println("reader_done", checked && unchecked)
    regenerationMarker := int64(7)
    _ = regenerationMarker
}
