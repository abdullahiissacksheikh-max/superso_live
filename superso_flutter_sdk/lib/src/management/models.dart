/// Release-candidate typed control-plane models for trusted developer tooling.
library;

import 'dart:async';
import 'errors.dart';

/// Typed control-plane json.
typedef ManagementJson = Map<String, Object?>;

/// Typed control-plane credential provider.
typedef ManagementCredentialProvider = FutureOr<ManagementCredential>
    Function();

/// Short-lived project-bound management credential. Never persisted by the SDK.
class ManagementCredential {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementCredential(
      {required this.accessToken, required this.projectId, this.expiresAt});

  /// Short-lived management bearer; never embed in an application.
  final String accessToken;

  /// Selected project identifier; must match the management grant.
  final String projectId;

  /// Credential expiry; expired credentials are rejected before dispatch.
  final DateTime? expiresAt;
  @override
  String toString() => 'ManagementCredential(<redacted>)';
}

/// Read preconditions; a 304 is surfaced as ManagementNotModifiedError.
class ManagementReadOptions {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementReadOptions({this.ifNoneMatch});

  /// Conditional read or initial-create absence precondition.
  final String? ifNoneMatch;
}

/// Exact approved command preconditions. These cannot create owner approval.
class ManagementMutationOptions extends ManagementReadOptions {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementMutationOptions(
      {required this.planId,
      required this.approvalId,
      required this.idempotencyKey,
      this.ifMatch,
      super.ifNoneMatch});

  /// Identifier of the immutable infrastructure plan.
  final String planId;

  /// Identifier of an existing owner-confirmed approval.
  final String approvalId;

  /// UUID identifying an exact retry of this request.
  final String idempotencyKey;

  /// Expected opaque resource or project ETag.
  final String? ifMatch;
}

/// Workflow idempotency and concurrency preconditions.
class ManagementWorkflowOptions extends ManagementReadOptions {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementWorkflowOptions({this.idempotencyKey, this.ifMatch});

  /// UUID identifying an exact retry of this request.
  final String? idempotencyKey;

  /// Expected opaque resource or project ETag.
  final String? ifMatch;
}

/// Data plus transport metadata; revisions remain strings without integer loss.
class ManagementResult<T> {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementResult(
      {required this.data, required this.status, this.etag, this.requestId});

  /// Typed decoded success data from Core.
  final T data;

  /// Transport or Core outcome; request acceptance is not operation completion.
  final int status;

  /// Opaque ETag returned by Core for subsequent conditional requests.
  final String? etag;

  /// Safe request identifier returned by Core.
  final String? requestId;
}

/// Immutable response fields, including additive fields unknown to this RC.
class ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementRecord(ManagementJson json) : fields = Map.unmodifiable(json);

  /// Immutable top-level Core wire fields, including additive metadata.
  final ManagementJson fields;

  /// Reads a string wire field without converting revisions to numbers.
  String string(String name) => fields[name] as String? ?? '';

  /// Reads an optional string wire field.
  String? optionalString(String name) => fields[name] as String?;

  /// Returns canonical wire fields; never log credential-bearing results.
  ManagementJson toJson() => Map.of(fields);
}

/// Typed control-plane collection.
class ManagementCollection extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementCollection(super.json);

  /// Core resource or operation identifier.
  String get id => string('id');

  /// Canonical collection path.
  String get path => string('path');

  /// Opaque resource revision, preserved as a string.
  String get revision => string('revision');

  /// Current Core lifecycle state; unknown values are preserved.
  String get state => string('state');
}

/// Typed control-plane rule.
class ManagementRule extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementRule(super.json);

  /// Default or collection rule scope.
  String get scope => string('scope');

  /// Current rule head revision.
  String get headRevision => string('head_revision');

  /// Draft revision, isolated from live enforcement.
  String? get draftRevision => optionalString('draft_revision');

  /// Revision used by the runtime rule evaluator.
  String? get liveRevision => optionalString('live_revision');
}

