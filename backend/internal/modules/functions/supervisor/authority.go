package supervisor

import (
	"context"
	"reflect"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
)

// LaunchBinding is a detached immutable VALUE snapshot of the exact launch. No
// manifest/signature byte slice or caller-owned pointer is exposed to a hook.
// A native implementation must resolve current ORIGINAL admitted Core authority
// (worker certificate, job/lease/generation/epoch, tenant, runtime and digests),
// not infer permission from this structure or the global host qualification.
type LaunchBinding struct {
	JobID, LeaseID, ProjectID, FunctionID, SourceID, BuildID uuid.UUID
	Generation, PolicyEpoch                                  int64
	Environment, RuntimeKey, Pool                            string
	RequestSHA256                                            string
	SourceSHA256, SourceManifestSHA256, BuildProfileSHA256   string
	SourceSizeBytes                                          int64
	ApplicationSHA256, ApplicationManifestSHA256             string
	HostID, Arch, RootFSSHA256, AdapterSHA256                string
	Limits                                                   Limits
}
type CurrentLeaseGuard interface {
	CheckCurrent(context.Context, LaunchBinding) error
}

func freezeRequest(r Request) Request {
	r.Application.Manifest = append([]byte(nil), r.Application.Manifest...)
	r.Application.Signature = append([]byte(nil), r.Application.Signature...)
	return r
}
func launchBinding(r Request, q Qualification) LaunchBinding {
	manifest := ""
	if len(r.Application.Manifest) > 0 {
		manifest = artifact.Digest(r.Application.Manifest)
	}
	return LaunchBinding{JobID: r.JobID, LeaseID: r.LeaseID, ProjectID: r.ProjectID, FunctionID: r.FunctionID, SourceID: r.SourceID, BuildID: r.BuildID, Generation: r.Generation, PolicyEpoch: r.PolicyEpoch, Environment: r.Environment, RuntimeKey: r.RuntimeKey, Pool: r.Pool, RequestSHA256: r.RequestSHA256, SourceSHA256: r.SourceSHA256, SourceManifestSHA256: r.SourceManifestSHA256, BuildProfileSHA256: r.BuildProfileSHA256, SourceSizeBytes: r.SourceSizeBytes, ApplicationSHA256: r.Application.Digest, ApplicationManifestSHA256: manifest, HostID: q.HostID, Arch: q.Arch, RootFSSHA256: q.RootFSSHA256, AdapterSHA256: q.AdapterSHA256, Limits: r.Limits}
}

func hasLeaseGuard(g CurrentLeaseGuard) bool {
	if g == nil {
		return false
	}
	v := reflect.ValueOf(g)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Func, reflect.Map, reflect.Slice, reflect.Chan:
		return !v.IsNil()
	}
	return true
}
