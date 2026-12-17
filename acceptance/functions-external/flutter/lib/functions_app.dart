// Official SDK only. Canonical policy is empty; no request runs on mount.
import 'dart:async';
import 'dart:convert';
import 'dart:math';
import 'package:flutter/material.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

enum FixtureStage { development, staging }

@immutable
class ApprovedFlutterTarget {
  const ApprovedFlutterTarget({required this.id, required this.label,
    required this.stage, required this.baseUrl, required this.projectId,
    required this.environment});
  final String id, label, baseUrl, projectId, environment;
  final FixtureStage stage;
}

/// Tests inject the official shared HTTP client, never a replacement service.
typedef FixtureHttpClientFactory = SupersoHttpClient Function(
    ApprovedFlutterTarget target, String applicationKey);

String? _uuid(String value) => RegExp(
    r'^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$')
    .hasMatch(value) && value != '00000000-0000-0000-0000-000000000000'
    ? value.toLowerCase() : null;
bool _unicode(String text) {
  final units = text.codeUnits;
  for (var i = 0; i < units.length; i++) {
    final u = units[i];
    if (u >= 0xd800 && u <= 0xdbff) {
      if (++i >= units.length || units[i] < 0xdc00 || units[i] > 0xdfff) return false;
    } else if (u >= 0xdc00 && u <= 0xdfff) { return false; }
  }
  return true;
}
bool _scalar(String text, int max) => _unicode(text) && text.runes.length <= max &&
    !RegExp(r'[\x00-\x1f\x7f-\x9f\u200b-\u200f\u2028-\u202e\u2060-\u206f\ufeff]')
      .hasMatch(text);
bool _targetPolicy(List<ApprovedFlutterTarget> targets) {
  if (targets.length > 20) return false;
  final ids = <String>{};
  for (final t in targets) {
    final u = Uri.tryParse(t.baseUrl);
    if (!_scalar(t.id, 80) || t.id.isEmpty || !ids.add(t.id) ||
        !_scalar(t.label, 160) || t.label.isEmpty || _uuid(t.projectId) == null ||
        !const {'development', 'production'}.contains(t.environment) ||
        !_scalar(t.baseUrl, 2048) || utf8.encode(t.baseUrl).length > 2048 ||
        t.baseUrl.contains('?') || t.baseUrl.contains('#') ||
        t.baseUrl.endsWith('/') || u == null || u.userInfo.isNotEmpty ||
        u.host.isEmpty || !RegExp(r'/v[0-9]+$').hasMatch(u.path) ||
        !(u.scheme == 'https' || u.scheme == 'http' &&
          const {'localhost', '127.0.0.1', '::1'}.contains(u.host))) return false;
  }
  return true;
}
const _terminal = {FunctionExecutionState.succeeded, FunctionExecutionState.failed,
  FunctionExecutionState.timedOut, FunctionExecutionState.canceled,
  FunctionExecutionState.deadLetter};
