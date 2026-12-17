import 'errors.dart';
import 'models.dart';
import 'transport.dart';
import 'wire.dart';

ManagementJson _pageQuery(String? cursor, int? limit) =>
    {if (cursor != null) 'cursor': cursor, if (limit != null) 'limit': limit};
ManagementPage<ManagementRecord> _records(Object? value) =>
    ManagementPage.fromJson(managementObject(value), ManagementRecord.new);

/// Typed control-plane collections.
class ManagementCollections {
  /// Creates this typed control-plane value or project-bound module.
  ManagementCollections(this._t);
  final ManagementTransport _t;

  /// Lists authorized metadata with bounded cursor pagination.
  Future<ManagementResult<ManagementPage<ManagementCollection>>> list(
          {String? path,
          String? parentId,
          String? state,
          String? cursor,
          int? limit,
          ManagementReadOptions? options}) =>
      _t.request(
          'GET',
          '/database/collections',
          (v) => ManagementPage.fromJson(
              managementObject(v), ManagementCollection.new),
          query: {
            ..._pageQuery(cursor, limit),
            if (path != null) 'path': path,
            if (parentId != null) 'parent_id': parentId,
            if (state != null) 'state': state
          },
          options: options);

  /// Reads the selected project resource and returns its ETag.
  Future<ManagementResult<ManagementCollection>> get(String id,
          {ManagementReadOptions? options}) =>
      _t.request('GET', '/database/collections/${managementId(id)}',
          (v) => ManagementCollection(managementObject(v)),
          options: options);

  /// Checks exact collection path through read-only discovery; propagates denials.
  Future<bool> exists(String path, {ManagementReadOptions? options}) async =>
      (await list(path: path, options: options))
          .data
          .items
          .any((item) => item.path == path);

  /// Requests Core semantic validation without applying infrastructure.
  Future<ManagementResult<ManagementValidation>> validate(
          ManagementCollectionSpec spec) =>
      _t.request('POST', '/database/collections/validate',
          (v) => ManagementValidation(managementObject(v)),
          body: spec.toJson());

  /// Executes an exactly approved create command; returns an operation handle.
  Future<ManagementResult<ManagementOperation>> create(
          ManagementCollectionSpec spec, ManagementMutationOptions options) =>
      _t.request('POST', '/database/collections',
          (v) => ManagementOperation(managementObject(v)),
          body: spec.toJson(), options: options);

  /// Executes an approved deletion command with disclosed impact.
  Future<ManagementResult<ManagementOperation>> delete(String id,
          {required String confirmationName,
          required ManagementMutationOptions options}) =>
      _t.request('DELETE', '/database/collections/${managementId(id)}',
          (v) => ManagementOperation(managementObject(v)),
          body: {'mode': 'soft_delete', 'confirmation_name': confirmationName},
          options: options);

  /// Executes approved tombstone recovery with deny-live initialization.
  Future<ManagementResult<ManagementOperation>> restore(String id,
          {required String tombstoneRevision,
          required ManagementMutationOptions options}) =>
      _t.request('POST', '/database/collections/${managementId(id)}/restore',
          (v) => ManagementOperation(managementObject(v)),
          body: {'tombstone_revision': tombstoneRevision}, options: options);
}

/// Typed control-plane rules.
class ManagementRules {
  /// Creates this typed control-plane value or project-bound module.
  ManagementRules(this._t);
  final ManagementTransport _t;

  /// Lists authorized metadata with bounded cursor pagination.
  Future<ManagementResult<ManagementPage<ManagementRule>>> list(
          {String? scope,
          String? cursor,
          int? limit,
          ManagementReadOptions? options}) =>
      _t.request(
          'GET',
          '/database/rules',
          (v) =>
              ManagementPage.fromJson(managementObject(v), ManagementRule.new),
          query: {
            ..._pageQuery(cursor, limit),
            if (scope != null) 'scope': scope
          },
          options: options);

  /// Reads the selected project resource and returns its ETag.
  Future<ManagementResult<ManagementRule>> get(String scope,
          {String? revision, ManagementReadOptions? options}) =>
      _t.request('GET', '/database/rules/${managementScope(scope)}',
          (v) => ManagementRule(managementObject(v)),
          query: {if (revision != null) 'revision': revision},
          options: options);

