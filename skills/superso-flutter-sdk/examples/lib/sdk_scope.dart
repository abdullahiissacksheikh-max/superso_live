import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

typedef SupersoView = Widget Function(
  BuildContext context,
  Superso sdk,
  AuthState auth,
);

/// The widget owns one client for its lifetime. Re-key it to replace a client.
class SupersoScope extends StatefulWidget {
  const SupersoScope({
    required this.createSdk,
    required this.builder,
    required this.onDisposeError,
    super.key,
  });

  final Superso Function() createSdk;
  final SupersoView builder;
  final void Function(Object, StackTrace) onDisposeError;

  @override
  State<SupersoScope> createState() => _SupersoScopeState();
}

class _SupersoScopeState extends State<SupersoScope> {
  late final Superso sdk;

  @override
  void initState() {
    super.initState();
    sdk = widget.createSdk();
  }

  @override
  Widget build(BuildContext context) => StreamBuilder<AuthState>(
        stream: sdk.auth.authStateChanges,
        initialData: sdk.auth.currentState,
        builder: (context, snapshot) =>
            widget.builder(context, sdk, snapshot.requireData),
      );

  @override
  void dispose() {
    final onError = widget.onDisposeError;
    unawaited(sdk.dispose().catchError(onError));
    super.dispose();
  }
}
