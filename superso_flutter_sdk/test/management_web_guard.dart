import 'package:superso_flutter_sdk/superso_management.dart';

/// Compile as JavaScript to prove browser rejection before credential loading.
void main() {
  var reads = 0;
  try {
    SupersoManagement(
      baseUrl: 'https://api.test/v1',
      projectId: '11111111-1111-4111-8111-111111111111',
      credentialProvider: () {
        reads++;
        throw StateError('credential provider must never run');
      },
    );
    throw StateError('web management unexpectedly constructed');
  } on ManagementValidationError catch (error) {
    if (error.code != 'UNSUPPORTED_PLATFORM' || reads != 0) {
      throw StateError('web guard failed');
    }
  }
}
