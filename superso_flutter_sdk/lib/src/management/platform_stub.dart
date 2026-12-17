import 'errors.dart';
import 'wire.dart';

/// Rejects platforms unsupported for trusted management tooling.
void requireTrustedPlatform() =>
    throw const ManagementValidationError('UNSUPPORTED_PLATFORM');

/// Sends an IO request without following credential-bearing redirects.
Future<ManagementHttpResponse> sendManagement(
        ManagementHttpRequest request) async =>
    throw const ManagementValidationError('UNSUPPORTED_PLATFORM');