/// Typed control-plane index.
class ManagementIndex extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementIndex(super.json);

  /// Core resource or operation identifier.
  String get id => string('id');

  /// Opaque resource revision, preserved as a string.
  String get revision => string('revision');

  /// Current Core lifecycle state; unknown values are preserved.
  String get state => string('state');

  /// Legacy-compatible display status; not proof of a physical constraint.
  /// Unknown future values are retained.
  String get status => string('status');

  /// Whether Core verified an enforced unique constraint, independently of state.
  bool get constraintEnforced => fields['constraint_enforced'] == true;

  /// Optional fixed safe failure code from Core; never provider diagnostics.
  String? get safeError => optionalString('safe_error');

  /// Physical index build generation.
  String get generation => string('generation');

  /// Whether Core verified the physical index; catalog presence is insufficient.
  bool get physicalVerified => fields['physical_verified'] == true;
}

/// Typed control-plane index status.
class ManagementIndexStatus extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementIndexStatus(super.json);

  /// Physical index build generation.
  String get generation => string('generation');

  /// Current Core lifecycle state; unknown values are preserved.
  String get state => string('state');

  /// Whether the current physical index was verified by Core.
  bool get physicalVerified => fields['physical_verified'] == true;

  /// Legacy-compatible display status; not proof of a physical constraint.
  /// Unknown future values are retained.
  String get status => string('status');

  /// Whether Core verified an enforced unique constraint, independently of state.
  bool get constraintEnforced => fields['constraint_enforced'] == true;

  /// Optional fixed safe failure code from Core; never provider diagnostics.
  String? get safeError => optionalString('safe_error');
}

/// Typed control-plane policy.
class ManagementPolicy extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementPolicy(super.json);

  /// Core resource name or canonical policy identifier.
  String get name => string('name');

  /// Opaque resource revision, preserved as a string.
  String get revision => string('revision');

  /// Existing Core authorization expression; never executable code.
  Object? get expression => fields['expression'];
}

/// Typed control-plane enforcement.
class ManagementEnforcement extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementEnforcement(super.json);

  /// Opaque resource revision, preserved as a string.
  String get revision => string('revision');

  /// UTC timestamps returned by Core, preserving their wire precision.
  /// An implicit default has a null entry. Older Core versions omit the map.
  Map<String, String?>? get serviceUpdatedAt {
    final timestamps = fields['service_updated_at'];
    if (timestamps == null) return null;
    return Map<String, String?>.unmodifiable(timestamps as Map);
  }
}

/// Typed control-plane validation.
class ManagementValidation extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementValidation(super.json);

  /// Whether Core semantic validation passed.
  bool get valid => fields['valid'] == true;

  /// Canonical fingerprint calculated by Core.
  String get digest => string('digest');

  /// Opaque project revision, preserved as a string.
  String get projectRevision => string('project_revision');
}

/// Typed control-plane plan.
class ManagementPlan extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementPlan(super.json);

  /// Core resource or operation identifier.
  String get id => string('id');

  /// Canonical fingerprint calculated by Core.
  String get digest => string('digest');

  /// Selected project identifier; must match the management grant.
  String get projectId => string('project_id');

  /// Project revision against which the plan was prepared.
  String get baseRevision => string('base_revision');

  /// Transport or Core outcome; request acceptance is not operation completion.
  String get status => string('status');

  /// Prior operation bound to a fresh cleanup-only recovery plan, if any.
  /// Its presence does not authorize replay or imply completed recovery.
  String? get recoveryOperationId => optionalString('recovery_operation_id');
}

/// Typed control-plane approval.
class ManagementApproval extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementApproval(super.json);

  /// Core resource or operation identifier.
  String get id => string('id');

  /// Identifier of the immutable infrastructure plan.
  String get planId => string('plan_id');

  /// Canonical fingerprint calculated by Core.
  String get digest => string('digest');
}

/// Typed control-plane approval status.
class ManagementApprovalStatus extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementApprovalStatus(super.json);

  /// Transport or Core outcome; request acceptance is not operation completion.
  String get status => string('status');

  /// Existing owner-confirmed approval when available.
  ManagementApproval? get approval => fields['approval'] is Map<String, Object?>
      ? ManagementApproval(fields['approval']! as ManagementJson)
      : (fields['id'] is String ? ManagementApproval(fields) : null);
}

