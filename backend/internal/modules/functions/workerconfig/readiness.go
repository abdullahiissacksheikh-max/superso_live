package workerconfig

import "time"

// Private process-local assessment only. The caller must collect observations
// from the corresponding protected probes, under one current local scope. Enum
// labels do not authenticate observations. No production probe issuance or route
// is implemented here; no result is a ticket, admission or physical proof.
type localReadinessCheck uint8

const (
	readinessProcess localReadinessCheck = iota + 1
	readinessDatabase
	readinessMTLS
	readinessRegistryTrust
	readinessClock
	readinessAssets
	readinessGateway
	readinessCustody
	readinessBroker
	readinessCapacity
	readinessDrain
)

type localReadinessSource uint8

const (
	sourceProcessProbe localReadinessSource = iota + 1
	sourceScopedDatabaseProbe
	sourceVerifiedMTLSProbe
	sourceCurrentRegistryTrustProbe
	sourceClockProbe
	sourceVerifiedAssetsProbe
	sourceGatewayProbe
	sourceCustodyProbe
	sourceBrokerProbe
	sourceMeasuredCapacityProbe
	sourceSafeDrainProbe
)

// passed is an actual protected probe decision, not a config-presence flag.
// For registry/trust it covers current registry, receipt, trust and revocation;
// for database it covers both scoped target identity and connectivity.
type localReadinessObservation struct {
	check      localReadinessCheck
	source     localReadinessSource
	observedAt time.Time
	passed     bool
	clockSkew  time.Duration // Meaningful only for readinessClock.
}

type localReadinessDiagnostic uint8

const (
	readinessInvalidInput localReadinessDiagnostic = iota + 1
	readinessMissing
	readinessWrongSource
	readinessStale
	readinessFuture
	readinessFailed
	readinessClockSkew
)

type localReadinessIssue struct {
	check      localReadinessCheck
	diagnostic localReadinessDiagnostic
}

type localReadinessAssessment struct {
	// checksSatisfied describes these supplied observations only. It cannot
	// establish real dependency qualification, durable safety or admission.
	checksSatisfied bool
	issues          []localReadinessIssue
}

var requiredLocalReadiness = [...]struct {
	check  localReadinessCheck
	source localReadinessSource
}{
	{readinessProcess, sourceProcessProbe},
	{readinessDatabase, sourceScopedDatabaseProbe},
	{readinessMTLS, sourceVerifiedMTLSProbe},
	{readinessRegistryTrust, sourceCurrentRegistryTrustProbe},
	{readinessClock, sourceClockProbe},
	{readinessAssets, sourceVerifiedAssetsProbe},
	{readinessGateway, sourceGatewayProbe},
	{readinessCustody, sourceCustodyProbe},
	{readinessBroker, sourceBrokerProbe},
	{readinessCapacity, sourceMeasuredCapacityProbe},
	{readinessDrain, sourceSafeDrainProbe},
}

// assessLocalReadiness is pure: no clock read, IO, callbacks, launch, mutation
// or authority issuance. now and a positive maxAge must come from the trusted
// composition's clock/freshness policy, never untrusted wire input. No permissive
// default is supplied. Missing, duplicate, unknown or mismatched probes deny.
func assessLocalReadiness(now time.Time, maxAge time.Duration, observations []localReadinessObservation) localReadinessAssessment {
	invalid := func() localReadinessAssessment {
		return localReadinessAssessment{issues: []localReadinessIssue{{diagnostic: readinessInvalidInput}}}
	}
	if now.IsZero() || now.Year() < 1 || now.Year() > 9999 || maxAge <= 0 || len(observations) > len(requiredLocalReadiness) {
		return invalid()
	}
	var seen [len(requiredLocalReadiness) + 1]bool
	var byCheck [len(requiredLocalReadiness) + 1]localReadinessObservation
	for _, o := range observations {
		if o.check < readinessProcess || o.check > readinessDrain || seen[o.check] {
			return invalid()
		}
		seen[o.check] = true
		byCheck[o.check] = o
	}
	result := localReadinessAssessment{issues: make([]localReadinessIssue, 0, len(requiredLocalReadiness))}
	for _, required := range requiredLocalReadiness {
		o := byCheck[required.check]
		var diagnostic localReadinessDiagnostic
		switch {
		case !seen[required.check]:
			diagnostic = readinessMissing
		case o.source != required.source:
			diagnostic = readinessWrongSource
		case o.observedAt.IsZero() || o.observedAt.Year() < 1 || o.observedAt.Year() > 9999:
			diagnostic = readinessInvalidInput
		case o.observedAt.After(now):
			diagnostic = readinessFuture
		case now.Sub(o.observedAt) > maxAge:
			diagnostic = readinessStale
		case !o.passed:
			diagnostic = readinessFailed
		case required.check == readinessClock && (o.clockSkew < -5*time.Second || o.clockSkew > 5*time.Second):
			diagnostic = readinessClockSkew
		}
		if diagnostic != 0 {
			result.issues = append(result.issues, localReadinessIssue{required.check, diagnostic})
		}
	}
	result.checksSatisfied = len(result.issues) == 0
	return result
}
