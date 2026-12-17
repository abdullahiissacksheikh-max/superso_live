// Package limits defines approved initial project policy ceilings, not measured
// worker capacity. Runtime admission still requires qualified execution workers.
package limits

const (
	DefaultRevision     int64 = 1
	DefaultConcurrency        = 2
	MaxConcurrency            = 4
	DefaultQueue              = 100
	MaxQueue                  = 100
	MinStorageBytes     int64 = 1 << 20
	DefaultStorageBytes int64 = 1 << 30
	MaxStorageBytes     int64 = 1 << 30
)
