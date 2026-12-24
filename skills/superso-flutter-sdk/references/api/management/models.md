# models

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## ManagementApproval

Class from `lib/src/management/models.dart:278`.

```dart
class ManagementApproval extends ManagementRecord {
  ManagementApproval(super.json)
  String get id
  String get planId
  String get digest
}
```

- `ManagementApproval` constructor at line 280
- `id` getter at line 283
- `planId` getter at line 286
- `digest` getter at line 289

## ManagementApprovalStatus

Class from `lib/src/management/models.dart:293`.

```dart
class ManagementApprovalStatus extends ManagementRecord {
  ManagementApprovalStatus(super.json)
  String get status
  ManagementApproval? get approval
}
```

- `ManagementApprovalStatus` constructor at line 295
- `status` getter at line 298
- `approval` getter at line 301

## ManagementCollection

Class from `lib/src/management/models.dart:114`.

```dart
class ManagementCollection extends ManagementRecord {
  ManagementCollection(super.json)
  String get id
  String get path
  String get revision
  String get state
}
```

- `ManagementCollection` constructor at line 116
- `id` getter at line 119
- `path` getter at line 122
- `revision` getter at line 125
- `state` getter at line 128

## ManagementCollectionSpec

Class from `lib/src/management/models.dart:460`.

```dart
class ManagementCollectionSpec {
  const ManagementCollectionSpec( {required this.path, this.name, this.parentId, this.adoptRuleHeadRevision})
  final String path
  final String? name
  final String? parentId
  final String? adoptRuleHeadRevision
  ManagementJson toJson()
}
```

- `ManagementCollectionSpec` constructor at line 462
- `path` field at line 469
- `name` field at line 472
- `parentId` field at line 475
- `adoptRuleHeadRevision` field at line 479
- `toJson` method at line 482

## ManagementCommandMethod

Enum from `lib/src/management/models.dart:847`.

```dart
enum ManagementCommandMethod {
  post
  put
  patch
  delete
}
```

- `post` enumValue at line 849
- `put` enumValue at line 852
- `patch` enumValue at line 855
- `delete` enumValue at line 858

## ManagementCommandRequest

Class from `lib/src/management/models.dart:862`.

```dart
class ManagementCommandRequest {
  const ManagementCommandRequest( {required this.method, required this.route, this.id, this.spec, this.expectedRevision, this.dependencies})
  final String? id
  final ManagementCommandMethod method
  final String route
  final ManagementJson? spec
  final String? expectedRevision
  final List<String>? dependencies
  ManagementJson toJson()
}
```

- `ManagementCommandRequest` constructor at line 864
- `id` field at line 873
- `method` field at line 876
- `route` field at line 879
- `spec` field at line 882
- `expectedRevision` field at line 885
- `dependencies` field at line 888
- `toJson` method at line 891

## ManagementConfiguration

Class from `lib/src/management/models.dart:798`.

```dart
class ManagementConfiguration extends ManagementRecord {
  ManagementConfiguration(super.json)
  String get projectId
  Object? get observed
}
```

- `ManagementConfiguration` constructor at line 800
- `projectId` getter at line 803
- `observed` getter at line 806

## ManagementConfigurationRule

Class from `lib/src/management/models.dart:902`.

```dart
class ManagementConfigurationRule {
  const ManagementConfigurationRule( {required this.scope, required this.rules, this.deploy})
  final String scope
  final ManagementRuleSpec rules
  final bool? deploy
  ManagementJson toJson()
}
```

- `ManagementConfigurationRule` constructor at line 904
- `scope` field at line 908
- `rules` field at line 911
- `deploy` field at line 914
- `toJson` method at line 917

## ManagementCredential

Class from `lib/src/management/models.dart:15`.

```dart
class ManagementCredential {
  const ManagementCredential( {required this.accessToken, required this.projectId, this.expiresAt})
  final String accessToken
  final String projectId
  final DateTime? expiresAt
  String toString()
}
```

- `ManagementCredential` constructor at line 17
- `accessToken` field at line 21
- `projectId` field at line 24
- `expiresAt` field at line 27
- `toString` method at line 29

