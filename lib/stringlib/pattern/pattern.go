package pattern

import (
	"errors"
	"unsafe"
)

// A Pattern is a data structure able to interpret a Lua "pattern" (see e.g.
// https://www.lua.org/manual/5.3/manual.html#6.4.1).
type Pattern struct {
	items                  []patternItem
	captureCount           int
	startAnchor, endAnchor bool
}

// New returns a new Pattern built from the given string (or an error if it is
// not a valid pattern string).
func New(ptn string) (*Pattern, error) {
	pb := &patternBuilder{ptn: ptn}
	return pb.getPattern()
}

// Size returns how many bytes of memory the pattern takes.
func (p *Pattern) Size() uintptr {
	return unsafe.Sizeof(*p) + uintptr(cap(p.items))*unsafe.Sizeof(patternItem{})
}

// A CPUMeter is what a match charges its steps to.  The match charges them
// as it goes, a batch at a time, so that the meter can stop a match that
// takes too many by panicking in RequireCPU.
//
// In a build without quotas (the noquotas tag) a match does not count its
// steps, and charges nothing.
type CPUMeter interface {
	RequireCPU(steps uint64)
}

// MatchFromStart returns a slice of Capture instances that match the given
// string, starting from the `init` index.  The steps that it takes are
// charged to meter, unless it is nil.
func (p *Pattern) MatchFromStart(s string, init int, meter CPUMeter) []Capture {
	matcher := patternMatcher{
		Pattern: *p,
		s:       s,
		si:      init,
		meter:   meter,
	}
	captures := matcher.findFromStart()
	if countSteps {
		matcher.chargeSteps()
	}
	return captures
}

// Match returns a slice of Capture instances that match the given string,
// starting from the `init` index.  The steps that it takes are charged to
// meter, unless it is nil.
func (p *Pattern) Match(s string, init int, meter CPUMeter) []Capture {
	matcher := patternMatcher{
		Pattern: *p,
		s:       s,
		si:      init,
		meter:   meter,
	}
	captures := matcher.find()
	if countSteps {
		matcher.chargeSteps()
	}
	return captures
}

// A Capture represents a matching substring.
type Capture struct {
	start, end int
}

// Start index of the capture.
func (c Capture) Start() int {
	return c.start
}

// End index of the capture.
func (c Capture) End() int {
	return c.end
}

// IsEmpty is trye if the Capture is empty.
func (c Capture) IsEmpty() bool {
	return c.end == -1
}

type patternItemType byte

const (
	ptnOnce patternItemType = iota
	ptnGreedyRepeat
	ptnGreedyRepeatOnce
	ptnRepeat
	ptnOptional
	ptnCapture
	ptnBalanced
	ptnFrontier
	ptnStartCapture
	ptnEndCapture
)

type patternItem struct {
	bytes   byteSet
	ptnType patternItemType
}

var errInvalidPattern = errors.New("malformed pattern")
var errUnfinishedCapture = errors.New("unfinished capture")
var errInvalidPatternCapture = errors.New("invalid pattern capture")
var errPatternTooComplex = errors.New("pattern too complex")
