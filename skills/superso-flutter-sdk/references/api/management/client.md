# client

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## ManagementAudit

Class from `lib/src/management/client.dart:532`.

```dart
class ManagementAudit {
  ManagementAudit(this._t)
  Future<ManagementResult<ManagementPage<ManagementRecord>>> list( {String? from, String? to, String? actor, String? resource, String? cursor, int? limit, ManagementReadOptions? options})
}
```

- `ManagementAudit` constructor at line 534
- `list` method at line 538

## ManagementAuthorization

Class from `lib/src/management/client.dart:558`.

```dart
class ManagementAuthorization {
  ManagementAuthorization(this._t)
  Future<ManagementResult<ManagementDeviceAuthorization>> start( {required List<String> requestedScopes, required String clientLabel, required String codeChallenge})
  Future<ManagementResult<ManagementToken>> complete( {required String deviceCode, required String codeVerifier})
  Future<ManagementResult<ManagementToken>> clientCredentials( {required String principalId, required String clientSecret, required List<String> scopes})
  Future<ManagementResult<void>> revoke()
}
```

- `ManagementAuthorization` constructor at line 560
- `start` method at line 564
- `complete` method at line 580
- `clientCredentials` method at line 589
- `revoke` method at line 611

## ManagementCollections

Class from `lib/src/management/client.dart:12`.

```dart
class ManagementCollections {
  ManagementCollections(this._t)
  Future<ManagementResult<ManagementPage<ManagementCollection>>> list( {String? path, String? parentId, String? state, String? cursor, int? limit, ManagementReadOptions? options})
  Future<ManagementResult<ManagementCollection>> get(String id, {ManagementReadOptions? options})
  Future<bool> exists(String path, {ManagementReadOptions? options})
  Future<ManagementResult<ManagementValidation>> validate( ManagementCollectionSpec spec)
  Future<ManagementResult<ManagementOperation>> create( ManagementCollectionSpec spec, ManagementMutationOptions options)
  Future<ManagementResult<ManagementOperation>> delete(String id, {required String confirmationName, required ManagementMutationOptions options})
  Future<ManagementResult<ManagementOperation>> restore(String id, {required String tombstoneRevision, required ManagementMutationOptions options})
}
```

- `ManagementCollections` constructor at line 14
- `list` method at line 18
- `get` method at line 39
- `exists` method at line 46
- `validate` method at line 53
- `create` method at line 60
- `delete` method at line 67
- `restore` method at line 76

## ManagementConfigurationClient

Class from `lib/src/management/client.dart:365`.

```dart
class ManagementConfigurationClient {
  ManagementConfigurationClient(this._t)
  Future<ManagementResult<ManagementDiscovery>> discover( {String? domains, ManagementReadOptions? options})
  Future<ManagementResult<ManagementConfiguration>> pull( {String? domains, ManagementReadOptions? options})
  Future<ManagementResult<ManagementValidation>> validate( ManagementConfiguration configuration)
  Future<ManagementResult<ManagementPlan>> plan( {ManagementConfiguration? configuration, List<ManagementCommandRequest>? commands, required String baseRevision, String? recoveryOperationId, ManagementWorkflowOptions? options})
  Future<ManagementResult<ManagementPlan>> getPlan(String planId, {ManagementReadOptions? options})
  Future<ManagementResult<ManagementApproval>> approve(String planId, {required String digest, required String receiptId})
  Future<ManagementResult<ManagementApprovalStatus>> getApproval(String planId, {ManagementReadOptions? options})
  Future<ManagementResult<ManagementOperation>> apply( String planId, String approvalId, ManagementWorkflowOptions options)
  Future<ManagementResult<ManagementVerification>> verify(String expectedDigest, {String? operationId})
  Future<ManagementResult<ManagementPage<ManagementRecord>>> history( {String? cursor, int? limit, ManagementReadOptions? options})
  Future<ManagementResult<ManagementPlan>> rollback( String targetRevision, String baseRevision, {ManagementWorkflowOptions? options})
}
```

