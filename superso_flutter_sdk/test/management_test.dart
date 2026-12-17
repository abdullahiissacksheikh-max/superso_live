import 'dart:convert';
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
import 'package:superso_flutter_sdk/superso_management.dart';

const p = '11111111-1111-4111-8111-111111111111';
const i = '22222222-2222-4222-8222-222222222222';
const a = '33333333-3333-4333-8333-333333333333';
const k = '44444444-4444-4444-8444-444444444444';
const mutation = ManagementMutationOptions(
    planId: i, approvalId: a, idempotencyKey: k, ifMatch: '"9007199254740993"');
const rules = ManagementRuleSpec(read: false, write: false);
const index = ManagementIndexSpec(
    collectionId: i,
    name: 'by-name',
    indexType: ManagementIndexType.singleField,
    fields: [
      ManagementIndexField(
          field: 'name',
          type: ManagementFieldType.string,
          order: ManagementIndexOrder.asc)
    ]);
final configuration = ManagementConfiguration({
  'schema': 'superso.infrastructure/v1',
  'project_id': p,
  'base_url': 'https://api.test/v1'
});

class Fixture {
  Fixture({this.status = 200, this.errorCode = 'VERSION_CONFLICT', this.body})
      : calls = [];
  final List<ManagementHttpRequest> calls;
  final int status;
  final String errorCode;
  final ManagementJson? body;
  SupersoManagement client({String project = p, DateTime? expiresAt}) =>
      SupersoManagement(
          baseUrl: 'https://api.test/v1',
          projectId: p,
          credentialProvider: () => ManagementCredential(
              accessToken: 'fixture-management-grant',
              projectId: project,
              expiresAt: expiresAt),
          sender: (request) async {
            calls.add(request);
            return ManagementHttpResponse(
                status: status,
                headers: {
                  'etag': '"9007199254740993"',
                  'x-request-id': 'fixture-request',
                  'retry-after': '5'
                },
                body: jsonEncode({
                  'success': status < 400,
                  'data': body ??
                      {
                        'items': [],
                        'next_cursor': null,
                        'project_revision': '9007199254740993',
                        'operation_id': i,
                        'plan_id': i,
                        'project_id': p
                      },
                  if (status >= 400)
                    'error': {
                      'code': errorCode,
                      'message': 'fixture-management-grant',
                      'details': {
                        'token': 'fixture-management-grant',
                        'paths': ['rules.read']
                      }
                    }
                }));
          });
}

class Vector {
  Vector(this.method, this.path, this.call, [this.body]);
  final String method, path;
  final Future<Object?> Function() call;
  final Object? body;
}