## ManagementCredentialProvider

Typedef from `lib/src/management/models.dart:11`.

```dart
typedef ManagementCredentialProvider = FutureOr<ManagementCredential>
    Function();
```

## ManagementDeviceAuthorization

Class from `lib/src/management/models.dart:810`.

```dart
class ManagementDeviceAuthorization extends ManagementRecord {
  ManagementDeviceAuthorization(super.json)
  String get authorizationId
  String get deviceCode
  String get userCode
  String get verificationUri
  int get interval
  String toString()
}
```

- `ManagementDeviceAuthorization` constructor at line 812
- `authorizationId` getter at line 815
- `deviceCode` getter at line 818
- `userCode` getter at line 821
- `verificationUri` getter at line 824
- `interval` getter at line 827
- `toString` method at line 829

## ManagementDiscovery

Class from `lib/src/management/models.dart:345`.

```dart
class ManagementDiscovery extends ManagementRecord {
  ManagementDiscovery(super.json)
  String get projectId
  String get projectRevision
}
```

- `ManagementDiscovery` constructor at line 347
- `projectId` getter at line 350
- `projectRevision` getter at line 353

## ManagementEnforcement

Class from `lib/src/management/models.dart:221`.

```dart
class ManagementEnforcement extends ManagementRecord {
  ManagementEnforcement(super.json)
  String get revision
  Map<String, String?>? get serviceUpdatedAt
}
```

- `ManagementEnforcement` constructor at line 223
- `revision` getter at line 226
- `serviceUpdatedAt` getter at line 230

## ManagementEnforcementMode

Enum from `lib/src/management/models.dart:757`.

```dart
enum ManagementEnforcementMode {
  reportOnly
  enforced
}
```

- `reportOnly` enumValue at line 759
- `enforced` enumValue at line 762

## ManagementEnforcementSpec

Class from `lib/src/management/models.dart:766`.

```dart
class ManagementEnforcementSpec {
  const ManagementEnforcementSpec( {this.notifications, this.storage, this.ai, this.coverageEvidenceIds})
  final ManagementEnforcementMode? notifications
  final ManagementEnforcementMode? storage
  final ManagementEnforcementMode? ai
  final List<String>? coverageEvidenceIds
  ManagementJson toJson()
}
```

- `ManagementEnforcementSpec` constructor at line 768
- `notifications` field at line 774
- `storage` field at line 774
- `ai` field at line 774
- `coverageEvidenceIds` field at line 777
- `toJson` method at line 780

## ManagementEvidenceCoverage

Class from `lib/src/management/models.dart:409`.

```dart
class ManagementEvidenceCoverage extends ManagementRecord {
  ManagementEvidenceCoverage(super.json)
  bool get bestEffort
  bool get requestLogs
  List<String> get testedFlows
  List<String> get limitations
}
```

- `ManagementEvidenceCoverage` constructor at line 411
- `bestEffort` getter at line 414
- `requestLogs` getter at line 416
- `testedFlows` getter at line 418
- `limitations` getter at line 421

## ManagementFieldType

Enum from `lib/src/management/models.dart:577`.

```dart
enum ManagementFieldType {
  string
  number
  boolean
  timestamp
}
```

- `string` enumValue at line 579
- `number` enumValue at line 582
- `boolean` enumValue at line 585
- `timestamp` enumValue at line 588

## ManagementIndex

Class from `lib/src/management/models.dart:150`.

```dart
class ManagementIndex extends ManagementRecord {
  ManagementIndex(super.json)
  String get id
  String get revision
  String get state
  String get status
  bool get constraintEnforced
  String? get safeError
  String get generation
  bool get physicalVerified
}
```

- `ManagementIndex` constructor at line 152
- `id` getter at line 155
- `revision` getter at line 158
- `state` getter at line 161
- `status` getter at line 165
- `constraintEnforced` getter at line 168
- `safeError` getter at line 171
- `generation` getter at line 174
- `physicalVerified` getter at line 177

## ManagementIndexField

Class from `lib/src/management/models.dart:603`.

