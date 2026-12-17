import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'errors.dart';
import 'wire.dart';

/// IO availability is not authority: distribute neither client nor credentials in apps.
void requireTrustedPlatform() {}

/// Sends an IO request without following credential-bearing redirects.
Future<ManagementHttpResponse> sendManagement(
    ManagementHttpRequest input) async {
  final client = HttpClient()..connectionTimeout = input.timeout;
  HttpClientRequest? request;
  final timer = Timer(input.timeout, () => client.close(force: true));
  try {
    request = await client.openUrl(input.method, input.uri);
    request.followRedirects = false;
    input.headers.forEach(request.headers.set);
    if (input.body != null) request.write(input.body);
    final response = await request.close();
    if (response.isRedirect) throw const ManagementError('REDIRECT_REFUSED');
    final bytes = <int>[];
    await for (final chunk in response) {
      bytes.addAll(chunk);
      if (bytes.length > 2 * 1024 * 1024) {
        throw const ManagementError('INVALID_RESPONSE');
      }
    }
    final headers = <String, String>{};
    response.headers.forEach((key, values) {
      headers[key.toLowerCase()] = values.join(',');
    });
    return ManagementHttpResponse(
        status: response.statusCode,
        body: utf8.decode(bytes),
        headers: headers);
  } finally {
    timer.cancel();
    client.close(force: true);
  }
}