  /// Requests Core semantic validation without applying infrastructure.
  Future<ManagementResult<ManagementValidation>> validate(
          ManagementRuleDraft draft,
          {ManagementConfiguration? configuration}) =>
      _t.request('POST', '/database/rules/validate',
          (v) => ManagementValidation(managementObject(v)),
          body: {
            ...draft.toJson(),
            if (configuration != null) 'configuration': configuration.toJson()
          });

  /// Executes an exactly approved create command; returns an operation handle.
  Future<ManagementResult<ManagementOperation>> create(
          ManagementRuleDraft draft, ManagementMutationOptions options) =>
      _t.request('POST', '/database/rules',
          (v) => ManagementOperation(managementObject(v)),
          body: draft.toJson(), options: options);

  /// Executes an exactly approved update; does not create owner approval.
  Future<ManagementResult<ManagementOperation>> update(String scope,
          ManagementRuleSpec rules, ManagementMutationOptions options) =>
      saveDraft(scope, rules, options);

  /// Appends an approved draft change without deploying it live.
  Future<ManagementResult<ManagementOperation>> saveDraft(String scope,
          ManagementRuleSpec rules, ManagementMutationOptions options) =>
      _t.request('PUT', '/database/rules/${managementScope(scope)}/draft',
          (v) => ManagementOperation(managementObject(v)),
          body: {'rules': rules.toJson()}, options: options);

  /// Deploys the exact approved draft revision.
  Future<ManagementResult<ManagementOperation>> deploy(String scope,
          String draftRevision, ManagementMutationOptions options) =>
      _t.request('POST', '/database/rules/${managementScope(scope)}/deploy',
          (v) => ManagementOperation(managementObject(v)),
          body: {'draft_revision': draftRevision}, options: options);

  /// Executes an approved deletion command with disclosed impact.
  Future<ManagementResult<ManagementOperation>> delete(
          String scope, ManagementMutationOptions options) =>
      _t.request('DELETE', '/database/rules/${managementScope(scope)}',
          (v) => ManagementOperation(managementObject(v)),
          options: options);

  /// Reads immutable metadata history; never application document contents.
  Future<ManagementResult<ManagementPage<ManagementRecord>>> history(
          String scope,
          {String? cursor,
          int? limit,
          ManagementReadOptions? options}) =>
      _t.request(
          'GET', '/database/rules/${managementScope(scope)}/history', _records,
          query: _pageQuery(cursor, limit), options: options);

  /// Prepares or executes the scoped rollback contract; fresh owner approval is required.
  Future<ManagementResult<ManagementOperation>> rollback(String scope,
          String targetRevision, ManagementMutationOptions options) =>
      _t.request('POST', '/database/rules/${managementScope(scope)}/rollback',
          (v) => ManagementOperation(managementObject(v)),
          body: {'target_revision': targetRevision}, options: options);
}

/// Typed control-plane indexes.
class ManagementIndexes {
  /// Creates this typed control-plane value or project-bound module.
  ManagementIndexes(this._t);
  final ManagementTransport _t;

  /// Lists authorized metadata with bounded cursor pagination.
  Future<ManagementResult<ManagementPage<ManagementIndex>>> list(
          {String? collectionId,
          String? state,
          String? cursor,
          int? limit,
          ManagementReadOptions? options}) =>
      _t.request(
          'GET',
          '/database/indexes',
          (v) =>
              ManagementPage.fromJson(managementObject(v), ManagementIndex.new),
          query: {
            ..._pageQuery(cursor, limit),
            if (collectionId != null) 'collection_id': collectionId,
            if (state != null) 'state': state
          },
          options: options);

  /// Reads the selected project resource and returns its ETag.
  Future<ManagementResult<ManagementIndex>> get(String id,
          {ManagementReadOptions? options}) =>
      _t.request('GET', '/database/indexes/${managementId(id)}',
          (v) => ManagementIndex(managementObject(v)),
          options: options);

  /// Requests Core semantic validation without applying infrastructure.
  Future<ManagementResult<ManagementValidation>> validate(
          ManagementIndexSpec spec) =>
      _t.request('POST', '/database/indexes/validate',
          (v) => ManagementValidation(managementObject(v)),
          body: spec.toJson());

  /// Executes an exactly approved create command; returns an operation handle.
  Future<ManagementResult<ManagementOperation>> create(
          ManagementIndexSpec spec, ManagementMutationOptions options) =>
      _t.request('POST', '/database/indexes',
          (v) => ManagementOperation(managementObject(v)),
          body: spec.toJson(), options: options);