```dart
class ManagementIndexField {
  const ManagementIndexField( {required this.field, required this.type, this.order})
  final String field
  final ManagementFieldType type
  final ManagementIndexOrder? order
  ManagementJson toJson()
}
```

- `ManagementIndexField` constructor at line 605
- `field` field at line 609
- `type` field at line 612
- `order` field at line 615
- `toJson` method at line 618

## ManagementIndexOrder

Enum from `lib/src/management/models.dart:594`.

```dart
enum ManagementIndexOrder {
  asc
  desc
}
```

- `asc` enumValue at line 596
- `desc` enumValue at line 599

## ManagementIndexSpec

Class from `lib/src/management/models.dart:660`.

```dart
class ManagementIndexSpec {
  const ManagementIndexSpec( {required this.collectionId, required this.name, required this.indexType, required this.fields, this.expireAfterSeconds, this.ttl})
  final String collectionId
  final String name
  final ManagementIndexType indexType
  final List<ManagementIndexField> fields
  final int? expireAfterSeconds
  final ManagementTtlSpec? ttl
  ManagementJson toJson()
}
```

- `ManagementIndexSpec` constructor at line 662
- `collectionId` field at line 672
- `name` field at line 672
- `indexType` field at line 675
- `fields` field at line 678
- `expireAfterSeconds` field at line 681
- `ttl` field at line 684
- `toJson` method at line 687

## ManagementIndexStatus

Class from `lib/src/management/models.dart:181`.

```dart
class ManagementIndexStatus extends ManagementRecord {
  ManagementIndexStatus(super.json)
  String get generation
  String get state
  bool get physicalVerified
  String get status
  bool get constraintEnforced
  String? get safeError
}
```

- `ManagementIndexStatus` constructor at line 183
- `generation` getter at line 186
- `state` getter at line 189
- `physicalVerified` getter at line 192
- `status` getter at line 196
- `constraintEnforced` getter at line 199
- `safeError` getter at line 202

## ManagementIndexType

Enum from `lib/src/management/models.dart:555`.

```dart
enum ManagementIndexType {
  singleField
  composite
  unique
  text
  ttl
}
```

- `singleField` enumValue at line 557
- `composite` enumValue at line 560
- `unique` enumValue at line 563
- `text` enumValue at line 566
- `ttl` enumValue at line 569

## ManagementJson

Typedef from `lib/src/management/models.dart:8`.

```dart
typedef ManagementJson = Map<String, Object?>;
```

## ManagementMutationOptions

Class from `lib/src/management/models.dart:42`.

```dart
class ManagementMutationOptions extends ManagementReadOptions {
  const ManagementMutationOptions( {required this.planId, required this.approvalId, required this.idempotencyKey, this.ifMatch, super.ifNoneMatch})
  final String planId
  final String approvalId
  final String idempotencyKey
  final String? ifMatch
}
```

- `ManagementMutationOptions` constructor at line 44
- `planId` field at line 52
- `approvalId` field at line 55
- `idempotencyKey` field at line 58
- `ifMatch` field at line 61

## ManagementOperation

Class from `lib/src/management/models.dart:307`.

```dart
class ManagementOperation extends ManagementRecord {
  ManagementOperation(super.json)
  String get id
  String get planId
  String get state
  String? get phase
  String get projectRevision
}
```

- `ManagementOperation` constructor at line 309
- `id` getter at line 312
- `planId` getter at line 315
- `state` getter at line 318
- `phase` getter at line 323
- `projectRevision` getter at line 326

## ManagementPage

Class from `lib/src/management/models.dart:426`.

```dart
class ManagementPage<T> {
  factory ManagementPage.fromJson( ManagementJson json, T Function(ManagementJson) decode)
  ManagementPage( {required List<T> items, required this.projectRevision, this.nextCursor, this.coverage})
  final List<T> items
  final String projectRevision
  final String? nextCursor
  final Object? coverage
}
```

- `ManagementPage.fromJson` constructor at line 428
- `ManagementPage` constructor at line 439
- `items` field at line 447
- `projectRevision` field at line 450
- `nextCursor` field at line 453
- `coverage` field at line 456

## ManagementPlan

Class from `lib/src/management/models.dart:253`.

