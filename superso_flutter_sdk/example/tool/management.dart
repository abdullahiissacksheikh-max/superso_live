/// SOURCE-ONLY UNRELEASED example helpers, not additional SDK APIs.
/// Requires the local candidate superso_management.dart entrypoint, not registry
/// 0.7.0. Trusted Dart IO tooling only; never put this code/grant in a Flutter app.
/// Importing this file performs no network requests or credential acquisition.
library;

import 'dart:convert';
import 'package:superso_flutter_sdk/superso_management.dart';

SupersoManagement createManagementTool({
  required String baseUrl,
  required String projectId,
  required ManagementCredentialProvider credentialProvider,
}) =>
    SupersoManagement(
      baseUrl: baseUrl,
      projectId: projectId,
      credentialProvider: credentialProvider,
    );

/// Keep the baseline from the original pull; never silently rebase desired state.
Future<ManagementPlan> prepareConfiguration(
  SupersoManagement tool,
  ManagementConfiguration desired,
) async {
  final baseline = desired.fields['baseline'];
  if (baseline is! Map || baseline['project_revision'] is! String) {
    throw StateError('Pull a baseline before editing desired state.');
  }
  final validation = (await tool.configuration.validate(desired)).data;
  if (!validation.valid) {
    throw StateError(
        'Infrastructure validation failed; inspect safe diagnostics.');
  }
  return (await tool.configuration.plan(
    configuration: desired,
    baseRevision: baseline['project_revision'] as String,
  ))
      .data;
}

Future<String> _currentRevision(SupersoManagement tool) async {
  final current = (await tool.configuration.pull()).data;
  final baseline = current.fields['baseline'];
  if (baseline is! Map || baseline['project_revision'] is! String) {
    throw StateError('Core did not return a project baseline.');
  }
  // Preserve exported base_url even when test transport uses loopback.
  return baseline['project_revision'] as String;
}

/// Prepare only; owner confirmation and apply remain separate calls.
Future<ManagementPlan> prepareIndex(
  SupersoManagement tool,
  ManagementIndexSpec index,
) async =>
    (await tool.configuration.plan(
      baseRevision: await _currentRevision(tool),
      commands: [
        ManagementCommandRequest(
          method: ManagementCommandMethod.post,
          route: '/database/indexes',
          expectedRevision: '0',
          spec: index.toJson(),
        )
      ],
    ))
        .data;

/// Plan 1: restore only, retaining deny-live rules and no index rebuild.
Future<ManagementPlan> prepareRestore(
  SupersoManagement tool,
  String collectionId,
  String tombstoneRevision,
) async =>
    (await tool.configuration.plan(
      baseRevision: await _currentRevision(tool),
      commands: [
        ManagementCommandRequest(
          method: ManagementCommandMethod.post,
          route:
              '/database/collections/${Uri.encodeComponent(collectionId)}/restore',
          expectedRevision: tombstoneRevision,
          spec: {'tombstone_revision': tombstoneRevision},
        )
      ],
    ))
        .data;

/// Open this on the matching candidate dashboard; never POST owner APIs here.
String ownerConfirmationPath(String projectId, String planId) =>
    '/dashboard/projects/${Uri.encodeComponent(projectId)}/management/plans/${Uri.encodeComponent(planId)}';

/// Reads a separate owner's existing decision; null means no approval yet.
Future<ManagementApproval?> readOwnerApproval(
  SupersoManagement tool,
  String planId,
) async =>
    (await tool.configuration.getApproval(planId)).data.approval;

bool _future(ManagementRecord record) {
  final raw = record.optionalString('expires_at');
  final expiry = raw == null ? null : DateTime.tryParse(raw);
  return expiry != null && expiry.isAfter(DateTime.now());
}

/// Caller retains/reuses applyIdempotencyKey after uncertain responses. This
/// function never retries, approves, changes that key or replaces the plan.
Future<ManagementOperation> applyConfirmedPlan(
  SupersoManagement tool,
  ManagementPlan plan,
  ManagementApproval approval,
  String applyIdempotencyKey,
) async {
  if (approval.planId != plan.id ||
      approval.digest != plan.digest ||
      !_future(plan) ||
      !_future(approval)) {
    throw StateError('A matching unexpired owner approval is required.');
  }
  return (await tool.configuration.apply(
    plan.id,
    approval.id,
    ManagementWorkflowOptions(
      idempotencyKey: applyIdempotencyKey,
      ifMatch: jsonEncode(plan.baseRevision),
    ),
  ))
      .data;
}

/// Observes failure/recovery as terminal outcomes too; never retries apply.
Future<ManagementOperation> observeOperation(
  SupersoManagement tool,
  String operationId, {
  int maxReads = 120,
  Duration interval = const Duration(seconds: 1),
}) async {
  if (maxReads < 1 ||
      maxReads > 300 ||
      interval.isNegative ||
      interval > const Duration(seconds: 30)) {
    throw ArgumentError('Choose bounded observation options.');
  }
  for (var attempt = 0; attempt < maxReads; attempt++) {
    final operation = (await tool.operations.get(operationId)).data;
    if (const ['succeeded', 'failed', 'cancelled', 'recovery_required']
        .contains(operation.state)) {
      return operation;
    }
    if (attempt + 1 < maxReads) await Future<void>.delayed(interval);
  }
  throw StateError(
      'Observation ended without a terminal outcome; inspect the same operation.');
}

/// Fresh cleanup-only plan and new approval; never replay the original commands.
Future<ManagementPlan> prepareCleanup(
  SupersoManagement tool,
  String priorOperationId,
) async =>
    (await tool.configuration.plan(
      baseRevision: await _currentRevision(tool),
      recoveryOperationId: priorOperationId,
    ))
        .data;

/// Keep identical filters/limit on subsequent pages; Core binds the opaque cursor.
Future<ManagementResult<ManagementPage<ManagementRecord>>> readFilteredAudit(
  SupersoManagement tool, {
  required String from,
  required String to,
  String? actor,
  String? resource,
  String? cursor,
  int? limit,
}) =>
    tool.audit.list(
      from: from,
      to: to,
      actor: actor,
      resource: resource,
      cursor: cursor,
      limit: limit,
    );