  /// Executes an approved deletion command with disclosed impact.
  Future<ManagementResult<ManagementOperation>> delete(
          String id, ManagementMutationOptions options) =>
      _t.request('DELETE', '/database/indexes/${managementId(id)}',
          (v) => ManagementOperation(managementObject(v)),
          options: options);

  /// Changes approved TTL state; recurring deletion authority is managed by Core.
  Future<ManagementResult<ManagementOperation>> updateTtl(String id,
          ManagementTtlSpec spec, ManagementMutationOptions options) =>
      _t.request('PATCH', '/database/indexes/${managementId(id)}/ttl',
          (v) => ManagementOperation(managementObject(v)),
          body: spec.toJson(), options: options);

  /// Transport or Core outcome; request acceptance is not operation completion.
  Future<ManagementResult<ManagementIndexStatus>> status(String id,
          {ManagementReadOptions? options}) =>
      _t.request('GET', '/database/indexes/${managementId(id)}/status',
          (v) => ManagementIndexStatus(managementObject(v)),
          options: options);

  /// Requests an approved physical rebuild of the expected generation.
  Future<ManagementResult<ManagementOperation>> rebuild(String id,
          String expectedGeneration, ManagementMutationOptions options) =>
      _t.request('POST', '/database/indexes/${managementId(id)}/rebuild',
          (v) => ManagementOperation(managementObject(v)),
          body: {'expected_generation': expectedGeneration}, options: options);
}

/// Typed control-plane policies.
class ManagementPolicies {
  /// Creates this typed control-plane value or project-bound module.
  ManagementPolicies(this._t);
  final ManagementTransport _t;

  /// Lists authorized metadata with bounded cursor pagination.
  Future<ManagementResult<ManagementPage<ManagementPolicy>>> list(
          {String? cursor, int? limit, ManagementReadOptions? options}) =>
      _t.request(
          'GET',
          '/policies',
          (v) => ManagementPage.fromJson(
              managementObject(v), ManagementPolicy.new),
          query: _pageQuery(cursor, limit),
          options: options);

  /// Reads the selected project resource and returns its ETag.
  Future<ManagementResult<ManagementPolicy>> get(ManagementPolicyName name,
          {ManagementReadOptions? options}) =>
      _t.request('GET', '/policies/${name.wire}',
          (v) => ManagementPolicy(managementObject(v)),
          options: options);

  /// Requests Core semantic validation without applying infrastructure.
  Future<ManagementResult<ManagementValidation>> validate(
          ManagementPolicyName name, Object expression,
          {ManagementConfiguration? configuration}) =>
      _t.request('POST', '/policies/validate',
          (v) => ManagementValidation(managementObject(v)),
          body: {
            'name': name.wire,
            'expression': expression,
            if (configuration != null) 'configuration': configuration.toJson()
          });

  /// Executes an exactly approved update; does not create owner approval.
  Future<ManagementResult<ManagementOperation>> update(
          ManagementPolicyName name,
          Object expression,
          ManagementMutationOptions options) =>
      _t.request('PUT', '/policies/${name.wire}',
          (v) => ManagementOperation(managementObject(v)),
          body: {'expression': expression}, options: options);

  /// Executes an approved reset to the disclosed Core policy default.
  Future<ManagementResult<ManagementOperation>> reset(
          ManagementPolicyName name, ManagementMutationOptions options) =>
      _t.request('DELETE', '/policies/${name.wire}',
          (v) => ManagementOperation(managementObject(v)),
          options: options);
}

/// Typed control-plane security enforcement.
class ManagementSecurityEnforcement {
  /// Creates this typed control-plane value or project-bound module.
  ManagementSecurityEnforcement(this._t);
  final ManagementTransport _t;

  /// Reads the selected project resource and returns its ETag.
  Future<ManagementResult<ManagementEnforcement>> get(
          {ManagementReadOptions? options}) =>
      _t.request('GET', '/security/enforcement',
          (v) => ManagementEnforcement(managementObject(v)),
          options: options);

  /// Executes an exactly approved update; does not create owner approval.
  Future<ManagementResult<ManagementOperation>> update(
          ManagementEnforcementSpec spec, ManagementMutationOptions options) =>
      _t.request('PUT', '/security/enforcement',
          (v) => ManagementOperation(managementObject(v)),
          body: spec.toJson(), options: options);
}

/// Typed control-plane would deny.
class ManagementWouldDeny {
  /// Creates this typed control-plane value or project-bound module.
  ManagementWouldDeny(this._t);
  final ManagementTransport _t;

