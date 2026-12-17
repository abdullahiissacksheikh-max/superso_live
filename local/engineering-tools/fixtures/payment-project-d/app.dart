import 'dart:convert';
import 'dart:io';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

Future<void> main() async {
  final p = jsonDecode(await stdin.transform(utf8.decoder).join()) as Map;
  final app = Superso(baseUrl: p['base'], apiKey: p['key']);
  app.auth.tokens.setAccessToken(p['session']);
  Future<PaymentResult> buy() async => (await app.payment.purchase(
    accountNo: p['account'], referenceId: p['reference'], amount: 0.01,
    order: PaymentOrderRef(collection: 'orders', docId: p['order']),
  )).data;
  try {
    final first = await buy();
    if (first.rawStatus != p['outcome'] || first.hppUrl != null || first.directPaymentLink != null) throw StateError('unexpected result');
    if (p['outcome'] == 'approved') {
      if (!first.isApproved || first.transactionId == null || first.idempotentReplay) throw StateError('incomplete original');
      final repeat = await buy();
      if (!repeat.isApproved || !repeat.idempotentReplay || repeat.transactionId != first.transactionId) throw StateError('invalid replay');
    } else if (first.status != PaymentStatus.pending || first.isApproved) {
      throw StateError('unknown result mapped as final');
    }
    stdout.write('verified');
  } catch (_) { exitCode = 1; } finally { await app.dispose(); }
}
