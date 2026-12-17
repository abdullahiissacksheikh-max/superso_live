package guestbridge

// VMEndpoint is produced from the trusted launch result, never request JSON.
// PID identifies the jailer-exec'd Firecracker process (not a parent launcher).
type VMEndpoint struct {
	BindingSHA256    string
	Directory        string
	PID              int
	UID, GID         uint32
	StartTime        string
	Cgroup           string
	ExecutableSHA256 string
}
type NativeConnector struct{ Endpoint VMEndpoint }