/// Typed control-plane operation.
class ManagementOperation extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementOperation(super.json);

  /// Core resource or operation identifier.
  String get id => optionalString('id') ?? string('operation_id');

  /// Identifier of the immutable infrastructure plan.
  String get planId => string('plan_id');

  /// Current Core lifecycle state; unknown values are preserved.
  String get state => string('state');

  /// Optional physical progress (staged, activated, retired, recovered).
  /// Separate from state: staged/activated does not imply successful completion.
  /// Unknown future phases are preserved for forward compatibility.
  String? get phase => optionalString('phase');

  /// Opaque project revision, preserved as a string.
  String get projectRevision => string('project_revision');
}

/// Typed control-plane verification.
class ManagementVerification extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementVerification(super.json);

  /// Metadata convergence only; does not imply runtime acceptance.
  bool get converged => fields['converged'] == true;

  /// Expected desired-state fingerprint.
  String get expectedDigest => string('expected_digest');

  /// Observed configuration fingerprint.
  String get actualDigest => string('actual_digest');
}

/// Typed control-plane discovery.
class ManagementDiscovery extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementDiscovery(super.json);

  /// Selected project identifier; must match the management grant.
  String get projectId => string('project_id');

  /// Opaque project revision, preserved as a string.
  String get projectRevision => string('project_revision');
}

/// Typed control-plane would deny bucket.
class ManagementWouldDenyBucket extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementWouldDenyBucket(super.json);

  /// Canonical UTC observation day, as supplied by Core.
  String get day => string('day');

  /// Service associated with this evidence.
  String get service => string('service');

  /// Canonical application-operation policy name.
  String get policy => string('policy');

  /// Aggregated would-deny count, subject to Core observation limits.
  int get count => fields['count'] as int? ?? 0;
}

/// Typed control-plane would deny summary.
class ManagementWouldDenySummary extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementWouldDenySummary(super.json);

  /// Start and end of the reported UTC date range.
  String get from => string('from');
  /// End of the reported UTC range.
  String get to => string('to');

  /// Opaque revision of the observed project.
  String get projectRevision => string('project_revision');

  /// Per-policy counts actually present in the response.
  List<ManagementWouldDenyTotal> get totals =>
      List.unmodifiable((fields['totals'] as List).map((item) =>
          ManagementWouldDenyTotal(Map<String, Object?>.from(item as Map))));

  /// Observation limits reported by Core.
  ManagementEvidenceCoverage get coverage => ManagementEvidenceCoverage(
      Map<String, Object?>.from(fields['coverage'] as Map));
}

/// One aggregated service policy count.
class ManagementWouldDenyTotal extends ManagementRecord {
  /// Decode one aggregated policy total.
  ManagementWouldDenyTotal(super.json);

  /// Name of the policy evaluated.
  String get policy => string('policy');
  /// Number of observations that would have denied access.
  int get count => fields['count'] as int;
}

/// Coverage metadata for aggregated would-deny counters.
class ManagementEvidenceCoverage extends ManagementRecord {
  /// Decode the coverage reported for the observations.
  ManagementEvidenceCoverage(super.json);

  /// Whether the observations may be incomplete.
  bool get bestEffort => fields['best_effort'] as bool;
  /// Whether request logs contribute to the report.
  bool get requestLogs => fields['request_logs'] as bool;
  /// Flows included in the evidence.
  List<String> get testedFlows =>
      List.unmodifiable(fields['tested_flows'] as List);
  /// Known limits on interpreting these counts.
  List<String> get limitations =>
      List.unmodifiable(fields['limitations'] as List);
}

/// Typed control-plane page.
class ManagementPage<T> {
  /// Canonical from json value used by the control-plane contract.
  factory ManagementPage.fromJson(
          ManagementJson json, T Function(ManagementJson) decode) =>
      ManagementPage(
          items: (json['items'] as List<Object?>)
              .map((item) => decode(Map<String, Object?>.from(item! as Map)))
              .toList(),
          projectRevision: json['project_revision']! as String,
          nextCursor: json['next_cursor'] as String?,
          coverage: json['coverage']);

  /// Creates this typed control-plane value or project-bound module.
  ManagementPage(
      {required List<T> items,
      required this.projectRevision,
      this.nextCursor,
      this.coverage})
      : items = List.unmodifiable(items);

  /// Typed entries in this page.
  final List<T> items;

  /// Opaque project revision, preserved as a string.
  final String projectRevision;

  /// Opaque project/filter-bound pagination cursor.
  final String? nextCursor;

