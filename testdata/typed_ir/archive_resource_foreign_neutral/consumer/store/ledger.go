package store

type ledger struct { enabled bool }

func openLedger(enabled bool) *ledger { return &ledger{enabled: enabled} }

func (r *ledger) accepts(n uint32) bool { return r.enabled && n%2 == 0 }

func (r *ledger) close() error { return nil }

func Run(n uint32) bool {
	r := openLedger(true)
	accepted := r.accepts(n)
	if err := r.close(); err != nil {
		return false
	}
	return accepted
}