void main() {
  test('would-deny summary reports counts, bounds and coverage', () async {
    final response = await Fixture(body: {
      'project_revision': '9007199254740993',
      'from': '2026-12-01',
      'to': '2026-12-02',
      'totals': [
        {'policy': 'storage.write', 'count': 2}
      ],
      'coverage': {
        'best_effort': true,
        'request_logs': false,
        'tested_flows': <String>[],
        'limitations': ['aggregate only']
      }
    })
        .client()
        .security
        .wouldDeny
        .summary(from: '2026-12-01', to: '2026-12-02');
    final view = response.data;
    expect([view.from, view.to, view.projectRevision],
        ['2026-12-01', '2026-12-02', '9007199254740993']);
    expect([view.totals.single.policy, view.totals.single.count],
        ['storage.write', 2]);
    expect(view.coverage.bestEffort, isTrue);
    expect(view.coverage.requestLogs, isFalse);
    expect(view.coverage.testedFlows, isEmpty);
    expect(view.coverage.limitations, ['aggregate only']);
  });
  test(
      'enforcement reads preserve per-service timestamps and implicit defaults',
      () async {
    const stamp = '2026-12-12T10:15:30.123456Z';
    final response = await Fixture(body: {
      'revision': '7',
      'service_updated_at': {'storage': stamp, 'ai': null},
    }).client().security.enforcement.get();
    final updates = response.data.serviceUpdatedAt!;
    expect(updates['storage'], stamp);
    expect(updates.containsKey('ai'), isTrue);
    expect(updates['ai'], isNull);
    expect(updates.containsKey('notifications'), isFalse);
    final older = await Fixture(body: {'revision': '7'})
        .client()
        .security
        .enforcement
        .get();
    expect(older.data.serviceUpdatedAt, isNull);
  });

  test('recovery plan and physical outcome fields match Core reads', () async {
    final plan = await Fixture(body: {
      'id': i,
      'project_id': p,
      'digest': 'fixture',
      'base_revision': '7',
      'commands': [],
      'impact': {},
      'status': 'prepared',
      'recovery_operation_id': a
    }).client().configuration.getPlan(i);
    expect(plan.data.recoveryOperationId, a);
    expect(
        (await Fixture(body: {'id': i, 'status': 'prepared'})
                .client()
                .configuration
                .getPlan(i))
            .data
            .recoveryOperationId,
        isNull);
    final physical = <String, Object?>{
      'id': i,
      'revision': '9007199254740993',
      'generation': '9007199254740993',
      'state': 'failed',
      'status': 'error',
      'physical_verified': false,
      'constraint_enforced': false,
      'safe_error': 'INDEX_BUILD_FAILED'
    };
    final value =
        await Fixture(body: physical).client().database.indexes.get(i);
    expect(value.data.status, 'error');
    expect(value.data.constraintEnforced, isFalse);
    expect(value.data.physicalVerified, isFalse);
    expect(value.data.safeError, 'INDEX_BUILD_FAILED');
    final progress = await Fixture(body: {
      ...physical,
      'state': 'future-state',
      'status': 'future-status'
    }).client().database.indexes.status(i);
    expect(progress.data.state, 'future-state');
    expect(progress.data.status, 'future-status');
    expect(progress.data.constraintEnforced, isFalse);
    expect(progress.data.physicalVerified, isFalse);
    expect(progress.data.safeError, 'INDEX_BUILD_FAILED');
    final ready = {
      ...physical,
      'state': 'ready',
      'status': 'ready',
      'physical_verified': true,
      'constraint_enforced': true
    }..remove('safe_error');
    final healthy = await Fixture(body: ready).client().database.indexes.get(i);
    expect(healthy.data.constraintEnforced, isTrue);
    expect(healthy.data.physicalVerified, isTrue);
    expect(healthy.data.safeError, isNull);
  });

  test('invalid validation and canonical evidence day remain safe', () async {
    final response = await Fixture(body: {
      'valid': false,
      'project_revision': '7',
      'errors': [
        {'path': 'rules', 'code': 'VALIDATION_FAILED'}
      ],
      'warnings': [],
      'dependencies': []
    })
        .client()
        .database
        .rules
        .validate(const ManagementRuleDraft(scope: 'default', rules: rules));
    expect(response.data.valid, isFalse);
    expect(response.data.digest, isEmpty);
    expect(response.data.fields.containsKey('normalized'), isFalse);
    final bucket = ManagementWouldDenyBucket({
      'day': '2026-12-11',
      'service': 'storage',
      'policy': 'storage.write',
      'count': 2
    });
    expect(bucket.day, '2026-12-11');
  });

  test('complete management wire inventory and approved preconditions',
      () async {
    final f = Fixture();
    final s = f.client();
    final vectors = <Vector>[
      Vector('GET', '/database/collections',
          () => s.database.collections.list(path: 'notes/a', limit: 1)),
      Vector('GET', '/database/collections/$i',
          () => s.database.collections.get(i)),
      Vector(
          'POST',
          '/database/collections/validate',
          () => s.database.collections
              .validate(const ManagementCollectionSpec(path: 'notes')),
          {'path': 'notes'}),
      Vector(
          'POST',
          '/database/collections',
          () => s.database.collections
              .create(const ManagementCollectionSpec(path: 'notes'), mutation),
          {'path': 'notes'}),
      Vector(
          'DELETE',
          '/database/collections/$i',
          () => s.database.collections
              .delete(i, confirmationName: 'notes', options: mutation),
          {'mode': 'soft_delete', 'confirmation_name': 'notes'}),
      Vector(
          'POST',
          '/database/collections/$i/restore',
          () => s.database.collections.restore(i,
              tombstoneRevision: '9007199254740993', options: mutation),
          {'tombstone_revision': '9007199254740993'}),
      Vector('GET', '/database/rules', () => s.database.rules.list()),
      Vector('GET', '/database/rules/default',
          () => s.database.rules.get('default', revision: '9007199254740993')),
      Vector(
          'POST',
          '/database/rules/validate',
          () => s.database.rules.validate(
              const ManagementRuleDraft(scope: 'default', rules: rules)),
          {'scope': 'default', 'rules': rules.toJson()}),
      Vector(
          'POST',
          '/database/rules',
          () => s.database.rules.create(
              const ManagementRuleDraft(scope: 'default', rules: rules),
              mutation),
          {'scope': 'default', 'rules': rules.toJson()}),
      Vector(
          'PUT',
          '/database/rules/default/draft',
          () => s.database.rules.saveDraft('default', rules, mutation),
          {'rules': rules.toJson()}),
      Vector(
          'PUT',
          '/database/rules/default/draft',
          () => s.database.rules.update('default', rules, mutation),
          {'rules': rules.toJson()}),
      Vector(
          'POST',
          '/database/rules/default/deploy',
          () =>
              s.database.rules.deploy('default', '9007199254740993', mutation),
          {'draft_revision': '9007199254740993'}),
      Vector('DELETE', '/database/rules/default',
          () => s.database.rules.delete('default', mutation)),
      Vector('GET', '/database/rules/default/history',
          () => s.database.rules.history('default')),
      Vector(
          'POST',
          '/database/rules/default/rollback',
          () => s.database.rules.rollback('default', '1', mutation),
          {'target_revision': '1'}),
      Vector('GET', '/database/indexes', () => s.database.indexes.list()),
      Vector('GET', '/database/indexes/$i', () => s.database.indexes.get(i)),
      Vector('POST', '/database/indexes/validate',
          () => s.database.indexes.validate(index), index.toJson()),
      Vector('POST', '/database/indexes',
          () => s.database.indexes.create(index, mutation), index.toJson()),
      Vector('DELETE', '/database/indexes/$i',
          () => s.database.indexes.delete(i, mutation)),
      Vector(
          'PATCH',
          '/database/indexes/$i/ttl',
          () => s.database.indexes.updateTtl(
              i,
              const ManagementTtlSpec(
                  state: ManagementTtlState.paused, graceSeconds: 86400),
              mutation),
          {'state': 'paused', 'grace_seconds': 86400}),
      Vector('GET', '/database/indexes/$i/status',
          () => s.database.indexes.status(i)),
      Vector(
          'POST',
          '/database/indexes/$i/rebuild',
          () => s.database.indexes.rebuild(i, '2', mutation),
          {'expected_generation': '2'}),
      Vector('GET', '/policies', () => s.policies.list()),
      Vector('GET', '/policies/users.read',
          () => s.policies.get(ManagementPolicyName.usersRead)),
      Vector(
          'POST',
          '/policies/validate',
          () => s.policies.validate(ManagementPolicyName.usersRead, false),
          {'name': 'users.read', 'expression': false}),
      Vector(
          'PUT',
          '/policies/users.read',
          () => s.policies
              .update(ManagementPolicyName.usersRead, false, mutation),
          {'expression': false}),
      Vector('DELETE', '/policies/users.read',
          () => s.policies.reset(ManagementPolicyName.usersRead, mutation)),
      Vector(
          'GET', '/security/enforcement', () => s.security.enforcement.get()),
      Vector(
          'PUT',
          '/security/enforcement',
          () => s.security.enforcement.update(
              const ManagementEnforcementSpec(
                  ai: ManagementEnforcementMode.enforced),
              mutation),
          {
            'services': {'ai': 'enforced'}
          }),
      Vector('GET', '/security/would-deny', () => s.security.wouldDeny.list()),
      Vector('GET', '/security/would-deny/summary',
          () => s.security.wouldDeny.summary()),
      Vector('GET', '/configuration', () => s.configuration.discover()),
      Vector('GET', '/configuration/export', () => s.configuration.pull()),
      Vector(
          'POST',
          '/configuration/validate',
          () => s.configuration.validate(configuration),
          configuration.toJson()),
      Vector(
          'POST',
          '/configuration/plans',
          () => s.configuration.plan(
              configuration: configuration, baseRevision: '9007199254740993'),
          {
            'configuration': configuration.toJson(),
            'base_revision': '9007199254740993'
          }),
      Vector(
          'POST',
          '/configuration/plans',
          () => s.configuration
              .plan(baseRevision: '9007199254740993', recoveryOperationId: i),
          {'base_revision': '9007199254740993', 'recovery_operation_id': i}),
      Vector(
          'GET', '/configuration/plans/$i', () => s.configuration.getPlan(i)),
      Vector(
          'POST',
          '/configuration/plans/$i/approvals',
          () => s.configuration.approve(i, digest: 'd', receiptId: a),
          {'digest': 'd', 'receipt_id': a}),
      Vector('GET', '/configuration/plans/$i/approval',
          () => s.configuration.getApproval(i)),
      Vector(
          'POST',
          '/configuration/plans/$i/apply',
          () => s.configuration.apply(
              i,
              a,
              const ManagementWorkflowOptions(
                  ifMatch: '"9"', idempotencyKey: k)),
          {'approval_id': a}),
      Vector(
          'POST',
          '/configuration/verify',
          () => s.configuration.verify('digest', operationId: i),
          {'expected_digest': 'digest', 'operation_id': i}),
      Vector('GET', '/configuration/history', () => s.configuration.history()),
      Vector(
          'POST',
          '/configuration/rollback',
          () => s.configuration.rollback('1', '2'),
          {'target_revision': '1', 'base_revision': '2'}),
      Vector('GET', '/operations/$i', () => s.operations.get(i)),
      Vector(
          'POST',
          '/operations/$i/cancel',
          () => s.operations.cancel(i, 'owner requested',
              options: const ManagementWorkflowOptions(ifMatch: '"1"')),
          {'reason': 'owner requested'}),
      Vector('GET', '/audit', () => s.audit.list()),
    ];
    for (final vector in vectors) {
      await vector.call();
      final request = f.calls.last;
      expect(request.method, vector.method);
      expect(request.uri.path, '/v1/management/projects/$p${vector.path}');
      expect(
          request.body == null ? null : jsonDecode(request.body!), vector.body);
      expect(
          request.headers['Authorization'], 'Bearer fixture-management-grant');
      expect(request.headers.containsKey('x-api-key'), false);
    }
    expect(f.calls.first.uri.queryParameters['path'], 'notes/a');
    expect(f.calls[3].headers['X-Superso-Plan-ID'], i);
    expect(f.calls[3].headers['Idempotency-Key'], k);
  });
  test('project binding expiry preconditions and exact exists denial',
      () async {
    final f = Fixture();
    await expectLater(f.client(project: a).configuration.discover(),
        throwsA(isA<ManagementAuthenticationError>()));
    expect(f.calls, isEmpty);
    await expectLater(
        f.client(expiresAt: DateTime.utc(2000)).configuration.discover(),
        throwsA(isA<ManagementAuthenticationError>()));
    expect(() => f.client().database.collections.get('..'),
        throwsA(isA<ManagementValidationError>()));
    final invalid = ManagementConfiguration({'project_id': a});
    expect(() => f.client().configuration.validate(invalid),
        throwsA(isA<ManagementValidationError>()));
    await expectLater(
        f.client().database.collections.create(
            const ManagementCollectionSpec(path: 'notes'),
            const ManagementMutationOptions(
                planId: i, approvalId: a, idempotencyKey: k)),
        throwsA(isA<ManagementValidationError>()));
    final page = Fixture(body: {
      'items': [
        {'id': i, 'path': 'notes'}
      ],
      'next_cursor': null,
      'project_revision': '9007199254740993'
    });
    expect(await page.client().database.collections.exists('notes'), true);
    expect(await page.client().database.collections.exists('other'), false);
    await expectLater(
        Fixture(status: 403, errorCode: 'INSUFFICIENT_SCOPE')
            .client()
            .database
            .collections
            .exists('notes'),
        throwsA(isA<ManagementPermissionError>()));
  });
  test('typed errors redaction ETags and bootstrap', () async {
    final f = Fixture(status: 409);
    try {
      await f.client().configuration.discover();
      fail('expected conflict');
    } on ManagementConflictError catch (error) {
      expect(error.code, 'VERSION_CONFLICT');
      expect(error.requestId, 'fixture-request');
      expect(error.retryAfter, '5');
      expect(error.toString().contains('fixture-management-grant'), false);
      expect(error.details, {
        'paths': ['rules.read']
      });
    }
    await expectLater(
        Fixture(status: 304)
            .client()
            .configuration
            .discover(options: const ManagementReadOptions(ifNoneMatch: '"9"')),
        throwsA(isA<ManagementNotModifiedError>()));
    final ok = await Fixture().client().configuration.discover();
    expect(ok.data.projectRevision, '9007199254740993');
    expect(ok.etag, '"9007199254740993"');
    final approval =
        ManagementApprovalStatus({'id': a, 'plan_id': i, 'digest': 'd'});
    expect(approval.approval?.id, a);
    final observed = ManagementConfiguration({
      'project_id': p,
      'observed': {'live_revision': '9007199254740993'}
    });
    expect(observed.observed, {'live_revision': '9007199254740993'});
    final auth = Fixture();
    await auth.client().authorization.start(
        requestedScopes: ['rules.read'],
        clientLabel: 'test',
        codeChallenge: 'challenge');
    await auth
        .client()
        .authorization
        .complete(deviceCode: 'fixture-device', codeVerifier: 'verifier');
    expect(auth.calls[0].uri.path, '/v1/management/authorizations');
    expect(auth.calls[1].uri.path, '/v1/management/token');
    expect(auth.calls[0].headers.containsKey('Authorization'), false);
    await auth.client().authorization.clientCredentials(
        principalId: i,
        clientSecret: 'fixture-ci-secret',
        scopes: ['rules.read']);
    expect(auth.calls[2].uri.path, '/v1/management/token');
    final revoked = Fixture(status: 204);
    await revoked.client().authorization.revoke();
    expect(revoked.calls.single.uri.path, '/v1/management/revoke');
    await auth.client().configuration.plan(commands: [
      const ManagementCommandRequest(
          id: 'create-notes',
          method: ManagementCommandMethod.post,
          route: '/database/collections',
          spec: {'path': 'notes'},
          dependencies: [])
    ], baseRevision: '1');
    final body = jsonDecode(auth.calls.last.body!) as Map<String, dynamic>;
    expect((body['commands'] as List<dynamic>).first, {
      'id': 'create-notes',
      'method': 'POST',
      'route': '/database/collections',
      'spec': {'path': 'notes'},
      'dependencies': <String>[]
    });
  });
  test('IO transport refuses redirects without forwarding bearer', () async {
    var destinationCalls = 0;
    final destination = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    final redirect = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    destination.listen((request) {
      destinationCalls++;
      request.response.statusCode = 200;
      request.response.close();
    });
    redirect.listen((request) {
      request.response.statusCode = 302;
      request.response.headers
          .set('location', 'http://127.0.0.1:${destination.port}/capture');
      request.response.close();
    });
    try {
      final client = SupersoManagement(
          baseUrl: 'http://127.0.0.1:${redirect.port}/v1',
          projectId: p,
          credentialProvider: () => const ManagementCredential(
              accessToken: 'fixture-grant', projectId: p));
      await expectLater(
          client.configuration.discover(),
          throwsA(isA<ManagementError>()
              .having((e) => e.code, 'code', 'REDIRECT_REFUSED')));
      expect(destinationCalls, 0);
    } finally {
      await redirect.close(force: true);
      await destination.close(force: true);
    }
  });
  test('cleanup recovery is explicit and rejects mixed replay before dispatch',
      () async {
    final f = Fixture();
    final s = f.client();
    await s.configuration.plan(
        baseRevision: '9007199254740993',
        recoveryOperationId: i,
        options: const ManagementWorkflowOptions(
            idempotencyKey: k, ifMatch: '"9007199254740993"'));
    expect(f.calls.length, 1);
    expect(jsonDecode(f.calls.single.body!),
        {'base_revision': '9007199254740993', 'recovery_operation_id': i});
    expect(f.calls.single.headers['Idempotency-Key'], k);
    expect(
        () => s.configuration
            .plan(baseRevision: '1', recoveryOperationId: i, commands: []),
        throwsA(isA<ManagementValidationError>()));
    expect(
        () => s.configuration.plan(
            baseRevision: '1',
            recoveryOperationId: i,
            configuration: configuration),
        throwsA(isA<ManagementValidationError>()));
    expect(() => s.configuration.plan(baseRevision: '1'),
        throwsA(isA<ManagementValidationError>()));
    expect(
        () => s.configuration
            .plan(baseRevision: '1', recoveryOperationId: 'invalid'),
        throwsA(isA<ManagementValidationError>()));
    expect(f.calls.length, 1);
  });
  test('physical operation phase is optional and does not mean success',
      () async {
    for (final phase in ['staged', 'activated', 'retired', 'recovered']) {
      final f = Fixture(body: {
        'id': i,
        'plan_id': a,
        'project_revision': '9007199254740993',
        'state': 'running',
        'phase': phase
      });
      final result = await f.client().operations.get(i);
      expect(result.data.phase, phase);
      expect(result.data.state, 'running');
      expect(f.calls.length, 1);
    }
    expect(
        ManagementOperation({
          'id': i,
          'plan_id': a,
          'project_revision': '1',
          'state': 'queued'
        }).phase,
        isNull);
    expect(
        ManagementOperation({'phase': 'future-phase'}).phase, 'future-phase');
  });
  test('optional rule-head adoption serializes canonical positive strings only',
      () async {
    for (final revision in ['1', '9007199254740993', '9223372036854775807']) {
      final f = Fixture();
      final spec = ManagementCollectionSpec(
          path: 'legacy_notes', adoptRuleHeadRevision: revision);
      await f.client().database.collections.create(spec, mutation);
      expect(jsonDecode(f.calls[0].body!),
          {'path': 'legacy_notes', 'adopt_rule_head_revision': revision});
      await f.client().database.collections.validate(spec);
      expect(jsonDecode(f.calls[1].body!), spec.toJson());
      await f.client().configuration.plan(
          configuration: ManagementConfiguration({
            ...configuration.toJson(),
            'collections': [spec.toJson()]
          }),
          baseRevision: '1');
      expect(
          ((jsonDecode(f.calls[2].body!)['configuration']['collections'])
                  as List)
              .single['adopt_rule_head_revision'],
          revision);
    }
    final f = Fixture();
    await f
        .client()
        .database
        .collections
        .create(const ManagementCollectionSpec(path: 'ordinary'), mutation);
    expect(jsonDecode(f.calls.single.body!), {'path': 'ordinary'});
    for (final revision in [
      '',
      '0',
      '00',
      '01',
      '-1',
      '+1',
      '1.0',
      '1e3',
      ' 1',
      '1 ',
      '1\n',
      '1\r',
      '9223372036854775808',
      '99999999999999999999'
    ]) {
      final spec = ManagementCollectionSpec(
          path: 'legacy_notes', adoptRuleHeadRevision: revision);
      expect(spec.toJson, throwsA(isA<ManagementValidationError>()));
      expect(() => f.client().database.collections.create(spec, mutation),
          throwsA(isA<ManagementValidationError>()));
      expect(() => f.client().database.collections.validate(spec),
          throwsA(isA<ManagementValidationError>()));
      final raw = ManagementConfiguration({
        ...configuration.toJson(),
        'collections': [
          {'path': 'legacy_notes', 'adopt_rule_head_revision': revision}
        ]
      });
      expect(
          () => f
              .client()
              .configuration
              .plan(configuration: raw, baseRevision: '1'),
          throwsA(isA<ManagementValidationError>()));
      expect(() => f.client().configuration.validate(raw),
          throwsA(isA<ManagementValidationError>()));
    }
    expect(f.calls.length, 1);
  });
}