```dart
class ManagementPlan extends ManagementRecord {
  ManagementPlan(super.json)
  String get id
  String get digest
  String get projectId
  String get baseRevision
  String get status
  String? get recoveryOperationId
}
```

- `ManagementPlan` constructor at line 255
- `id` getter at line 258
- `digest` getter at line 261
- `projectId` getter at line 264
- `baseRevision` getter at line 267
- `status` getter at line 270
- `recoveryOperationId` getter at line 274

## ManagementPolicy

Class from `lib/src/management/models.dart:206`.

```dart
class ManagementPolicy extends ManagementRecord {
  ManagementPolicy(super.json)
  String get name
  String get revision
  Object? get expression
}
```

- `ManagementPolicy` constructor at line 208
- `name` getter at line 211
- `revision` getter at line 214
- `expression` getter at line 217

## ManagementPolicyName

Enum from `lib/src/management/models.dart:701`.

```dart
enum ManagementPolicyName {
  usersRead
  usersCreate
  usersUpdate
  usersDisable
  usersDelete
  paymentsMerchant
  storageWrite
  storageManage
  notificationsSend
  aiChat
  databaseManage
}
```

- `usersRead` enumValue at line 703
- `usersCreate` enumValue at line 706
- `usersUpdate` enumValue at line 709
- `usersDisable` enumValue at line 712
- `usersDelete` enumValue at line 715
- `paymentsMerchant` enumValue at line 718
- `storageWrite` enumValue at line 721
- `storageManage` enumValue at line 724
- `notificationsSend` enumValue at line 727
- `aiChat` enumValue at line 730
- `databaseManage` enumValue at line 733

## ManagementPolicyWire

Extension from `lib/src/management/models.dart:737`.

```dart
extension ManagementPolicyWire on ManagementPolicyName {
  String get wire
}
```

- `wire` getter at line 739

## ManagementReadOptions

Class from `lib/src/management/models.dart:33`.

```dart
class ManagementReadOptions {
  const ManagementReadOptions({this.ifNoneMatch})
  final String? ifNoneMatch
}
```

- `ManagementReadOptions` constructor at line 35
- `ifNoneMatch` field at line 38

## ManagementRecord

Class from `lib/src/management/models.dart:96`.

```dart
class ManagementRecord {
  ManagementRecord(ManagementJson json)
  final ManagementJson fields
  String string(String name)
  String? optionalString(String name)
  ManagementJson toJson()
}
```

- `ManagementRecord` constructor at line 98
- `fields` field at line 101
- `string` method at line 104
- `optionalString` method at line 107
- `toJson` method at line 110

## ManagementResult

Class from `lib/src/management/models.dart:77`.

```dart
class ManagementResult<T> {
  const ManagementResult( {required this.data, required this.status, this.etag, this.requestId})
  final T data
  final int status
  final String? etag
  final String? requestId
}
```

- `ManagementResult` constructor at line 79
- `data` field at line 83
- `status` field at line 86
- `etag` field at line 89
- `requestId` field at line 92

## ManagementRule

Class from `lib/src/management/models.dart:132`.

```dart
class ManagementRule extends ManagementRecord {
  ManagementRule(super.json)
  String get scope
  String get headRevision
  String? get draftRevision
  String? get liveRevision
}
```

- `ManagementRule` constructor at line 134
- `scope` getter at line 137
- `headRevision` getter at line 140
- `draftRevision` getter at line 143
- `liveRevision` getter at line 146

## ManagementRuleDraft

Class from `lib/src/management/models.dart:535`.

```dart
class ManagementRuleDraft {
  const ManagementRuleDraft({required this.scope, required this.rules})
  final String scope
  final ManagementRuleSpec rules
  ManagementJson toJson()
}
```

- `ManagementRuleDraft` constructor at line 537
- `scope` field at line 540
- `rules` field at line 543
- `toJson` method at line 546

## ManagementRuleSpec

Class from `lib/src/management/models.dart:501`.