- `ManagementConfigurationClient` constructor at line 367
- `discover` method at line 371
- `pull` method at line 378
- `validate` method at line 385
- `plan` method at line 396
- `getPlan` method at line 424
- `approve` method at line 431
- `getApproval` method at line 440
- `apply` method at line 447
- `verify` method at line 461
- `history` method at line 471
- `rollback` method at line 477

## ManagementDatabase

Class from `lib/src/management/client.dart:616`.

```dart
class ManagementDatabase {
  ManagementDatabase(ManagementTransport t)
  final ManagementCollections collections
  final ManagementRules rules
  final ManagementIndexes indexes
}
```

- `ManagementDatabase` constructor at line 618
- `collections` field at line 624
- `rules` field at line 627
- `indexes` field at line 630

## ManagementIndexes

Class from `lib/src/management/client.dart:178`.

```dart
class ManagementIndexes {
  ManagementIndexes(this._t)
  Future<ManagementResult<ManagementPage<ManagementIndex>>> list( {String? collectionId, String? state, String? cursor, int? limit, ManagementReadOptions? options})
  Future<ManagementResult<ManagementIndex>> get(String id, {ManagementReadOptions? options})
  Future<ManagementResult<ManagementValidation>> validate( ManagementIndexSpec spec)
  Future<ManagementResult<ManagementOperation>> create( ManagementIndexSpec spec, ManagementMutationOptions options)
  Future<ManagementResult<ManagementOperation>> delete( String id, ManagementMutationOptions options)
  Future<ManagementResult<ManagementOperation>> updateTtl(String id, ManagementTtlSpec spec, ManagementMutationOptions options)
  Future<ManagementResult<ManagementIndexStatus>> status(String id, {ManagementReadOptions? options})
  Future<ManagementResult<ManagementOperation>> rebuild(String id, String expectedGeneration, ManagementMutationOptions options)
}
```

- `ManagementIndexes` constructor at line 180
- `list` method at line 184
- `get` method at line 203
- `validate` method at line 210
- `create` method at line 217
- `delete` method at line 224
- `updateTtl` method at line 231
- `status` method at line 238
- `rebuild` method at line 245

## ManagementOperations

Class from `lib/src/management/client.dart:511`.

```dart
class ManagementOperations {
  ManagementOperations(this._t)
  Future<ManagementResult<ManagementOperation>> get(String id, {ManagementReadOptions? options})
  Future<ManagementResult<ManagementOperation>> cancel(String id, String reason, {ManagementWorkflowOptions? options})
}
```

- `ManagementOperations` constructor at line 513
- `get` method at line 517
- `cancel` method at line 524

## ManagementPolicies

Class from `lib/src/management/client.dart:253`.

```dart
class ManagementPolicies {
  ManagementPolicies(this._t)
  Future<ManagementResult<ManagementPage<ManagementPolicy>>> list( {String? cursor, int? limit, ManagementReadOptions? options})
  Future<ManagementResult<ManagementPolicy>> get(ManagementPolicyName name, {ManagementReadOptions? options})
  Future<ManagementResult<ManagementValidation>> validate( ManagementPolicyName name, Object expression, {ManagementConfiguration? configuration})
  Future<ManagementResult<ManagementOperation>> update( ManagementPolicyName name, Object expression, ManagementMutationOptions options)
  Future<ManagementResult<ManagementOperation>> reset( ManagementPolicyName name, ManagementMutationOptions options)
}
```

- `ManagementPolicies` constructor at line 255
- `list` method at line 259
- `get` method at line 270
- `validate` method at line 277
- `update` method at line 289
- `reset` method at line 298

## ManagementRules

Class from `lib/src/management/client.dart:85`.

