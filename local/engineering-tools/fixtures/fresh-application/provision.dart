import 'dart:convert';
import 'package:superso_flutter_sdk/superso_management.dart';

Future<ManagementPlan> plan(SupersoManagement tool, String path) async {
  final discovery = (await tool.configuration.discover()).data;
  final current = (await tool.configuration.pull()).data;
  final baseline = current.fields['baseline'];
  if (discovery.projectId != current.projectId ||
      baseline is! Map ||
      baseline['project_revision'] is! String) {
    throw StateError('Could not establish the project and its baseline.');
  }
  final collections = current.fields['collections'] as List? ?? const [];
  final rules = current.fields['rules'] as List? ?? const [];
  final scope = 'ref:$path';
  if (collections.any((entry) => entry['path'] == path) ||
      rules.any((entry) => entry['scope'] == scope)) {
    throw StateError('Choose a new collection path.');
  }
  final desired = ManagementConfiguration({
    ...current.fields,
    'collections': [
      ...collections,
      {'path': path},
    ],
    'rules': [
      ...rules,
      {
        'scope': scope,
        'deploy': true,
        'rules': {
          'create': 'auth',
          'read': 'owner',
          'write': 'auth',
          'update': 'owner',
          'delete': 'owner',
          'list': false,
        },
      },
    ],
  });
  if (!(await tool.configuration.validate(desired)).data.valid) {
    throw StateError('Core rejected the notes configuration.');
  }
  return (await tool.configuration.plan(
    configuration: desired,
    baseRevision: baseline['project_revision'] as String,
  )).data;
}

bool _current(ManagementRecord record) =>
    DateTime.tryParse(
      record.optionalString('expires_at') ?? '',
    )?.isAfter(DateTime.now()) ==
    true;

Future<ManagementOperation> apply(
  SupersoManagement tool,
  ManagementPlan plan,
  ManagementApproval approval,
  String idempotencyKey,
) async {
  if (approval.planId != plan.id ||
      approval.digest != plan.digest ||
      !_current(plan) ||
      !_current(approval) ||
      idempotencyKey.trim().isEmpty) {
    throw StateError(
      'A matching unexpired owner approval and key are required.',
    );
  }
  final accepted = (await tool.configuration.apply(
    plan.id,
    approval.id,
    ManagementWorkflowOptions(
      idempotencyKey: idempotencyKey,
      ifMatch: jsonEncode(plan.baseRevision),
    ),
  )).data;
  for (var i = 0; i < 120; i++) {
    final operation = (await tool.operations.get(accepted.id)).data;
    if (operation.id != accepted.id || operation.planId != plan.id) {
      throw StateError(
        'The observed operation did not match the applied plan.',
      );
    }
    if (operation.state == 'succeeded') return operation;
    if (const {
      'failed',
      'cancelled',
      'recovery_required',
    }.contains(operation.state)) {
      throw StateError(
        'Operation ${operation.id} ended in ${operation.state}.',
      );
    }
    if (i < 119) await Future<void>.delayed(const Duration(seconds: 1));
  }
  throw StateError('Observation expired for operation ${accepted.id}.');
}
