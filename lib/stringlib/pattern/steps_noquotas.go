//go:build noquotas
// +build noquotas

package pattern

// countSteps is false because nothing uses the count without quotas, so the
// compiler drops the code that keeps it.
const countSteps = false