```dart
class ManagementRules {
  ManagementRules(this._t)
  Future<ManagementResult<ManagementPage<ManagementRule>>> list( {String? scope, String? cursor, int? limit, ManagementReadOptions? options})
  Future<ManagementResult<ManagementRule>> get(String scope, {String? revision, ManagementReadOptions? options})
  Future<ManagementResult<ManagementValidation>> validate( ManagementRuleDraft draft, {ManagementConfiguration? configuration})
  Future<ManagementResult<ManagementOperation>> create( ManagementRuleDraft draft, ManagementMutationOptions options)
  Future<ManagementResult<ManagementOperation>> update(String scope, ManagementRuleSpec rules, ManagementMutationOptions options)
  Future<ManagementResult<ManagementOperation>> saveDraft(String scope, ManagementRuleSpec rules, ManagementMutationOptions options)
  Future<ManagementResult<ManagementOperation>> deploy(String scope, String draftRevision, ManagementMutationOptions options)
  Future<ManagementResult<ManagementOperation>> delete( String scope, ManagementMutationOptions options)
  Future<ManagementResult<ManagementPage<ManagementRecord>>> history( String scope, {String? cursor, int? limit, ManagementReadOptions? options})
  Future<ManagementResult<ManagementOperation>> rollback(String scope, String targetRevision, ManagementMutationOptions options)
}
```

- `ManagementRules` constructor at line 87
- `list` method at line 91
- `get` method at line 108
- `validate` method at line 116
- `create` method at line 127
- `update` method at line 134
- `saveDraft` method at line 139
- `deploy` method at line 146
- `delete` method at line 153
- `history` method at line 160
- `rollback` method at line 170

## ManagementSecurity

Class from `lib/src/management/client.dart:634`.

```dart
class ManagementSecurity {
  ManagementSecurity(ManagementTransport t)
  final ManagementSecurityEnforcement enforcement
  final ManagementWouldDeny wouldDeny
}
```

- `ManagementSecurity` constructor at line 636
- `enforcement` field at line 641
- `wouldDeny` field at line 644

## ManagementSecurityEnforcement

Class from `lib/src/management/client.dart:306`.

```dart
class ManagementSecurityEnforcement {
  ManagementSecurityEnforcement(this._t)
  Future<ManagementResult<ManagementEnforcement>> get( {ManagementReadOptions? options})
  Future<ManagementResult<ManagementOperation>> update( ManagementEnforcementSpec spec, ManagementMutationOptions options)
}
```

- `ManagementSecurityEnforcement` constructor at line 308
- `get` method at line 312
- `update` method at line 319

## ManagementWouldDeny

Class from `lib/src/management/client.dart:327`.

```dart
class ManagementWouldDeny {
  ManagementWouldDeny(this._t)
  Future<ManagementResult<ManagementPage<ManagementWouldDenyBucket>>> list( {String? from, String? to, String? service, ManagementPolicyName? policy, String? cursor, int? limit, ManagementReadOptions? options})
  Future<ManagementResult<ManagementWouldDenySummary>> summary( {String? from, String? to, ManagementReadOptions? options})
}
```

- `ManagementWouldDeny` constructor at line 329
- `list` method at line 333
- `summary` method at line 356

## SupersoManagement

Class from `lib/src/management/client.dart:649`.

```dart
class SupersoManagement {
  factory SupersoManagement( {required String baseUrl, required String projectId, required ManagementCredentialProvider credentialProvider, Duration timeout = const Duration(seconds: 30), ManagementSender? sender})
  final ManagementDatabase database
  final ManagementPolicies policies
  final ManagementSecurity security
  final ManagementConfigurationClient configuration
  final ManagementOperations operations
  final ManagementAudit audit
  final ManagementAuthorization authorization
}
```

- `SupersoManagement` constructor at line 651
- `database` field at line 673
- `policies` field at line 676
- `security` field at line 679
- `configuration` field at line 682
- `operations` field at line 685
- `audit` field at line 688
- `authorization` field at line 691