  /// Lists authorized metadata with bounded cursor pagination.
  Future<ManagementResult<ManagementPage<ManagementWouldDenyBucket>>> list(
          {String? from,
          String? to,
          String? service,
          ManagementPolicyName? policy,
          String? cursor,
          int? limit,
          ManagementReadOptions? options}) =>
      _t.request(
          'GET',
          '/security/would-deny',
          (v) => ManagementPage.fromJson(
              managementObject(v), ManagementWouldDenyBucket.new),
          query: {
            ..._pageQuery(cursor, limit),
            if (from != null) 'from': from,
            if (to != null) 'to': to,
            if (service != null) 'service': service,
            if (policy != null) 'policy': policy.wire
          },
          options: options);

  /// Reads would-deny aggregates with their observation limits.
  Future<ManagementResult<ManagementWouldDenySummary>> summary(
          {String? from, String? to, ManagementReadOptions? options}) =>
      _t.request('GET', '/security/would-deny/summary',
          (v) => ManagementWouldDenySummary(managementObject(v)),
          query: {if (from != null) 'from': from, if (to != null) 'to': to},
          options: options);
}

/// Typed control-plane configuration client.
class ManagementConfigurationClient {
  /// Creates this typed control-plane value or project-bound module.
  ManagementConfigurationClient(this._t);
  final ManagementTransport _t;

  /// Discovers authorized capabilities and project configuration metadata.
  Future<ManagementResult<ManagementDiscovery>> discover(
          {String? domains, ManagementReadOptions? options}) =>
      _t.request('GET', '/configuration',
          (v) => ManagementDiscovery(managementObject(v)),
          query: {if (domains != null) 'domains': domains}, options: options);

  /// Exports authorized desired-state metadata without credentials or documents.
  Future<ManagementResult<ManagementConfiguration>> pull(
          {String? domains, ManagementReadOptions? options}) =>
      _t.request('GET', '/configuration/export',
          (v) => ManagementConfiguration(managementObject(v)),
          query: {if (domains != null) 'domains': domains}, options: options);

  /// Requests Core semantic validation without applying infrastructure.
  Future<ManagementResult<ManagementValidation>> validate(
      ManagementConfiguration configuration) {
    _project(configuration);
    return _t.request('POST', '/configuration/validate',
        (v) => ManagementValidation(managementObject(v)),
        body: configuration.toJson());
  }

  /// Prepares changes or fresh cleanup-only recovery without applying it.
  /// Recovery contains only baseRevision and recoveryOperationId; it never
  /// replays prior commands and requires new owner approval through Core.
  Future<ManagementResult<ManagementPlan>> plan(
      {ManagementConfiguration? configuration,
      List<ManagementCommandRequest>? commands,
      required String baseRevision,
      String? recoveryOperationId,
      ManagementWorkflowOptions? options}) {
    final recovery = recoveryOperationId != null;
    if (recovery && (configuration != null || commands != null)) {
      throw const ManagementValidationError('RECOVERY_MUST_BE_CLEANUP_ONLY');
    }
    if (!recovery && ((configuration == null) == (commands == null))) {
      throw const ManagementValidationError('VALIDATION_FAILED');
    }
    if (configuration != null) _project(configuration);
    return _t.request('POST', '/configuration/plans',
        (v) => ManagementPlan(managementObject(v)),
        body: {
          if (configuration != null) 'configuration': configuration.toJson(),
          if (commands != null)
            'commands': commands.map((command) => command.toJson()).toList(),
          'base_revision': baseRevision,
          if (recoveryOperationId != null)
            'recovery_operation_id': managementUuid(recoveryOperationId)
        },
        options: options);
  }

  /// Reads the exact stored plan before owner confirmation.
  Future<ManagementResult<ManagementPlan>> getPlan(String planId,
          {ManagementReadOptions? options}) =>
      _t.request('GET', '/configuration/plans/${managementId(planId)}',
          (v) => ManagementPlan(managementObject(v)),
          options: options);

  /// Redeems owner-confirmed receipt; never grants self-approval.
  Future<ManagementResult<ManagementApproval>> approve(String planId,
          {required String digest, required String receiptId}) =>
      _t.request(
          'POST',
          '/configuration/plans/${managementId(planId)}/approvals',
          (v) => ManagementApproval(managementObject(v)),
          body: {'digest': digest, 'receipt_id': receiptId});

