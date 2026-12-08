import 'dart:convert';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

void main() {
  test('trace', () async {
    final out = <Map<String, Object?>>[];
    final bases = ['https://api.superso.live/v1', 'https://api.superso.live/v1/', 'https://api.superso.live', 'https://api.superso.live/v1//', 'http://localhost:8081/v1'];
    final ops = <String, Future<Object?> Function(Superso)>{
      'auth.login': (s) => s.auth.login(email: 'a@b.c', password: 'p'),
      'auth.users.list': (s) => s.auth.users.list(),
      'auth.users.get(../auth/me)': (s) => s.auth.users.get('../auth/me'),
      'payment.gateway.get': (s) => s.payment.gateway.get(),
      'payment.status': (s) => s.payment.status(referenceId: 'ref 1/&x'),
      'payment.purchase': (s) => s.payment.purchase(accountNo: '252610000000', amount: 1, currency: 'USD', referenceId: 'r1'),
      'payment.reversal': (s) => s.payment.reversal(transactionId: 't1'),
      'payment.preauthorize': (s) => s.payment.preauthorize(accountNo: '252610000000', amount: 1, currency: 'USD', referenceId: 'r1'),
      'payment.commit': (s) => s.payment.commit(transactionId: 't1'),
      'payment.cancel': (s) => s.payment.cancel(transactionId: 't1'),
      'payment.transaction': (s) => s.payment.transaction('t/1'),
      'payment.hpp.purchase': (s) => s.payment.hpp.purchase(accountNo: '252610000000', amount: 1, currency: 'USD', referenceId: 'r1'),
      'payment.hpp.refund': (s) => s.payment.hpp.refund(transactionId: 't1'),
      'payment.stripe.createPaymentIntent': (s) => s.payment.stripe.createPaymentIntent(amountMinor: 100, currency: 'usd', orderId: 'o1'),
      'payment.stripe.getPaymentIntent': (s) => s.payment.stripe.getPaymentIntent('pi_1'),
      'payment.stripe.createRefund': (s) => s.payment.stripe.createRefund(stripePaymentIntentId: 'pi_1', orderId: 'o1'),
    };
    for (final base in [...bases, 'api.superso.live/v1', 'https://evil.example/v1?x=']) {
      for (final e in ops.entries) {
        final urls = <String>[];
        final keys = <String?>[];
        String? err;
        try {
          final mock = MockClient((req) async {
            urls.add('${req.method} ${req.url}');
            keys.add(req.headers['x-api-key']);
            return http.Response(jsonEncode({'success': true, 'message': '', 'data': {'id': 'x', 'status': 'APPROVED', 'gateway': 'waafipay', 'users': [], 'items': []}}), 200, headers: {'content-type': 'application/json'});
          });
          final cfg = SupersoConfig(baseUrl: base, apiKey: 'sk_test_HARNESS', accessToken: 'jwt_HARNESS');
          final s = Superso(baseUrl: base, httpClient: SupersoHttpClient(cfg, httpClient: mock));
          await e.value(s);
        } catch (x) { err = x.toString(); }
        out.add({'label': e.key, 'baseUrl': base, 'err': err, 'urls': urls});
      }
    }
    for (final b in ['', '   ']) {
      String? err;
      try { Superso(baseUrl: b); } catch (x) { err = x.toString(); }
      out.add({'label': 'init', 'baseUrl': b, 'err': err, 'urls': []});
    }
    print('JSON_START${jsonEncode(out)}JSON_END');
  });
}