  /// Core-reported observation limits; not proof of complete runtime testing.
  final Object? coverage;
}

/// Typed desired collection metadata, never application documents.
class ManagementCollectionSpec {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementCollectionSpec(
      {required this.path,
      this.name,
      this.parentId,
      this.adoptRuleHeadRevision});

  /// Canonical collection path.
  final String path;

  /// Core resource name or canonical policy identifier.
  final String? name;

  /// Canonical parent id value used by the control-plane contract.
  final String? parentId;

  /// Explicit one-time adoption at the exact existing rule head. Preserves live
  /// and draft state; never deploys or resets rules. Requires approved Core plan.
  final String? adoptRuleHeadRevision;

  /// Returns canonical wire fields; never log credential-bearing results.
  ManagementJson toJson() {
    final revision = adoptRuleHeadRevision;
    if (revision != null &&
        (RegExp(r'^[1-9][0-9]*$').stringMatch(revision) != revision ||
            revision.length > 19 ||
            (revision.length == 19 &&
                revision.compareTo('9223372036854775807') > 0))) {
      throw const ManagementValidationError('VALIDATION_FAILED');
    }
    return {
      'path': path,
      if (name != null) 'name': name,
      if (parentId != null) 'parent_id': parentId,
      if (revision != null) 'adopt_rule_head_revision': revision
    };
  }
}

/// Existing Core rule grammar represented by immutable JSON expressions.
class ManagementRuleSpec {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementRuleSpec(
      {required this.read,
      required this.write,
      this.list,
      this.create,
      this.update,
      this.delete});

  /// Canonical read value used by the control-plane contract.
  final Object read;

  /// Canonical write value used by the control-plane contract.
  final Object write;

  /// Canonical  val value used by the control-plane contract.
  /// Canonical  value value used by the control-plane contract.
  /// Canonical etion  value used by the control-plane contract.
  /// Executes an approved deletion command with disclosed impact.
  final Object? list, create, update, delete;

  /// Returns canonical wire fields; never log credential-bearing results.
  ManagementJson toJson() => {
        'read': read,
        'write': write,
        if (list != null) 'list': list,
        if (create != null) 'create': create,
        if (update != null) 'update': update,
        if (delete != null) 'delete': delete
      };
}

/// Typed control-plane rule draft.
class ManagementRuleDraft {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementRuleDraft({required this.scope, required this.rules});

  /// Default or collection rule scope.
  final String scope;

  /// Canonical rules value used by the control-plane contract.
  final ManagementRuleSpec rules;

  /// Returns canonical wire fields; never log credential-bearing results.
  ManagementJson toJson() => {'scope': scope, 'rules': rules.toJson()};
}

/// Canonical anonical ue used by value used by the control-plane contract.
/// Canonical ue used by  value used by the control-plane contract.
/// Canonical ntrol-pla value used by the control-plane contract.
/// Canonical ract. value used by the control-plane contract.
/// Canonical  value used by the control-plane contract.
/// Canonical ttl value used by the control-plane contract.
enum ManagementIndexType {
  /// Single field.
  singleField,

  /// Composite.
  composite,

  /// Unique.
  unique,

  /// Text.
  text,

  /// Ttl.
  ttl,
}

/// Canonical anonical used b val value used by the control-plane contract.
/// Canonical used b value used by the control-plane contract.
/// Canonical  the c value used by the control-plane contract.
/// Canonical ontrol- value used by the control-plane contract.
/// Canonical timestamp value used by the control-plane contract.
enum ManagementFieldType {
  /// String.
  string,

  /// Number.
  number,

  /// Boolean.
  boolean,

  /// Timestamp.
  timestamp,
}

/// Canonical anonical d b value u value used by the control-plane contract.
/// Canonical d b value used by the control-plane contract.
/// Canonical desc value used by the control-plane contract.
enum ManagementIndexOrder {
  /// Asc.
  asc,

  /// Desc.
  desc,
}

/// Typed control-plane index field.
class ManagementIndexField {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementIndexField(
      {required this.field, required this.type, this.order});

  /// Canonical field value used by the control-plane contract.
  final String field;

  /// Canonical type value used by the control-plane contract.
  final ManagementFieldType type;

  /// Canonical order value used by the control-plane contract.
  final ManagementIndexOrder? order;