const _defaultReason = 'Cancellation requested from the Flutter candidate';
String _newKey() {
  final random = Random.secure();
  final b = List<int>.generate(16, (_) => random.nextInt(256));
  b[6] = (b[6] & 15) | 64; b[8] = (b[8] & 63) | 128;
  final h = b.map((v) => v.toRadixString(16).padLeft(2, '0')).join();
  return '${h.substring(0,8)}-${h.substring(8,12)}-${h.substring(12,16)}-${h.substring(16,20)}-${h.substring(20)}';
}
Object? _input(String text) {
  if (text.isEmpty || !_unicode(text) || utf8.encode(text).length > 256 * 1024) {
    throw const FormatException('Invalid input');
  }
  // Bound container depth before the JSON decoder; post-decode depth is exact.
  var quote = false, escape = false, depth = 0;
  for (final c in text.codeUnits) {
    if (quote) { if (escape) { escape = false; } else if (c == 92) {
      escape = true; } else if (c == 34) { quote = false; } }
    else if (c == 34) { quote = true; }
    else if (c == 91 || c == 123) { if (++depth > 33) throw const FormatException('Input depth'); }
    else if (c == 93 || c == 125) { depth--; }
  }
  Object? check(Object? v, int d) {
    if (d > 32) throw const FormatException('Input depth');
    if (v == null || v is bool) return v;
    if (v is String && _unicode(v)) return v;
    if (v is num && v.isFinite && (v is! int || v.abs() <= 9007199254740991)) return v;
    if (v is List) return List<Object?>.unmodifiable(v.map((x) => check(x, d + 1)));
    if (v is Map<String, dynamic>) {
      final result = <String, Object?>{};
      for (final e in v.entries) {
        if (!_unicode(e.key)) throw const FormatException('Input scalar');
        result[e.key] = check(e.value, d + 1);
      }
      return Map<String, Object?>.unmodifiable(result);
    }
    throw const FormatException('Invalid JSON');
  }
  final parsed = check(jsonDecode(text), 0);
  if (utf8.encode(jsonEncode(parsed)).length > 256 * 1024) throw const FormatException('Input limit');
  return parsed;
}
class _TerminalFact {
  const _TerminalFact(this.executionId, this.state);
  final String executionId;
  final FunctionExecutionState state;
}
class _Session {
  _Session(this.client, this.target);
  final Superso client;
  final ApprovedFlutterTarget target;
  int auth = 0;
  bool authenticated = false, retired = false;
  String? subject;
}
class _Run {
  _Run(this.session, this.generation, this.kind, {this.functionId, this.executionId})
    : auth = session.auth, subject = session.subject,
      token = kind == 'login' ? null : CancelToken();
  final _Session session;
  final int generation, auth;
  final String kind;
  final String? subject, functionId, executionId;
  final CancelToken? token;
  RequestOptions get options => RequestOptions(cancelToken: token, disableRetry: true);
}
class _Invocation {
  _Invocation(this.session, this.auth, this.functionId, this.input, this.mode, this.key);
  final _Session session;
  final int auth;
  final String functionId, mode, key;
  final Object? input;
}
class _Cancellation {
  _Cancellation(this.session, this.auth, this.executionId, this.functionId, this.reason, this.key);
  final _Session session;
  final int auth;
  final String executionId, functionId, reason, key;
}
String _safeError(Object error) {
  if (error is! SupersoError) return 'The operation could not be completed. No result is inferred.';
  final status = error.status;
  final candidate = error.backendCode ?? error.code;
  final code = candidate != null && RegExp(r'^[A-Z][A-Z0-9_]{0,79}$').hasMatch(candidate) ? candidate : null;
  final message = status == 409 && code == 'RESULT_NOT_READY' ? 'The result is not ready.'
    : status == 410 && code == 'RESULT_EXPIRED' ? 'The result payload has expired.'
    : 'The SDK operation was not accepted or its outcome is unavailable.';
  return '$message${status != null && status >= 100 && status <= 599 ? ' SDK status $status.' : ''}${code == null ? '' : ' Code $code.'}';
}

