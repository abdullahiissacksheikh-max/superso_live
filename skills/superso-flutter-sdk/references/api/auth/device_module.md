# device_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## AuthDevice

Class from `lib/src/auth/device_module.dart:14`.

```dart
class AuthDevice {
  const AuthDevice({ required this.id, this.deviceName, this.deviceType, this.browser, this.browserVersion, this.os, this.osVersion, this.platform, this.appVersion, this.sdkVersion, this.lastIp, this.country, this.city, this.isEmulator = false, this.trusted = false, this.trustedAt, this.isCurrent = false, this.raw = const <String, dynamic>{}, })
  factory AuthDevice.fromJson(Map<String, dynamic> json)
  final String id
  final String? deviceName
  final String? deviceType
  final String? browser
  final String? browserVersion
  final String? os
  final String? osVersion
  final String? platform
  final String? appVersion
  final String? sdkVersion
  final String? lastIp
  final String? country
  final String? city
  final bool isEmulator
  final bool trusted
  final DateTime? trustedAt
  final bool isCurrent
  final Map<String, dynamic> raw
}
```

- `AuthDevice` constructor at line 16
- `AuthDevice.fromJson` constructor at line 38
- `id` field at line 62
- `deviceName` field at line 65
- `deviceType` field at line 68
- `browser` field at line 71
- `browserVersion` field at line 74
- `os` field at line 77
- `osVersion` field at line 80
- `platform` field at line 83
- `appVersion` field at line 86
- `sdkVersion` field at line 89
- `lastIp` field at line 92
- `country` field at line 95
- `city` field at line 98
- `isEmulator` field at line 101
- `trusted` field at line 104
- `trustedAt` field at line 107
- `isCurrent` field at line 110
- `raw` field at line 113

## DeviceModule

Class from `lib/src/auth/device_module.dart:121`.

```dart
class DeviceModule {
  const DeviceModule(this._client)
  Future<ApiResponse<List<AuthDevice>>> list()
  Future<ApiResponse<void>> trust(String id)
  Future<ApiResponse<void>> untrust(String id)
}
```

- `DeviceModule` constructor at line 123
- `list` method at line 129
- `trust` method at line 142
- `untrust` method at line 150