  /// Returns canonical wire fields; never log credential-bearing results.
  ManagementJson toJson() => {
        'field': field,
        'type': type.name,
        if (order != null) 'order': order!.name
      };
}

/// Canonical anonical  used  va value used by the control-plane contract.
/// Canonical  used  value used by the control-plane contract.
/// Canonical active value used by the control-plane contract.
enum ManagementTtlState {
  /// Paused.
  paused,

  /// Active.
  active,
}

/// Typed control-plane ttl spec.
class ManagementTtlSpec {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementTtlSpec(
      {required this.state, required this.graceSeconds, this.catchUpThrough});

  /// Current Core lifecycle state; unknown values are preserved.
  final ManagementTtlState state;

  /// Canonical grace seconds value used by the control-plane contract.
  final int graceSeconds;

  /// Canonical catch up through value used by the control-plane contract.
  final String? catchUpThrough;

  /// Returns canonical wire fields; never log credential-bearing results.
  ManagementJson toJson() => {
        'state': state.name,
        'grace_seconds': graceSeconds,
        if (catchUpThrough != null) 'catch_up_through': catchUpThrough
      };
}

/// Typed control-plane index spec.
class ManagementIndexSpec {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementIndexSpec(
      {required this.collectionId,
      required this.name,
      required this.indexType,
      required this.fields,
      this.expireAfterSeconds,
      this.ttl});

  /// Canonical urce name or value used by the control-plane contract.
  /// Core resource name or canonical policy identifier.
  final String collectionId, name;

  /// Canonical index type value used by the control-plane contract.
  final ManagementIndexType indexType;

  /// Immutable top-level Core wire fields, including additive metadata.
  final List<ManagementIndexField> fields;

  /// Canonical expire after seconds value used by the control-plane contract.
  final int? expireAfterSeconds;

  /// Canonical ttl value used by the control-plane contract.
  final ManagementTtlSpec? ttl;

  /// Returns canonical wire fields; never log credential-bearing results.
  ManagementJson toJson() => {
        'collection_id': collectionId,
        'name': name,
        'index_type': indexType == ManagementIndexType.singleField
            ? 'single_field'
            : indexType.name,
        'fields': fields.map((f) => f.toJson()).toList(),
        if (expireAfterSeconds != null)
          'expire_after_seconds': expireAfterSeconds,
        if (ttl != null) 'ttl': ttl!.toJson()
      };
}

/// Typed control-plane policy name.
enum ManagementPolicyName {
  /// Canonical users read value used by the control-plane contract.
  usersRead,

  /// Canonical users create value used by the control-plane contract.
  usersCreate,

  /// Canonical users update value used by the control-plane contract.
  usersUpdate,

  /// Canonical users disable value used by the control-plane contract.
  usersDisable,

  /// Canonical users delete value used by the control-plane contract.
  usersDelete,

  /// Canonical payments merchant value used by the control-plane contract.
  paymentsMerchant,

  /// Canonical storage write value used by the control-plane contract.
  storageWrite,

  /// Canonical storage manage value used by the control-plane contract.
  storageManage,

  /// Canonical notifications send value used by the control-plane contract.
  notificationsSend,

  /// Canonical ai chat value used by the control-plane contract.
  aiChat,

  /// Canonical database manage value used by the control-plane contract.
  databaseManage
}

/// Typed control-plane policy wire.
extension ManagementPolicyWire on ManagementPolicyName {
  /// Canonical service policy identifier.
  String get wire => const [
        'users.read',
        'users.create',
        'users.update',
        'users.disable',
        'users.delete',
        'payments.merchant',
        'storage.write',
        'storage.manage',
        'notifications.send',
        'ai.chat',
        'database.manage'
      ][index];
}

/// Canonical anonical  by the co value value used by the control-plane contract.
/// Canonical  by the co value used by the control-plane contract.
/// Canonical enforced value used by the control-plane contract.
enum ManagementEnforcementMode {
  /// Report only.
  reportOnly,

  /// Enforced.
  enforced,
}

/// Typed control-plane enforcement spec.
class ManagementEnforcementSpec {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementEnforcementSpec(
      {this.notifications, this.storage, this.ai, this.coverageEvidenceIds});