class FunctionsApp extends StatelessWidget {
  const FunctionsApp({super.key, this.approvedTargets = const [], this.httpClientFactory});
  final List<ApprovedFlutterTarget> approvedTargets;
  final FixtureHttpClientFactory? httpClientFactory;
  @override
  Widget build(BuildContext context) {
    final targets = _targetPolicy(approvedTargets)
      ? List<ApprovedFlutterTarget>.unmodifiable(approvedTargets) : <ApprovedFlutterTarget>[];
    final signature = jsonEncode(targets.map((t) => [t.id,t.label,t.stage.name,
      t.baseUrl,t.projectId,t.environment]).toList());
    return _Workspace(key: ValueKey<Object>((signature, httpClientFactory)),
      targets: targets, factory: httpClientFactory);
  }
}
class _Workspace extends StatefulWidget {
  const _Workspace({super.key, required this.targets, this.factory});
  final List<ApprovedFlutterTarget> targets;
  final FixtureHttpClientFactory? factory;
  @override
  State<_Workspace> createState() => _WorkspaceState();
}
class _WorkspaceState extends State<_Workspace> {
  final _key = TextEditingController(), _email = TextEditingController(),
    _password = TextEditingController(), _function = TextEditingController(),
    _json = TextEditingController(text: 'null'), _reason = TextEditingController(text: _defaultReason);
  _Session? _session;
  _Run? _active;
  _Invocation? _invocation;
  _Cancellation? _cancellation;
  int _generation = 0;
  bool _busy = false, _authenticated = false, _unknownInvoke = false,
    _unknownCancel = false, _newAcknowledged = false, _cancelConfirmed = false;
  String? _targetId, _error;
  String _functionIdentity = '';
  String _notice = 'Choose an explicitly approved nonproduction target. No requests run automatically.';
  FunctionExecution? _execution;
  _TerminalFact? _terminalFact;
  FunctionResult<Object?>? _result;
  ApprovedFlutterTarget? get _selected {
    for (final t in widget.targets) { if (t.id == _targetId) return t; }
    return null;
  }
  void _tokens(_Session? s) { s?.client.clearAccessToken(); s?.client.clearRefreshToken(); }
  void _retireClient(_Session? s) {
    if (s == null) return;
    _tokens(s);
    if (s.retired) return;
    s.retired = true;
    unawaited(s.client.dispose().catchError((Object _) {}));
  }
  bool _current(_Run r) => mounted && identical(_session, r.session) &&
    !r.session.retired && r.auth == r.session.auth && _generation == r.generation &&
    identical(_active, r) && !(r.token?.isCancelled ?? false) &&
    (r.kind == 'login' || r.subject == r.session.subject) &&
    (r.functionId == null || _uuid(_function.text) == r.functionId) &&
    (r.executionId == null || _uuid(_execution?.id ?? '') == _uuid(r.executionId!));
  void _clearWork({bool keepUnknown = false, bool preserveTerminalFact = false}) {
    _generation++; _active?.token?.cancel('Local visit retired'); _active = null;
    _busy = false; _invocation = null; _cancellation = null;
    _execution = null;
    if (!preserveTerminalFact) _terminalFact = null;
    _result = null; _cancelConfirmed = false; _unknownCancel = false;
    _error = null; _newAcknowledged = false;
    if (!keepUnknown) _unknownInvoke = false;
  }
  void _retire(String notice) {
    final old = _session; _session = null; _retireClient(old); _clearWork();
    _authenticated = false;
    for (final c in [_key,_email,_password,_function]) { c.clear(); }
    _functionIdentity = '';
    _json.text = 'null'; _reason.text = _defaultReason; _notice = notice;
  }
  @override
  void dispose() {
    _generation++; _active?.token?.cancel('Widget disposed'); _retireClient(_session); _session = null;
    for (final c in [_key,_email,_password,_function,_json,_reason]) { c.clear(); c.dispose(); }
    super.dispose();
  }
  void _configure() {
    if (_busy) return;
    final target = _selected, key = _key.text;
    if (target == null || key.trim().isEmpty || !_scalar(key, 4096)) {
      setState(() => _error = 'Choose an approved target and enter an application API key.'); return;
    }
    Superso? client;
    try {
      final injected = widget.factory?.call(target, key);
      if (injected != null && (injected.config.baseUrl != target.baseUrl ||
          injected.config.apiKey != key || injected.config.getAccessToken() != null ||
          injected.config.getRefreshToken() != null || injected.config.retryPolicy.maxAttempts != 1)) {
        injected.dispose(); throw const FormatException('Foreign injected configuration');
      }
      client = Superso(baseUrl: target.baseUrl, apiKey: key, retryPolicy: RetryPolicy.none,
        httpClient: injected);
      setState(() { _retire('Application client configured. Log in explicitly; no request has been sent.');
        _session = _Session(client!, target); });
    } catch (_) {
      if (client != null) unawaited(client.dispose().catchError((Object _) {}));
      setState(() => _error = 'The application client could not be configured.');
    }
  }
  _Run? _begin(String kind, _Session s, {String? functionId, String? executionId}) {
    if (_busy || !mounted || !identical(_session, s) || s.retired) return null;
    final r = _Run(s, ++_generation, kind, functionId: functionId, executionId: executionId);
    setState(() { _active = r; _busy = true; _error = null; }); return r;
  }
  void _finish(_Run r) { if (_current(r)) setState(() { _active = null; _busy = false; }); }
  Future<void> _login() async {
    final s = _session; if (s == null || _busy) return;
    final email = _email.text, password = _password.text;
    if (!email.contains('@') || !_scalar(email, 320) || password.isEmpty ||
        !_unicode(password) || password.runes.length > 4096) {
      setState(() => _error = 'Enter an application-user email and password.'); return;
    }
    setState(() { _tokens(s); _clearWork(); _authenticated = false;
      s.auth++; s.authenticated = false; s.subject = null; _email.clear(); _password.clear();
      _function.clear(); _functionIdentity = ''; _json.text = 'null'; _reason.text = _defaultReason; });
    final r = _begin('login', s); if (r == null) return;
    setState(() => _notice = 'Waiting for the explicit application login response.');
    try {
      final response = await s.client.auth.login(email: email, password: password,
        options: const LoginOptions(sendLoginAlertEmail: false, sendLoginAlertSms: false));
      if (!_current(r)) { _tokens(s); return; }
      final user = response.data.user;
      if (!response.success || response.data.accessToken.isEmpty || user.id.isEmpty ||
          user.provider.isEmpty || user.projectId != null &&
          _uuid(user.projectId!) != _uuid(s.target.projectId)) throw const FormatException('Login identity');
      s.client.setAccessToken(response.data.accessToken); s.client.clearRefreshToken();
      setState(() { s.subject = user.id; s.authenticated = true; _authenticated = true;
        _notice = 'Application subject authenticated. Choose a function and an explicit action.'; });
    } catch (cause) {
      _tokens(s);
      if (_current(r)) setState(() { _error = _safeError(cause);
        _notice = 'Login did not produce a current authenticated session.'; });
    } finally { if (!_current(r)) _tokens(s); _finish(r); }
  }
  _Session? get _working => _session?.authenticated == true ? _session : null;
  FunctionExecutionState? _knownTerminal(String id) =>
    _terminalFact?.executionId == _uuid(id) ? _terminalFact?.state : null;
  void _rememberTerminal(String id, FunctionExecutionState state) {
    if (!_terminal.contains(state)) return;
    _terminalFact = _TerminalFact(_uuid(id)!, state);
    // A validated terminal fact makes another cancellation unnecessary, even
    // when the last separately read execution metadata still says running.
    _cancellation = null; _unknownCancel = false; _cancelConfirmed = false;
  }
  FunctionExecution _checkedExecution(FunctionExecution row, _Session s, String function, [String? expected]) {
    if (_uuid(row.id) == null || expected != null && _uuid(row.id) != _uuid(expected) ||
        _uuid(row.projectId) != _uuid(s.target.projectId) || _uuid(row.functionId) != _uuid(function) ||
        row.environment != s.target.environment || row.state == FunctionExecutionState.unknown ||
        row.attemptCount < 0 || _knownTerminal(row.id) != null &&
        row.state != _knownTerminal(row.id)) throw const FormatException('Execution identity');
    return row;
  }
  FunctionResult<Object?> _checkedResult(FunctionResult<Object?> result, String id, [FunctionExecutionState? known]) {
    if (_uuid(result.executionId) != _uuid(id) || !_terminal.contains(result.state) ||
        known != null && _terminal.contains(known) && result.state != known ||
        _knownTerminal(id) != null && result.state != _knownTerminal(id)) {
      throw const FormatException('Result identity');
    }
    return result;
  }
  void _editWork() {
    if (_busy) return;
    setState(() {
      final unknown = _unknownInvoke;
      final identity = _function.text.trim().toLowerCase();
      final sameFunction = identity == _functionIdentity;
      _functionIdentity = identity;
      // JSON-only and same-canonical-function edits retire UI work, not the
      // immutable execution fact. A different/invalid/empty function may retire it.
      _clearWork(keepUnknown: unknown, preserveTerminalFact: sameFunction);
      _notice = unknown ? 'An earlier invocation may exist. A new invocation requires acknowledgement.'
        : 'Draft changed. No invocation has been sent for this draft.'; });
  }
  void _invoke(String mode) {
    final s = _working;
    if (s == null || _busy || _invocation != null && _unknownInvoke || _unknownInvoke && !_newAcknowledged) return;
    final id = _uuid(_function.text);
    if (id == null) { setState(() => _error = 'Enter a nonzero hyphenated function UUID.'); return; }
    try { final intent = _Invocation(s, s.auth, id, _input(_json.text), mode, _newKey());
      _invocation = intent; unawaited(_performInvoke(intent));
    } catch (_) { setState(() => _error = 'Enter scalar-valid finite JSON up to 256 KiB and depth 32, with safe integers.'); }
  }
  Future<void> _performInvoke(_Invocation intent) async {
    final s = _working;
    if (s == null || !identical(s, intent.session) || s.auth != intent.auth || _busy ||
        !identical(_invocation, intent) || _uuid(_function.text) != intent.functionId) return;
    final r = _begin('invoke', s, functionId: intent.functionId); if (r == null) return;
    setState(() { _result = null; _execution = null; _cancellation = null; _unknownCancel = false;
      _cancelConfirmed = false; _notice = 'Waiting for invocation; admission is not inferred.'; });
    try {
      final InvocationOutcome<Object?> outcome;
      if (intent.mode == 'sync') {
        final response = await s.client.functions.invoke<Object?>(intent.functionId, intent.input,
          idempotencyKey: intent.key, decoder: (v) => v, options: r.options);
        if (!_current(r)) return; if (!response.success) throw const FormatException('Invocation');
        outcome = response.data;
      } else {
        final response = await s.client.functions.invokeAsync(intent.functionId, intent.input,
          idempotencyKey: intent.key, options: r.options);
        if (!_current(r)) return; if (!response.success) throw const FormatException('Invocation');
        outcome = response.data;
      }
      final row = _checkedExecution(outcome.execution, s, intent.functionId);
      final found = outcome is CompletedInvocation<Object?>
        ? _checkedResult(outcome.result, row.id, row.state) : null;
      setState(() {
        // Starting an intent is not proof of a different execution identity.
        // Retire the old fact only after validating a different handle.
        if (_terminalFact?.executionId != _uuid(row.id)) _terminalFact = null;
        _rememberTerminal(row.id, row.state);
        if (found != null) _rememberTerminal(found.executionId, found.state);
        _execution = row; _result = found; _invocation = null;
        _unknownInvoke = false; _newAcknowledged = false;
        _notice = found == null ? 'Invocation accepted. Completion and output are not yet known.'
          : 'Completed response returned. Inspect the actual result state.'; });
    } catch (cause) { if (_current(r)) setState(() { _unknownInvoke = true;
      _error = _safeError(cause); _notice = 'Invocation outcome is unconfirmed. Retry retains the same intent.'; });
    } finally { _finish(r); }
  }
  Future<void> _read(bool result) async {
    final s = _working, row = _execution;
    if (s == null || row == null || _busy) return;
    final function = _uuid(_function.text); if (function == null) return;
    final r = _begin(result ? 'result' : 'status', s, functionId: function, executionId: row.id);
    if (r == null) return;
    setState(() { _result = null; _notice = 'Waiting for an explicit read response.'; });
    try {
      if (result) {
        final response = await s.client.functions.getResult<Object?>(row.id, decoder: (v) => v, options: r.options);
        if (!_current(r)) return; if (!response.success) throw const FormatException('Result');
        final found = _checkedResult(response.data, row.id, row.state);
        setState(() { _rememberTerminal(found.executionId, found.state);
          _result = found; _notice = 'Result returned. Status above is its last separate response.'; });
      } else {
        final response = await s.client.functions.getExecution(row.id, options: r.options);
        if (!_current(r)) return; if (!response.success) throw const FormatException('Status');
        final found = _checkedExecution(response.data, s, function, row.id);
        setState(() { _rememberTerminal(found.id, found.state);
          _execution = found; _notice = 'Execution status refreshed. No automatic polling.'; });
      }
    } catch (cause) { if (_current(r)) setState(() { _error = _safeError(cause);
      _notice = 'Read did not return current data. No state or result is inferred.'; });
    } finally { _finish(r); }
  }
  void _cancel() {
    final s = _working, row = _execution;
    if (s == null || row == null || _terminal.contains(row.state) || _knownTerminal(row.id) != null ||
        _busy || !_cancelConfirmed || _unknownCancel) return;
    if (!_unicode(_reason.text) || _reason.text.runes.length > 200) {
      setState(() => _error = 'Use a cancellation reason of at most 200 Unicode characters.'); return;
    }
    final function = _uuid(_function.text); if (function == null) return;
    try { final intent = _Cancellation(s, s.auth, row.id, function, _reason.text, _newKey());
      _cancellation = intent; unawaited(_performCancel(intent));
    } catch (_) { setState(() => _error = 'The cancellation intent could not be created.'); }
  }
  Future<void> _performCancel(_Cancellation intent) async {
    final s = _working;
    if (s == null || !identical(s, intent.session) || s.auth != intent.auth || _busy ||
        !identical(_cancellation, intent) || _uuid(_execution?.id ?? '') != _uuid(intent.executionId) ||
        _knownTerminal(intent.executionId) != null) return;
    final function = _uuid(_function.text); if (function == null || function != intent.functionId) return;
    final r = _begin('cancel', s, functionId: function, executionId: intent.executionId); if (r == null) return;
    setState(() { _result = null; _notice = 'Waiting for cancellation; cancellation is not inferred.'; });
    try {
      final response = await s.client.functions.cancelExecution(intent.executionId,
        reason: intent.reason, idempotencyKey: intent.key, options: r.options);
      if (!_current(r)) return; if (!response.success) throw const FormatException('Cancellation');
      final found = _checkedExecution(response.data, s, function, intent.executionId);
      setState(() { _rememberTerminal(found.id, found.state);
        _execution = found; _cancellation = null; _unknownCancel = false; _cancelConfirmed = false;
        _notice = _terminal.contains(found.state) ? 'The server returned a terminal execution state.'
          : found.cancelRequested ? 'Server cancellation requested; the execution is not yet terminal.'
          : 'The server returned execution without a cancellation-requested flag.'; });
    } catch (cause) { if (_current(r)) setState(() { _unknownCancel = true;
      _error = _safeError(cause); _notice = 'Cancellation outcome is unconfirmed. Retry retains the same reason and key.'; });
    } finally { _finish(r); }
  }
  void _stop() {
    final r = _active; if (r == null || r.token == null) return;
    setState(() { r.token!.cancel('Stopped waiting locally'); _generation++; _active = null; _busy = false;
      _error = null;
      if (r.kind == 'invoke') { _unknownInvoke = true; _notice = 'Stopped waiting locally. Invocation outcome is unknown; no server cancellation was sent.'; }
      else if (r.kind == 'cancel') { _unknownCancel = true; _notice = 'Stopped waiting locally. Cancellation outcome is unknown.'; }
      else { _notice = 'Stopped waiting for the read. No server cancellation was sent.'; }
    });
  }
  String _output(Object? value) {
    try { final text = jsonEncode(value); return utf8.encode(text).length <= 256 * 1024
      ? text : 'Output exceeds the display limit.'; } catch (_) { return 'Output could not be displayed.'; }
  }
  Widget _heading(String text) => Semantics(header: true, child: Text(text, style: Theme.of(context).textTheme.titleLarge));
  Widget _field(String name, TextEditingController controller, {bool enabled = true, bool secret = false,
      int lines = 1, int? max, TextInputType? keyboard, ValueChanged<String>? changed}) =>
    TextField(key: ValueKey(name), controller: controller, enabled: enabled,
      obscureText: secret, autocorrect: false, enableSuggestions: !secret,
      keyboardType: keyboard, maxLines: lines, maxLength: max,
      decoration: InputDecoration(labelText: name), onChanged: changed);
  @override
  Widget build(BuildContext context) {
    final row = _execution, result = _result;
    final cancelBlocked = row == null || _terminal.contains(row.state) || _knownTerminal(row.id) != null;
    final canInvoke = _authenticated && !_busy && !(_unknownInvoke && _invocation != null) &&
      (!_unknownInvoke || _newAcknowledged);
    return Scaffold(appBar: AppBar(title: const Text('Superso Functions application client')),
      body: SafeArea(child: SingleChildScrollView(padding: const EdgeInsets.all(20), child:
        Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
          const Text('Explicit nonproduction SDK actions only. Device, browser, live service and isolated runtime acceptance remain pending.'),
          _heading('Application connection'),
          if (widget.targets.isEmpty) const Text('No approved nonproduction target is configured. Connection is disabled.'),
          DropdownButtonFormField<String>(key: const ValueKey('Approved target'), value: _targetId, isExpanded: true,
            decoration: const InputDecoration(labelText: 'Approved nonproduction target'),
            items: widget.targets.map((t) => DropdownMenuItem(value: t.id,
              child: Text('${t.label} · ${t.stage.name}'))).toList(),
            onChanged: _busy ? null : (id) => setState(() { _retire('Target changed. Configure explicitly.'); _targetId = id; })),
          if (_selected case final target?) Text('API base: ${target.baseUrl}\nProject: ${target.projectId}\nLogical environment: ${target.environment}'),
          _field('Application API key', _key, enabled: !_busy, secret: true, max: 4096,
            changed: (value) { if (_busy) return; setState(() { _retire('Key draft changed. Configure explicitly.'); _key.text = value; _key.selection = TextSelection.collapsed(offset: value.length); }); }),
          FilledButton(onPressed: _busy || _selected == null || _key.text.isEmpty ? null : _configure, child: const Text('Use configuration')),
          Text(_session == null ? 'Not configured.' : 'Application client configured in current memory.'),
          OutlinedButton(onPressed: _session == null && !_busy && _key.text.isEmpty && _email.text.isEmpty && _password.text.isEmpty
            ? null : () => setState(() => _retire('Disconnected locally. Any admitted server execution may continue.')),
            child: const Text('Disconnect locally')),
          _heading('Application user login'),
          _field('Email', _email, enabled: _session != null && !_busy, max: 320, keyboard: TextInputType.emailAddress,
            changed: (_) => setState(() {})),
          _field('Password', _password, enabled: _session != null && !_busy, secret: true, max: 4096,
            changed: (_) => setState(() {})),
          FilledButton(onPressed: _session == null || _busy ? null : _login, child: const Text('Log in')),
          Text(_authenticated ? 'Application subject authenticated.' : 'Application subject not authenticated.'),
          _heading('Function invocation'),
          _field('Function UUID', _function, enabled: _authenticated && !_busy, max: 36, changed: (_) => _editWork()),
          _field('JSON input', _json, enabled: _authenticated && !_busy, lines: 5, max: 256 * 1024, changed: (_) => _editWork()),
          const Text('Input uses Dart JSON numeric semantics. Unsafe integers are rejected; this is not arbitrary-precision wire proof.'),
          if (_unknownInvoke && _invocation == null) CheckboxListTile(value: _newAcknowledged,
            onChanged: _busy ? null : (v) => setState(() => _newAcknowledged = v == true),
            title: const Text('I understand an earlier request may exist and a new invocation can run again.')),
          Wrap(spacing: 8, children: [
            FilledButton(onPressed: canInvoke ? () => _invoke('sync') : null, child: const Text('Invoke sync')),
            FilledButton(onPressed: canInvoke ? () => _invoke('async') : null, child: const Text('Invoke async')),
            if (_unknownInvoke && _invocation != null) OutlinedButton(onPressed: _busy ? null : () { final intent = _invocation; if (intent != null) unawaited(_performInvoke(intent)); }, child: const Text('Retry same invocation')),
            if (_unknownInvoke && _invocation != null) OutlinedButton(onPressed: _busy ? null : () => setState(() { _invocation = null;
              _newAcknowledged = false; _error = null; _notice = 'Earlier invocation outcome is unknown. Confirm before starting another.'; }), child: const Text('Start a different invocation')),
          ]),
          _heading('Execution and result'),
          if (row == null) const Text('No current execution handle. An unknown invocation is not a fabricated execution ID.')
          else ...[
            SelectableText('Execution ID: ${row.id}\nLast execution status: ${row.state.wire}\nAttempts: ${row.attemptCount}\nCancellation requested: ${row.cancelRequested ? 'yes' : 'no'}'),
            Wrap(spacing: 8, children: [
              OutlinedButton(onPressed: _busy ? null : () => unawaited(_read(false)), child: const Text('Refresh status')),
              OutlinedButton(onPressed: _busy ? null : () => unawaited(_read(true)), child: const Text('Get result')),
            ]),
            if (_knownTerminal(row.id) case final known?) Text('Known terminal fact: ${known.wire}. Cancellation is disabled.'),
            _field('Cancellation reason', _reason, enabled: !_busy && !cancelBlocked, lines: 2, max: 400,
              changed: (_) { if (_busy) return; setState(() { final unknown = _unknownCancel;
                _cancellation = null; _unknownCancel = false; _cancelConfirmed = false; _error = null;
                _notice = unknown ? 'Prior cancellation may have been accepted. Confirm a new intent for the edited reason.' : 'Cancellation draft changed. No new cancellation sent.'; }); }),
            CheckboxListTile(value: _cancelConfirmed, onChanged: _busy || cancelBlocked ? null
              : (v) => setState(() => _cancelConfirmed = v == true), title: const Text('I confirm server-side cancellation of this execution.')),
            FilledButton(onPressed: _busy || cancelBlocked || !_cancelConfirmed || _unknownCancel ? null : _cancel,
              child: const Text('Confirm server cancellation')),
            if (_unknownCancel && _cancellation != null) OutlinedButton(onPressed: _busy ? null : () { final intent = _cancellation; if (intent != null) unawaited(_performCancel(intent)); }, child: const Text('Retry same cancellation')),
          ],
          if (result != null) ...[
            _heading('Result state: ${result.state.wire}'),
            if (result is FunctionSuccess<Object?>) SelectableText(_output(result.output), key: const ValueKey('Actual output')),
            if (result is FunctionFailure<Object?>) SelectableText('Execution error: ${result.code} · ${result.message}', key: const ValueKey('Actual failure')),
          ],
          if (_busy) const LinearProgressIndicator(semanticsLabel: 'SDK request in progress'),
          if (_busy && _active?.token != null) OutlinedButton(onPressed: _stop, child: const Text('Stop waiting locally')),
          Semantics(liveRegion: true, child: Text(_notice, key: const ValueKey('Flow notice'))),
          if (_error != null) Semantics(liveRegion: true, child: Text(_error!, key: const ValueKey('Flow error'))),
        ]))));
  }
}