```dart
class ManagementRuleSpec {
  const ManagementRuleSpec( {required this.read, required this.write, this.list, this.create, this.update, this.delete})
  final Object read
  final Object write
  final Object? list
  final Object? create
  final Object? update
  final Object? delete
  ManagementJson toJson()
}
```

- `ManagementRuleSpec` constructor at line 503
- `read` field at line 512
- `write` field at line 515
- `list` field at line 521
- `create` field at line 521
- `update` field at line 521
- `delete` field at line 521
- `toJson` method at line 524

## ManagementToken

Class from `lib/src/management/models.dart:833`.

```dart
class ManagementToken extends ManagementRecord {
  ManagementToken(super.json)
  String get accessToken
  String get projectId
  String toString()
}
```

- `ManagementToken` constructor at line 835
- `accessToken` getter at line 838
- `projectId` getter at line 841
- `toString` method at line 843

## ManagementTtlSpec

Class from `lib/src/management/models.dart:637`.

```dart
class ManagementTtlSpec {
  const ManagementTtlSpec( {required this.state, required this.graceSeconds, this.catchUpThrough})
  final ManagementTtlState state
  final int graceSeconds
  final String? catchUpThrough
  ManagementJson toJson()
}
```

- `ManagementTtlSpec` constructor at line 639
- `state` field at line 643
- `graceSeconds` field at line 646
- `catchUpThrough` field at line 649
- `toJson` method at line 652

## ManagementTtlState

Enum from `lib/src/management/models.dart:628`.

```dart
enum ManagementTtlState {
  paused
  active
}
```

- `paused` enumValue at line 630
- `active` enumValue at line 633

## ManagementValidation

Class from `lib/src/management/models.dart:238`.

```dart
class ManagementValidation extends ManagementRecord {
  ManagementValidation(super.json)
  bool get valid
  String get digest
  String get projectRevision
}
```

- `ManagementValidation` constructor at line 240
- `valid` getter at line 243
- `digest` getter at line 246
- `projectRevision` getter at line 249

## ManagementVerification

Class from `lib/src/management/models.dart:330`.

```dart
class ManagementVerification extends ManagementRecord {
  ManagementVerification(super.json)
  bool get converged
  String get expectedDigest
  String get actualDigest
}
```

- `ManagementVerification` constructor at line 332
- `converged` getter at line 335
- `expectedDigest` getter at line 338
- `actualDigest` getter at line 341

## ManagementWorkflowOptions

Class from `lib/src/management/models.dart:65`.

```dart
class ManagementWorkflowOptions extends ManagementReadOptions {
  const ManagementWorkflowOptions({this.idempotencyKey, this.ifMatch})
  final String? idempotencyKey
  final String? ifMatch
}
```

- `ManagementWorkflowOptions` constructor at line 67
- `idempotencyKey` field at line 70
- `ifMatch` field at line 73

## ManagementWouldDenyBucket

Class from `lib/src/management/models.dart:357`.

```dart
class ManagementWouldDenyBucket extends ManagementRecord {
  ManagementWouldDenyBucket(super.json)
  String get day
  String get service
  String get policy
  int get count
}
```

- `ManagementWouldDenyBucket` constructor at line 359
- `day` getter at line 362
- `service` getter at line 365
- `policy` getter at line 368
- `count` getter at line 371

## ManagementWouldDenySummary

Class from `lib/src/management/models.dart:375`.

```dart
class ManagementWouldDenySummary extends ManagementRecord {
  ManagementWouldDenySummary(super.json)
  String get from
  String get to
  String get projectRevision
  List<ManagementWouldDenyTotal> get totals
  ManagementEvidenceCoverage get coverage
}
```

- `ManagementWouldDenySummary` constructor at line 377
- `from` getter at line 380
- `to` getter at line 382
- `projectRevision` getter at line 385
- `totals` getter at line 388
- `coverage` getter at line 393

## ManagementWouldDenyTotal

Class from `lib/src/management/models.dart:398`.

```dart
class ManagementWouldDenyTotal extends ManagementRecord {
  ManagementWouldDenyTotal(super.json)
  String get policy
  int get count
}
```

- `ManagementWouldDenyTotal` constructor at line 400
- `policy` getter at line 403
- `count` getter at line 405