  /// Canonical by the contro value used by the control-plane contract.
  /// Canonical  contra value used by the control-plane contract.
  /// Canonical ai value used by the control-plane contract.
  final ManagementEnforcementMode? notifications, storage, ai;

  /// Canonical coverage evidence ids value used by the control-plane contract.
  final List<String>? coverageEvidenceIds;

  /// Returns canonical wire fields; never log credential-bearing results.
  ManagementJson toJson() {
    String wire(ManagementEnforcementMode value) =>
        value == ManagementEnforcementMode.reportOnly
            ? 'report_only'
            : 'enforced';
    return {
      'services': {
        if (notifications != null) 'notifications': wire(notifications!),
        if (storage != null) 'storage': wire(storage!),
        if (ai != null) 'ai': wire(ai!)
      },
      if (coverageEvidenceIds != null)
        'coverage_evidence_ids': coverageEvidenceIds
    };
  }
}

/// Typed control-plane configuration.
class ManagementConfiguration extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementConfiguration(super.json);

  /// Selected project identifier; must match the management grant.
  String get projectId => string('project_id');

  /// Read-only Core observation metadata, preserved by pull without granting authority.
  Object? get observed => fields['observed'];
}

/// Typed control-plane device authorization.
class ManagementDeviceAuthorization extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementDeviceAuthorization(super.json);

  /// Identifier of the pending developer authorization.
  String get authorizationId => string('authorization_id');

  /// Secret one-time device code; never put it in URLs or logs.
  String get deviceCode => string('device_code');

  /// Human code displayed for first-party owner confirmation.
  String get userCode => string('user_code');

  /// First-party authorization page provided by Core.
  String get verificationUri => string('verification_uri');

  /// Minimum polling interval in seconds supplied by Core.
  int get interval => fields['interval'] as int? ?? 5;
  @override
  String toString() => 'ManagementDeviceAuthorization(<redacted>)';
}

/// Typed control-plane token.
class ManagementToken extends ManagementRecord {
  /// Creates this typed control-plane value or project-bound module.
  ManagementToken(super.json);

  /// Short-lived management bearer; never embed in an application.
  String get accessToken => string('access_token');

  /// Selected project identifier; must match the management grant.
  String get projectId => string('project_id');
  @override
  String toString() => 'ManagementToken(<redacted>)';
}

/// Supported infrastructure command verbs; never arbitrary outbound HTTP.
enum ManagementCommandMethod {
  /// Approved create or lifecycle command.
  post,

  /// Approved replacement command.
  put,

  /// Approved partial update command.
  patch,

  /// Explicitly approved destructive command.
  delete,
}

/// Typed input to Core planning; scopes and impact are calculated by Core.
class ManagementCommandRequest {
  /// Creates a desired infrastructure command, never an immediate apply.
  const ManagementCommandRequest(
      {required this.method,
      required this.route,
      this.id,
      this.spec,
      this.expectedRevision,
      this.dependencies});

  /// Command identity within this plan.
  final String? id;

  /// Canonical approved command verb.
  final ManagementCommandMethod method;

  /// Relative approved control-plane route, not an arbitrary URL.
  final String route;

  /// Nonsecret resource specification.
  final ManagementJson? spec;

  /// Resource revision expected by this command.
  final String? expectedRevision;

  /// Identities of prerequisite commands.
  final List<String>? dependencies;

  /// Canonical command wire fields.
  ManagementJson toJson() => {
        if (id != null) 'id': id,
        'method': method.name.toUpperCase(),
        'route': route,
        if (spec != null) 'spec': spec,
        if (expectedRevision != null) 'expected_revision': expectedRevision,
        if (dependencies != null) 'dependencies': dependencies
      };
}

/// Declarative rule intent; deployment is explicit and still owner-approved.
class ManagementConfigurationRule {
  /// Declares a draft and, only when requested, its intended approved deployment.
  const ManagementConfigurationRule(
      {required this.scope, required this.rules, this.deploy});

  /// Default or collection rule scope in desired configuration.
  final String scope;

  /// Existing Core rule grammar.
  final ManagementRuleSpec rules;

  /// Whether the plan should contain an explicit deploy command.
  final bool? deploy;

  /// Canonical desired-state fields, not an immediate runtime rule update.
  ManagementJson toJson() => {
        'scope': scope,
        'rules': rules.toJson(),
        if (deploy != null) 'deploy': deploy
      };
}
