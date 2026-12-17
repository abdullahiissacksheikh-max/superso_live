package workerlogs

import (
	"reflect"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"testing"
)

// Every reference-bearing exported DTO field is populated and checked. A new
// pointer/slice/map field must be independently detached before hooks may use it.
func TestScopeSnapshotsDetachEveryReferenceField(t *testing.T) {
	var original Scope
	populate := func(v reflect.Value) {
		for i := 0; i < v.NumField(); i++ {
			f := v.Field(i)
			switch f.Kind() {
			case reflect.Pointer:
				f.Set(reflect.New(f.Type().Elem()))
			case reflect.Slice:
				f.Set(reflect.MakeSlice(f.Type(), 1, 1))
			case reflect.Map:
				f.Set(reflect.MakeMap(f.Type()))
			}
		}
	}
	populate(reflect.ValueOf(&original.Job).Elem())
	populate(reflect.ValueOf(&original.Job.Runtime).Elem())
	populate(reflect.ValueOf(&original.Lease).Elem())
	cloned := cloneScope(original)
	compare := func(a, b reflect.Value) {
		for i := 0; i < a.NumField(); i++ {
			x, y := a.Field(i), b.Field(i)
			switch x.Kind() {
			case reflect.Pointer, reflect.Slice:
				if !x.IsNil() && x.Pointer() == y.Pointer() {
					t.Errorf("aliased field %s", a.Type().Field(i).Name)
				}
			case reflect.Map:
				if x.Pointer() == y.Pointer() {
					t.Errorf("aliased map %s", a.Type().Field(i).Name)
				}
			}
		}
	}
	compare(reflect.ValueOf(original.Job), reflect.ValueOf(cloned.Job))
	compare(reflect.ValueOf(original.Job.Runtime), reflect.ValueOf(cloned.Job.Runtime))
	compare(reflect.ValueOf(original.Lease), reflect.ValueOf(cloned.Lease))
	if !reflect.DeepEqual(original, cloned) {
		t.Fatal("snapshot changed admitted values")
	}
	// Separate hook snapshots must also be detached from each other.
	second := cloneScope(original)
	compare(reflect.ValueOf(cloned.Job), reflect.ValueOf(second.Job))
	compare(reflect.ValueOf(cloned.Lease), reflect.ValueOf(second.Lease))
}

func TestObjectSnapshotDetachesReceiptReferences(t *testing.T) {
	digest, key := "digest", "key"
	original := accounting.Object{ManifestSHA256: &digest, SigningKeyID: &key}
	cloned := cloneObject(original)
	*cloned.ManifestSHA256 = "changed"
	*cloned.SigningKeyID = "changed"
	if *original.ManifestSHA256 != "digest" || *original.SigningKeyID != "key" {
		t.Fatal("receipt metadata aliased")
	}
}

func TestBuildProfileSnapshotDetachesNestedPolicyAndReceipt(t *testing.T) {
	var scope Scope
	scope.Job.BuildProfile = &buildplane.RecordedBuildProfile{Receipt: buildplane.StoredPolicy{Payload: []byte("payload"), Signature: []byte("signature")}, Policy: buildplane.OfflineRuntimePolicy{Offline: buildpolicy.Policy{Tools: map[string]string{"node": "pinned"}, Templates: map[string]string{"entry": "pinned"}}}}
	first, second := cloneScope(scope), cloneScope(scope)
	first.Job.BuildProfile.Receipt.Payload[0] = 'x'
	first.Job.BuildProfile.Receipt.Signature[0] = 'x'
	first.Job.BuildProfile.Policy.Offline.Tools["node"] = "changed"
	first.Job.BuildProfile.Policy.Offline.Templates["entry"] = "changed"
	for _, s := range []Scope{scope, second} {
		p := s.Job.BuildProfile
		if string(p.Receipt.Payload) != "payload" || string(p.Receipt.Signature) != "signature" || p.Policy.Offline.Tools["node"] != "pinned" || p.Policy.Offline.Templates["entry"] != "pinned" {
			t.Fatal("nested signed build policy aliased")
		}
	}
}
