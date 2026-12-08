import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

import '../lib/database.dart';

const _base = 'https://superso.example.invalid/v1';
const _collection = 'users/alice/tasks';
const _collectionUrl = '/database/collections/users%2Falice%2Ftasks';
const _documentsUrl = '$_collectionUrl/documents';
const _id = 'assigned one';
const _documentUrl = '$_documentsUrl/assigned%20one';

const _task = <String, dynamic>{
  'id': 'internal-row',
  'doc_id': _id,
  'collection': _collection,
  'path': '$_collection/$_id',
  'data': <String, dynamic>{'title': 'Review draft', 'done': true},
};

typedef _Call = ({
  String method,
  String path,
  Object? body,
  Object? data,
  int status,
});

_Call _call(
  String method,
  String path, {
  Object? body,
  Object? data,
  int status = 200,
}) =>
    (method: method, path: path, body: body, data: data, status: status);

Superso _fixture(List<_Call> calls) {
  var index = 0;
  final transport = MockClient((request) async {
    final expected = calls[index++];
    expect(request.method, expected.method);
    expect(request.url.toString(), '$_base${expected.path}');
    expect(request.headers['x-api-key'], 'fixture-key');
    expect(request.headers['authorization'], 'Bearer fixture-token');
    expect(request.headers['content-type'], 'application/json');
    expect(
      request.body.isEmpty ? null : jsonDecode(request.body),
      expected.body,
    );
    if (expected.status == 204) {
      return http.Response('', 204);
    }
    return http.Response(
      jsonEncode(
        expected.status < 400
            ? {'success': true, 'message': '', 'data': expected.data}
            : expected.data,
      ),
      expected.status,
      headers: {'content-type': 'application/json'},
    );
  });
  final sdk = Superso(
    baseUrl: _base,
    httpClient: SupersoHttpClient(
      SupersoConfig(
        baseUrl: _base,
        apiKey: 'fixture-key',
        accessToken: 'fixture-token',
        retryPolicy: RetryPolicy.none,
      ),
      httpClient: transport,
    ),
  );
  addTearDown(() async {
    await sdk.dispose();
    transport.close();
    expect(index, calls.length);
  });
  return sdk;
}