  /// Retrieves an existing owner-confirmed approval; never creates it.
  Future<ManagementResult<ManagementApprovalStatus>> getApproval(String planId,
          {ManagementReadOptions? options}) =>
      _t.request('GET', '/configuration/plans/${managementId(planId)}/approval',
          (v) => ManagementApprovalStatus(managementObject(v)),
          options: options);

  /// Applies the exact approved plan with project CAS and idempotency.
  Future<ManagementResult<ManagementOperation>> apply(
      String planId, String approvalId, ManagementWorkflowOptions options) {
    if (options.idempotencyKey == null || options.ifMatch == null) {
      throw const ManagementValidationError('PRECONDITION_REQUIRED');
    }
    return _t.request(
        'POST',
        '/configuration/plans/${managementId(planId)}/apply',
        (v) => ManagementOperation(managementObject(v)),
        body: {'approval_id': managementUuid(approvalId)},
        options: options);
  }

  /// Checks configuration convergence; does not execute application/provider flows.
  Future<ManagementResult<ManagementVerification>> verify(String expectedDigest,
          {String? operationId}) =>
      _t.request('POST', '/configuration/verify',
          (v) => ManagementVerification(managementObject(v)),
          body: {
            'expected_digest': expectedDigest,
            if (operationId != null) 'operation_id': managementUuid(operationId)
          });

  /// Reads immutable metadata history; never application document contents.
  Future<ManagementResult<ManagementPage<ManagementRecord>>> history(
          {String? cursor, int? limit, ManagementReadOptions? options}) =>
      _t.request('GET', '/configuration/history', _records,
          query: _pageQuery(cursor, limit), options: options);

  /// Prepares or executes the scoped rollback contract; fresh owner approval is required.
  Future<ManagementResult<ManagementPlan>> rollback(
          String targetRevision, String baseRevision,
          {ManagementWorkflowOptions? options}) =>
      _t.request('POST', '/configuration/rollback',
          (v) => ManagementPlan(managementObject(v)),
          body: {
            'target_revision': targetRevision,
            'base_revision': baseRevision
          },
          options: options);
  void _project(ManagementConfiguration configuration) {
    if (configuration.projectId != _t.projectId) {
      throw const ManagementValidationError('PROJECT_SCOPE_DENIED');
    }
    final collections = configuration.fields['collections'];
    if (collections is List) {
      for (final declaration in collections) {
        if (declaration is Map &&
            declaration.containsKey('adopt_rule_head_revision')) {
          final revision = declaration['adopt_rule_head_revision'];
          if (revision is! String) {
            throw const ManagementValidationError('VALIDATION_FAILED');
          }
          // Reuse typed serialization; Core remains authoritative for path,
          // exact existing rule head, authorization and approval semantics.
          ManagementCollectionSpec(path: '', adoptRuleHeadRevision: revision)
              .toJson();
        }
      }
    }
  }
}

/// Typed control-plane operations.
class ManagementOperations {
  /// Creates this typed control-plane value or project-bound module.
  ManagementOperations(this._t);
  final ManagementTransport _t;

  /// Reads the selected project resource and returns its ETag.
  Future<ManagementResult<ManagementOperation>> get(String id,
          {ManagementReadOptions? options}) =>
      _t.request('GET', '/operations/${managementId(id)}',
          (v) => ManagementOperation(managementObject(v)),
          options: options);

  /// Requests best-effort cancellation; does not undo completed steps.
  Future<ManagementResult<ManagementOperation>> cancel(String id, String reason,
          {ManagementWorkflowOptions? options}) =>
      _t.request('POST', '/operations/${managementId(id)}/cancel',
          (v) => ManagementOperation(managementObject(v)),
          body: {'reason': reason}, options: options);
}

/// Typed control-plane audit.
class ManagementAudit {
  /// Creates this typed control-plane value or project-bound module.
  ManagementAudit(this._t);
  final ManagementTransport _t;

  /// Lists authorized metadata with bounded cursor pagination.
  Future<ManagementResult<ManagementPage<ManagementRecord>>> list(
          {String? from,
          String? to,
          String? actor,
          String? resource,
          String? cursor,
          int? limit,
          ManagementReadOptions? options}) =>
      _t.request('GET', '/audit', _records,
          query: {
            ..._pageQuery(cursor, limit),
            if (from != null) 'from': from,
            if (to != null) 'to': to,
            if (actor != null) 'actor': actor,
            if (resource != null) 'resource': resource
          },
          options: options);
}

/// Typed control-plane authorization.
class ManagementAuthorization {
  /// Creates this typed control-plane value or project-bound module.
  ManagementAuthorization(this._t);
  final ManagementTransport _t;

