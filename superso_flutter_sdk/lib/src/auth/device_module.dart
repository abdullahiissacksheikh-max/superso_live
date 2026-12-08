/// The signed-in user's devices (`/auth/devices`).
library;

import 'package:meta/meta.dart';

import '../client/superso_http_client.dart';
import '../types/common.dart';
import '../utils/url.dart';
import 'auth_decoders.dart';

/// A device the signed-in user has authenticated from
/// (`GET /auth/devices`).
@immutable
class AuthDevice {
  /// Creates a device record.
  const AuthDevice({
    required this.id,
    this.deviceName,
    this.deviceType,
    this.browser,
    this.browserVersion,
    this.os,
    this.osVersion,
    this.platform,
    this.appVersion,
    this.sdkVersion,
    this.lastIp,
    this.country,
    this.city,
    this.isEmulator = false,
    this.trusted = false,
    this.trustedAt,
    this.isCurrent = false,
    this.raw = const <String, dynamic>{},
  });

  /// Decodes a device from the platform's JSON shape.
  factory AuthDevice.fromJson(Map<String, dynamic> json) => AuthDevice(
        id: json['id']?.toString() ?? '',
        deviceName: json['device_name'] as String?,
        deviceType: json['device_type'] as String?,
        browser: json['browser'] as String?,
        browserVersion: json['browser_version'] as String?,
        os: json['os'] as String?,
        osVersion: json['os_version'] as String?,
        platform: json['platform'] as String?,
        appVersion: json['app_version'] as String?,
        sdkVersion: json['sdk_version'] as String?,
        lastIp: json['last_ip'] as String?,
        country: json['country'] as String?,
        city: json['city'] as String?,
        isEmulator: json['is_emulator'] == true,
        trusted: json['trusted'] == true,
        trustedAt: json['trusted_at'] is String
            ? DateTime.tryParse(json['trusted_at'] as String)
            : null,
        isCurrent: json['is_current'] == true,
        raw: Map<String, dynamic>.unmodifiable(json),
      );

  /// Device id; pass it to [DeviceModule.trust] / [DeviceModule.untrust].
  final String id;

  /// Display name, e.g. `iPhone`.
  final String? deviceName;

  /// `desktop`, `mobile`, `tablet` or `unknown`.
  final String? deviceType;

  /// Browser name, when known.
  final String? browser;

  /// Browser version, when known.
  final String? browserVersion;

  /// Operating system, e.g. `iOS`.
  final String? os;

  /// Operating-system version.
  final String? osVersion;

  /// `web`, `flutter`, `android` or `api_client`.
  final String? platform;

  /// App version reported by the client.
  final String? appVersion;

  /// SDK version reported by the client.
  final String? sdkVersion;

  /// Last IP address seen for the device.
  final String? lastIp;

  /// Best-effort country of [lastIp].
  final String? country;

  /// Best-effort city of [lastIp].
  final String? city;

  /// True for simulators and emulators.
  final bool isEmulator;

  /// Whether the user marked the device as trusted.
  final bool trusted;

  /// When the device was trusted.
  final DateTime? trustedAt;

  /// True for the device that made this request.
  final bool isCurrent;

  /// The full JSON object, including fields not modelled here.
  final Map<String, dynamic> raw;
}

/// The signed-in user's devices. Every call needs the user's access token
/// (sent automatically after sign-in); without one the server answers
/// `MISSING_ACCESS_TOKEN` (`UserTokenRequiredError`).
///
/// Exposed at `superso.auth.devices`.
class DeviceModule {
  /// Creates a device module bound to the shared HTTP client.
  const DeviceModule(this._client);

  final SupersoHttpClient _client;

  /// `GET /auth/devices` — the user's devices; the current one has
  /// [AuthDevice.isCurrent] set.
  Future<ApiResponse<List<AuthDevice>>> list() {
    return _client.get<List<AuthDevice>>(
      '/auth/devices',
      decoder: (data) => data is List<dynamic>
          ? data
              .whereType<Map<String, dynamic>>()
              .map(AuthDevice.fromJson)
              .toList(growable: false)
          : const <AuthDevice>[],
    );
  }

  /// `POST /auth/devices/:id/trust` — marks a device as trusted.
  Future<ApiResponse<void>> trust(String id) {
    return _client.post<void>(
      '/auth/devices/${encodeSegment(id)}/trust',
      decoder: decodeVoid,
    );
  }

  /// `DELETE /auth/devices/:id/trust` — removes trust from a device.
  Future<ApiResponse<void>> untrust(String id) {
    return _client.delete<void>(
      '/auth/devices/${encodeSegment(id)}/trust',
      decoder: decodeVoid,
    );
  }
}
