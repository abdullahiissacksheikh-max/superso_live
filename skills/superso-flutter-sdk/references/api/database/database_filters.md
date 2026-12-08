# database_filters

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## OrderBy

Class from `lib/src/database/database_filters.dart:150`.

```dart
class OrderBy {
  const OrderBy(this.field, [this.direction = OrderByDirection.asc])
  final String field
  final OrderByDirection direction
  Map<String, dynamic> toJson()
  String toString()
}
```

- `OrderBy` constructor at line 152
- `field` field at line 155
- `direction` field at line 158
- `toJson` method at line 161
- `toString` method at line 167

## OrderByDirection

Enum from `lib/src/database/database_filters.dart:135`.

```dart
enum OrderByDirection {
  asc('asc')
  desc('desc')
  const OrderByDirection(this.wireValue)
  final String wireValue
}
```

- `asc` enumValue at line 137
- `desc` enumValue at line 140
- `OrderByDirection` constructor at line 142
- `wireValue` field at line 145

## WhereFilter

Class from `lib/src/database/database_filters.dart:106`.

```dart
class WhereFilter {
  const WhereFilter(this.field, this.op, [this.value, this.value2])
  final String field
  final WhereOperator op
  final Object? value
  final Object? value2
  Map<String, dynamic> toJson()
  String toString()
}
```

- `WhereFilter` constructor at line 108
- `field` field at line 111
- `op` field at line 114
- `value` field at line 117
- `value2` field at line 120
- `toJson` method at line 123
- `toString` method at line 131

## WhereOperator

Enum from `lib/src/database/database_filters.dart:25`.

```dart
enum WhereOperator {
  equal('==')
  notEqual('!=')
  lessThan('<')
  lessThanOrEqual('<=')
  greaterThan('>')
  greaterThanOrEqual('>=')
  whereIn('in')
  notIn('not_in')
  between('between')
  contains('contains')
  startsWith('starts_with')
  endsWith('ends_with')
  arrayContains('array_contains')
  arrayContainsAny('array_contains_any')
  exists('exists')
  notExists('not_exists')
  isNull('is_null')
  isNotNull('is_not_null')
  matchesRegex('matches_regex')
  textSearch('text_search')
  hasKey('has_key')
  hasValue('has_value')
  jsonPath('json_path')
  const WhereOperator(this.wireValue)
  final String wireValue
}
```

- `equal` enumValue at line 27
- `notEqual` enumValue at line 30
- `lessThan` enumValue at line 33
- `lessThanOrEqual` enumValue at line 36
- `greaterThan` enumValue at line 39
- `greaterThanOrEqual` enumValue at line 42
- `whereIn` enumValue at line 45
- `notIn` enumValue at line 48
- `between` enumValue at line 51
- `contains` enumValue at line 54
- `startsWith` enumValue at line 57
- `endsWith` enumValue at line 60
- `arrayContains` enumValue at line 63
- `arrayContainsAny` enumValue at line 66
- `exists` enumValue at line 69
- `notExists` enumValue at line 72
- `isNull` enumValue at line 75
- `isNotNull` enumValue at line 78
- `matchesRegex` enumValue at line 81
- `textSearch` enumValue at line 84
- `hasKey` enumValue at line 87
- `hasValue` enumValue at line 90
- `jsonPath` enumValue at line 93
- `WhereOperator` constructor at line 95
- `wireValue` field at line 98
