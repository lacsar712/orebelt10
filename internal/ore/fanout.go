package ore

import (
	"errors"
	"fmt"
)

// FanoutMark dispatches a feed-completion mark from the ore belt (选矿皮带) to
// every hopper gate (矿斗闸机) on its fan-out routes.
//
// done reports whether ALL routes acknowledged. A single failed branch — e.g.
// 2# gate's HTTP call failing while 1# and 3# succeed — must drive done=false,
// otherwise the aggregator (汇总) reads done=true and reports "全矿斗给料完毕"
// while a hopper is still outstanding. The previous implementation returned
// done=true unconditionally, so the summary could never reflect the bad branch.
//
// err is built from every branch failure, each tagged by its hopper, via
// errors.Join. Keeping only the first error (the old `first == nil` guard) let
// later failures vanish and left even the captured failure anonymous — that is
// how multi-hopper fan-out swallowed a single route's error. errors.Join also
// keeps errors.Is/As working across every branch, so retry classification on
// the fan-out error still reflects the failing route(s).
func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	var branch []error
	for _, t := range targets {
		if e := fn(t); e != nil {
			// Tag every failure by hopper so the summary can name 2# instead of
			// dropping all but the first error.
			branch = append(branch, fmt.Errorf("%s: %w", t, e))
		}
	}
	if len(branch) > 0 {
		// done=false so the aggregator cannot claim "all hoppers fed" while a
		// branch failed; wrap the joined branch errors so errors.Is/As still
		// traverses every route (e.g. IsRetryable sees 2#).
		return false, fmt.Errorf("%s fanout incomplete: %w", "orebelt", errors.Join(branch...))
	}
	return true, nil
}