void main() {
  test('collection and document lifecycle preserve route and wire shapes',
      () async {
    const collection = <String, dynamic>{
      'id': 'collection-row',
      'path': _collection,
      'name': 'Tasks',
    };
    final sdk = _fixture([
      _call('POST', '/database/collections',
          body: {
            'path': _collection,
            'name': 'Tasks',
            'parent_path': 'users/alice',
          },
          data: collection),
      _call('GET', '/database/collections?parent_path=users%2Falice',
          data: [collection]),
      _call('GET', _collectionUrl, data: collection),
      _call('PATCH', _collectionUrl,
          body: {'new_name': 'Team tasks'},
          data: {...collection, 'name': 'Team tasks'}),
      _call('POST', _documentsUrl,
          body: {
            'data': {
              'title': 'Review draft',
              'done': false,
              'attempts': 0,
              'created_at': '__server_timestamp__',
            },
          },
          data: _task),
      _call('PUT', _documentUrl,
          body: {
            'data': {'title': 'Review draft', 'done': false, 'attempts': 0},
          },
          data: _task),
      _call('PATCH', _documentUrl,
          body: {
            'data': {
              'attempts': {'__increment__': 1}
            },
          },
          data: _task),
      _call('PATCH', _documentUrl,
          body: {
            'data': {'done': true},
          },
          data: _task),
      _call('GET', _documentUrl, data: _task),
      _call('POST', '/database/exists',
          body: {'collection': _collection, 'doc_id': _id},
          data: {'exists': true}),
      _call('DELETE', _documentUrl, status: 204),
      _call('POST', '$_documentUrl/restore', data: _task),
      _call('GET', '$_documentsUrl?limit=20&offset=0', data: {
        'documents': [_task],
        'total': 1,
        'has_more': false,
      }),
      _call('DELETE', _collectionUrl, status: 204),
    ]);

    final renamed = await provisionTasks(sdk, _collection, 'users/alice');
    expect(renamed.name, 'Team tasks');
    final task = await taskLifecycle(sdk, _collection);
    expect(task.title, 'Review draft');
    expect(task.done, isTrue);
    expect((await removeTaskCollection(sdk, _collection)).success, isTrue);
  });

  test('fluent and raw queries serialize fields and decode page and counts',
      () async {
    const openFilter = [
      {'field': 'done', 'op': '==', 'value': false},
    ];
    final sdk = _fixture([
      _call('POST', '/database/query', body: {
        'collection': _collection,
        'where': openFilter,
        'order_by': [
          {'field': 'created_at', 'direction': 'desc'},
        ],
        'limit': 20,
        'select': ['title', 'done'],
        'start_after': 'previous',
      }, data: {
        'documents': [_task, 'discard nonobject entries'],
        'has_more': true,
        'next_cursor': _id,
      }),
      _call('POST', '/database/query', body: {
        'collection': _collection,
        'start_at': _id,
        'distinct': 'done',
        'explain': true,
      }, data: {
        'documents': [_task],
        'explain': {'scan_type': 'Index Scan'},
      }),
      _call('POST', '/database/count',
          body: {'collection': _collection, 'where': openFilter},
          data: {'count': 7, 'total': 7, 'collection': _collection}),
      _call('POST', '/database/exists',
          body: {'collection': _collection, 'where': openFilter, 'limit': 1},
          data: {'exists': true, 'collection': _collection}),
    ]);

    final page = await queryOpenTasks(sdk, _collection, after: 'previous');
    expect(page.items.single.docId, _id);
    expect(page.items.single.id, 'internal-row');
    expect(page.total, 1);
    expect(page.hasMore, isTrue);
    expect(page.nextCursor, _id);
    final diagnostics = await explainTasks(sdk, _collection, _id);
    expect(diagnostics.explain?.scanType, 'Index Scan');
    expect(
        await summarizeOpenTasks(sdk, _collection), (count: 7, exists: true));
    final typed = DatabaseDocument<Task>.fromJson(_task, Task.fromData);
    expect(typed.data.title, 'Review draft');
  });

  test('batch retains partial results and applies only the local batch cap',
      () async {
    const summary = {
      'succeeded': 3,
      'failed': 1,
      'errors': ['fixture error']
    };
    final sdk = _fixture([
      _call('POST', '/database/batch',
          body: {
            'operations': [
              {
                'operation': 'create',
                'collection': _collection,
                'data': {'title': 'New task', 'done': false},
              },
              {
                'operation': 'update',
                'collection': _collection,
                'doc_id': 'replace',
                'data': {'title': 'Replace task', 'done': false},
              },
              {
                'operation': 'patch',
                'collection': _collection,
                'doc_id': 'patch',
                'data': {
                  'attempts': {'__increment__': 1}
                },
              },
              {
                'operation': 'delete',
                'collection': _collection,
                'doc_id': 'remove',
              },
            ],
          },
          data: summary),
      _call('POST', '/database/bulk', body: {
        'collection': _collection,
        'documents': [
          {
            'doc_id': 'replace',
            'data': {'title': 'Imported existing task', 'done': false},
          },
          {
            'data': {'title': 'Imported new task', 'done': false},
          },
        ],
      }, data: {
        'succeeded': 2,
        'failed': 0
      }),
      _call('POST', '/database/batch', body: {'operations': <Object?>[]}),
      _call('POST', '/database/bulk',
          body: {'collection': _collection, 'documents': <Object?>[]}),
    ]);

    final result = await writeTaskBatch(
      sdk,
      _collection,
      replaceId: 'replace',
      patchId: 'patch',
      removeId: 'remove',
    );
    expect(result.succeeded, 3);
    expect(result.failed, 1);
    expect(result.errors, ['fixture error']);
    expect((await importTasks(sdk, _collection, 'replace')).succeeded, 2);
    final tooMany = List<DatabaseBatchOperation>.filled(
      maxBatchOperations + 1,
      const DatabaseBatchOperation(
        operation: DatabaseBatchOperationType.delete,
        collection: _collection,
        docId: 'remove',
      ),
    );
    expect(() => sdk.database.batch(tooMany), throwsA(isA<ValidationError>()));
    await sdk.database.batch([]);
    await sdk.database.bulkUpsert(_collection, []);
  });

  test('database wrapper maps nested and flat codes from shared errors',
      () async {
    final sdk = _fixture([
      _call('GET', '$_documentsUrl/missing', status: 404, data: {
        'success': false,
        'error': {'code': 'DOCUMENT_NOT_FOUND', 'message': 'Missing'},
      }),
      _call('GET', '$_documentsUrl/denied', status: 403, data: {
        'success': false,
        'code': 'FORBIDDEN',
        'message': 'Denied',
      }),
    ]);

    expect(await findTask(sdk, _collection, 'missing'), isNull);
    await expectLater(
      sdk.database.documents.get(_collection, 'denied'),
      throwsA(
        isA<PermissionDeniedError>()
            .having((error) => error.code, 'code', 'ACCESS_DENIED')
            .having((error) => error.status, 'status', 403),
      ),
    );
  });
}
