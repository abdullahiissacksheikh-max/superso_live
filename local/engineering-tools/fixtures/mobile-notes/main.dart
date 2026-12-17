import 'dart:convert';
import 'package:flutter/material.dart';
import 'runtime.dart';

typedef Probe = Future<bool> Function(String, String, Map<String, dynamic>,
    Map<String, dynamic>, String);

void main() => runApp(const NotesAcceptance());

class NotesAcceptance extends StatefulWidget {
  const NotesAcceptance({super.key, this.probe = verifyRuntime});
  final Probe probe;

  @override
  State<NotesAcceptance> createState() => _NotesAcceptanceState();
}

class _NotesAcceptanceState extends State<NotesAcceptance> {
  final input = TextEditingController();
  bool running = false;
  String status = 'Ready';

  Future<void> run() async {
    if (running) return;
    setState(() { running = true; status = 'Running'; });
    var passed = false;
    try {
      final data = jsonDecode(input.text) as Map<String, dynamic>;
      input.clear();
      if (data.length != 5 || !data.keys.toSet().containsAll(
          {'baseUrl', 'apiKey', 'ownerLogin', 'otherLogin', 'path'})) {
        throw const FormatException();
      }
      final base = Uri.parse(data['baseUrl'] as String);
      if (base.scheme != 'http' || base.host != '127.0.0.1' || !base.hasPort ||
          base.port < 1024 || base.port > 65535 || base.path != '/v1' ||
          base.userInfo.isNotEmpty || base.hasQuery || base.hasFragment) {
        throw const FormatException();
      }
      final path = data['path'] as String;
      final key = data['apiKey'] as String;
      if (!RegExp(r'^[A-Za-z][A-Za-z0-9_]{0,95}$').hasMatch(path) ||
          key.isEmpty) throw const FormatException();
      Map<String, dynamic> login(String field) {
        final credentials = data[field] as Map<String, dynamic>;
        if (credentials.length != 2 ||
            !['email', 'password'].every((k) =>
                credentials[k] is String && (credentials[k] as String).isNotEmpty)) {
          throw const FormatException();
        }
        return credentials;
      }
      passed = await widget.probe(base.toString(), key, login('ownerLogin'),
          login('otherLogin'), path);
    } catch (_) {
      passed = false;
    } finally {
      if (mounted) {
        input.clear();
        setState(() { running = false; status = passed ? 'Passed' : 'Failed'; });
      }
    }
  }

  @override
  void dispose() { input.dispose(); super.dispose(); }

  @override
  Widget build(BuildContext context) => MaterialApp(home: Scaffold(
    body: SafeArea(child: Padding(padding: const EdgeInsets.all(16),
      child: Column(children: [
        TextField(key: const Key('fixture-input'), controller: input,
          obscureText: true, autocorrect: false, enableSuggestions: false,
          enableIMEPersonalizedLearning: false, enabled: !running,
          decoration: const InputDecoration(labelText: 'Disposable fixture input')),
        ElevatedButton(key: const Key('verify'), onPressed: running ? null : run,
          child: const Text('Verify notes access')),
        Text(status, key: const Key('result')),
      ]),
    )),
  ));
}