  /// Starts device authorization without infrastructure authority.
  Future<ManagementResult<ManagementDeviceAuthorization>> start(
          {required List<String> requestedScopes,
          required String clientLabel,
          required String codeChallenge}) =>
      _t.request('POST', '/authorizations',
          (v) => ManagementDeviceAuthorization(managementObject(v)),
          body: {
            'project_id': _t.projectId,
            'requested_scopes': requestedScopes,
            'client_label': clientLabel,
            'code_challenge': codeChallenge
          },
          auth: false,
          global: true);

  /// Exchanges the approved one-time device secret and PKCE verifier.
  Future<ManagementResult<ManagementToken>> complete(
          {required String deviceCode, required String codeVerifier}) =>
      _complete({
        'grant_type': 'device',
        'device_code': deviceCode,
        'code_verifier': codeVerifier
      });

  /// Exchanges a scoped CI principal for a short-lived management grant.
  Future<ManagementResult<ManagementToken>> clientCredentials(
          {required String principalId,
          required String clientSecret,
          required List<String> scopes}) =>
      _complete({
        'grant_type': 'client_credentials',
        'principal_id': managementUuid(principalId),
        'client_secret': clientSecret,
        'scopes': scopes
      });
  Future<ManagementResult<ManagementToken>> _complete(
      ManagementJson request) async {
    final result = await _t.request(
        'POST', '/token', (v) => ManagementToken(managementObject(v)),
        body: request, auth: false, global: true);
    if (result.data.projectId != _t.projectId) {
      throw const ManagementAuthenticationError('PROJECT_SCOPE_DENIED');
    }
    return result;
  }

  /// Revokes the current management grant.
  Future<ManagementResult<void>> revoke() =>
      _t.request<void>('POST', '/revoke', (_) {}, global: true);
}

/// Typed control-plane database.
class ManagementDatabase {
  /// Creates this typed control-plane value or project-bound module.
  ManagementDatabase(ManagementTransport t)
      : collections = ManagementCollections(t),
        rules = ManagementRules(t),
        indexes = ManagementIndexes(t);

  /// Canonical collections value used by the control-plane contract.
  final ManagementCollections collections;

  /// Canonical rules value used by the control-plane contract.
  final ManagementRules rules;

  /// Canonical indexes value used by the control-plane contract.
  final ManagementIndexes indexes;
}

/// Typed control-plane security.
class ManagementSecurity {
  /// Creates this typed control-plane value or project-bound module.
  ManagementSecurity(ManagementTransport t)
      : enforcement = ManagementSecurityEnforcement(t),
        wouldDeny = ManagementWouldDeny(t);

  /// Canonical enforcement value used by the control-plane contract.
  final ManagementSecurityEnforcement enforcement;

  /// Canonical would deny value used by the control-plane contract.
  final ManagementWouldDeny wouldDeny;
}

/// Control plane for trusted IO tooling, separate from ordinary Superso runtime.
/// Never embed management credentials in distributed Flutter/desktop applications.
class SupersoManagement {
  /// Creates this typed control-plane value or project-bound module.
  factory SupersoManagement(
          {required String baseUrl,
          required String projectId,
          required ManagementCredentialProvider credentialProvider,
          Duration timeout = const Duration(seconds: 30),
          ManagementSender? sender}) =>
      SupersoManagement._(ManagementTransport(
          baseUrl: baseUrl,
          projectId: projectId,
          credentialProvider: credentialProvider,
          timeout: timeout,
          sender: sender));
  SupersoManagement._(ManagementTransport t)
      : database = ManagementDatabase(t),
        policies = ManagementPolicies(t),
        security = ManagementSecurity(t),
        configuration = ManagementConfigurationClient(t),
        operations = ManagementOperations(t),
        audit = ManagementAudit(t),
        authorization = ManagementAuthorization(t);

  /// Canonical database value used by the control-plane contract.
  final ManagementDatabase database;

  /// Canonical policies value used by the control-plane contract.
  final ManagementPolicies policies;

  /// Canonical security value used by the control-plane contract.
  final ManagementSecurity security;

  /// Canonical configuration value used by the control-plane contract.
  final ManagementConfigurationClient configuration;

  /// Canonical operations value used by the control-plane contract.
  final ManagementOperations operations;

  /// Canonical audit value used by the control-plane contract.
  final ManagementAudit audit;

  /// Canonical authorization value used by the control-plane contract.
  final ManagementAuthorization authorization;
}
