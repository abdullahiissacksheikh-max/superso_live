# Native enable adapter — public contract for independent review

Only new control/native_enable.go and native_enable_test.go are authorowned. Existingrootupdate.go/reviewerfixture are untouched. Public EnableValidator is `ValidateEnable(context.Context,*sql.Tx,Principal,functionUUID,deploymentUUID)(revokeExisting bool,error)`. Existing persistence.ActivationValidator is `func(context.Context,*sql.Tx,Scope,functionUUID,deploymentUUID)(revokeExisting bool,error)`; Scope contains ProjectID/OwnerID UUID and Environmentstring. Exactpaths/hashes in the evidence; no rootpatch/result reconstruction needed.

NativeEnableValidator is read/qualify-only. It uses the passed Store.Update-ownedTX, nativecurrentowner/project/environment/deletefence, activepointer/ancestry/state/gen/epoch and explicitSQL-only metadatafingerprint, then calls the mandatoryqualified callback and rechecks scope/snapshot/deadline. It doesnot openanotherconnection/transaction, commit, Activate, writefence, startworkers or inventauth. Bool is returned only for outerUpdate to applyonce with generation/audit/idempotency.

Fingerprint excludes configvalues/secretplaintext/ciphertext/keymaterial, artifactmanifest/proof and workerprivatedata. Metadataactive/charged/qualified flags alone neverauthorize enabling. Concreteactive-compatible cryptographic/custody/secret/grant/policy/currentworker qualifier remainsmissing/held and is not installed here. Callbackmust use actualSQLclock/currentpolicy/nativecustody in sameTX; ready-only M25callback compatibility isnotassumed. This adapteralone cannot provefullM04/host/stage readiness.

Tests are authorednotrun:5top-levelmethods/21namedsubcases, reusing approvedowned activationFixture syntheticmetadata. Fakecallback positives prove dispatch/guard/outerdecision only, not legacy{}artifacttrust or physicalworkerqualification. Tests/vet/compile await frozenQAownedPGrecoveryharness and exactrootrelease. Rootowns bool/errorplumbing, reviewer/composition; source-onlyreview mustprecede testexecution.

## Source-only default-runtime/ledger delta

The functionruntime is a mutable futurebuilddefault; the activeversion/buildruntime staysimmutable. ProductionSQL unchanged; explanatorycommentadded, no equalitypredicate. One additivepositive subcase changesdefault through actualM04 to a qualifiedsame-familyrow and thenenables the still-pinnedactiveruntime.

The dedicatednewfixture nowdirectly calls root's stable `testutil.NewWithLedger(t,os.Getenv("FUNCTIONS_TEST_CLUSTER_LEDGER_DIR"))` API instead of activationFixture, with the sameapprovednative admin/project/Functions migrationinvocation and explicitsyntheticmetadata setup. No helper/customDBdefinition/module lookup occurred. Emptydir retainslegacybehavior; the futurefinitecontroller suppliesnonemptyownedledgerdir. QAPG01helper/independentreview and rootmodulequeryboundary remainunresolved; no tests/Go/formatter/compiler/DB/OSprobe ran for thisdelta.

Five top-levelmethodnames areunchanged,22namedsubcases authorednotrun. Exacttestmethodbodies arepreserved exceptoneadditivecase; setupbridge/imports separatelyrecorded. Reversibletransforms restore initial3149/341c bytes. Fullold9a0cfreeze/source/evidence remainunderbefore-default-ledger. Currenthashes/exactnames areintheupdatedfreeze.
