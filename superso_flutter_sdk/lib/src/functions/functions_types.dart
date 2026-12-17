import 'package:meta/meta.dart';

String _wireUUID(Object? value) {
  if (value is! String || !RegExp(r'^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$').hasMatch(value)) {
    throw const FormatException('Invalid Functions response identifier.');
  }
  return value;
}

String _wireEnvironment(Object? value) {
  if (value != 'development' && value != 'production') {
    throw const FormatException('Invalid Functions response environment.');
  }
  return value as String;
}

// RFC3339 wire timestamps require a timezone and a real calendar date.
// DateTime.parse alone normalizes dates such as February 31 instead of denying.
DateTime _wireTime(Object? value) {
  if (value is! String) throw const FormatException('Invalid Functions timestamp.');
  final match = RegExp(r'^(\d{4})-(\d{2})-(\d{2})[Tt](\d{2}):(\d{2}):(\d{2})(?:\.\d+)?(?:[Zz]|[+-]\d{2}:\d{2})$').firstMatch(value);
  if (match == null) throw const FormatException('Invalid Functions timestamp.');
  final year = int.parse(match[1]!), month = int.parse(match[2]!), day = int.parse(match[3]!);
  final date = DateTime.utc(year, month, day);
  if (year < 1 || date.year != year || date.month != month || date.day != day ||
      int.parse(match[4]!) > 23 || int.parse(match[5]!) > 59 || int.parse(match[6]!) > 59) {
    throw const FormatException('Invalid Functions timestamp.');
  }
  if (!value.toUpperCase().endsWith('Z')) {
    final offset = value.substring(value.length - 5);
    if (int.parse(offset.substring(0, 2)) > 23 || int.parse(offset.substring(3)) > 59) {
      throw const FormatException('Invalid Functions timestamp.');
    }
  }
  return DateTime.parse(value.toUpperCase()).toUtc();
}

String _wireState(Object? value) {
  if (value is! String || value.isEmpty) {
    throw const FormatException('Invalid Functions execution state.');
  }
  return value;
}

int _wireAttemptCount(Object? value) {
  if (value is! int || value < 0 || value > 9007199254740991) {
    throw const FormatException('Invalid Functions response attempt count.');
  }
  return value;
}


/// Durable execution states; unknown allows forward-compatible metadata reads.
enum FunctionExecutionState {
  /// Awaiting a worker.
  queued,

  /// Claimed by a worker.
  leased,

  /// Executing in the sandbox.
  running,

  /// Waiting for the retry deadline.
  retryWait,

  /// Completed with a JSON output.
  succeeded,

  /// Completed with an execution error.
  failed,

  /// Exceeded the execution deadline.
  timedOut,

  /// Explicitly stopped on the server.
  canceled,

  /// Exhausted permitted attempts.
  deadLetter,

  /// A state introduced by a newer server.
  unknown;

  /// Reads the wire state without rejecting future states.
  static FunctionExecutionState parse(String v) => switch (v) {
        'retry_wait' => retryWait,
        'timed_out' => timedOut,
        'dead_letter' => deadLetter,
        _ => values.firstWhere((s) => s.wire == v, orElse: () => unknown),
      };

  /// The snake-case wire value.
  String get wire => switch (this) {
        retryWait => 'retry_wait',
        timedOut => 'timed_out',
        deadLetter => 'dead_letter',
        _ => name
      };
}

@immutable

/// Actor-owned durable execution metadata; contains no secrets or owner logs.
class FunctionExecution {
  /// Decodes execution metadata and normalizes timestamps to UTC.
  // ignore: prefer_const_constructors_in_immutables
  FunctionExecution.fromJson(Map<String, dynamic> j)
      : id = _wireUUID(j['id']),
        projectId = _wireUUID(j['project_id']),
        environment = _wireEnvironment(j['environment']),
        createdAt = _wireTime(j['created_at']),
        functionId = _wireUUID(j['function_id']),
        deploymentId = _wireUUID(j['deployment_id']),
        state = FunctionExecutionState.parse(_wireState(j['state'])),
        rawState = j['state'] as String,
        attemptCount = _wireAttemptCount(j['attempt_count']),
        deadlineAt = _wireTime(j['deadline_at']),
        cancelRequested = j['cancel_requested'] as bool,
        errorCode = j['error_code'] as String?,
        logsIncomplete = j['logs_incomplete'] as bool?;

  /// Immutable execution ancestry and stage identifiers.
  final String id, projectId, environment, functionId, deploymentId;

  /// Admission time and absolute execution deadline in UTC.
  final DateTime createdAt, deadlineAt;

  /// Current durable execution state.
  final FunctionExecutionState state;

  /// Original server state for lossless forward-compatible serialization.
  final String rawState;

  /// Number of admitted execution attempts.
  final int attemptCount;

  /// Whether server-side cancellation has been requested.
  final bool cancelRequested;

  /// Safe terminal error code, when available.
  final String? errorCode;

  /// Whether bounded log collection omitted records.
  final bool? logsIncomplete;

  /// Encodes the canonical wire representation.
  Map<String, dynamic> toJson() => {
        'id': id,
        'project_id': projectId,
        'environment': environment,
        'created_at': createdAt.toIso8601String(),
        'function_id': functionId,
        'deployment_id': deploymentId,
        'state': rawState,
        'attempt_count': attemptCount,
        'deadline_at': deadlineAt.toIso8601String(),
        'cancel_requested': cancelRequested,
        if (errorCode != null) 'error_code': errorCode,
        if (logsIncomplete != null) 'logs_incomplete': logsIncomplete
      };
}

@immutable

/// A terminal success or failure, with mutually exclusive output and error.
sealed class FunctionResult<T> {
  /// Initializes terminal result metadata.
  const FunctionResult(this.executionId, this.expiresAt, this.state);

  /// Execution that produced this result.
  final String executionId;

  /// Time after which result retrieval returns RESULT_EXPIRED.
  final DateTime expiresAt;

  /// Current durable execution state.
  final FunctionExecutionState state;

  /// Decodes output explicitly and validates terminal result invariants.
  static FunctionResult<T> fromJson<T>(
      Map<String, dynamic> j, T Function(Object?) decoder) {
    final id = _wireUUID(j['execution_id']),
        expires = _wireTime(j['expires_at']);
    final state = FunctionExecutionState.parse(_wireState(j['state']));
    if (state == FunctionExecutionState.succeeded &&
        j.containsKey('output') &&
        !j.containsKey('error')) {
      return FunctionSuccess(id, expires, decoder(j['output']));
    }
    if ({
          FunctionExecutionState.failed,
          FunctionExecutionState.timedOut,
          FunctionExecutionState.canceled,
          FunctionExecutionState.deadLetter
        }.contains(state) &&
        !j.containsKey('output')) {
      final e = j['error'] as Map<String, dynamic>;
      if (e['code'] is! String || (e['code'] as String).trim().isEmpty) {
        throw const FormatException('Invalid Functions terminal error code.');
      }
      return FunctionFailure(
          id, expires, state, e['code'] as String, e['message'] as String);
    }
    throw const FormatException('Invalid terminal Functions result.');
  }

  /// Encodes the canonical wire representation.
  Map<String, dynamic> toJson();
}

@immutable

/// A successful output, including an explicitly returned null value.
final class FunctionSuccess<T> extends FunctionResult<T> {
  /// Creates a successful result.
  const FunctionSuccess(String executionId, DateTime expiresAt, this.output)
      : super(executionId, expiresAt, FunctionExecutionState.succeeded);

  /// Decoded JSON return value.
  final T output;
  @override

  /// Encodes the canonical wire representation.
  Map<String, dynamic> toJson() => {
        'execution_id': executionId,
        'expires_at': expiresAt.toIso8601String(),
        'state': 'succeeded',
        'output': output
      };
}

@immutable

/// A function execution failure, distinct from an HTTP transport error.
final class FunctionFailure<T> extends FunctionResult<T> {
  /// Creates a safe terminal error result.
  factory FunctionFailure(String executionId, DateTime expiresAt,
      FunctionExecutionState state, String code, String message) {
    if (!{
      FunctionExecutionState.failed,
      FunctionExecutionState.timedOut,
      FunctionExecutionState.canceled,
      FunctionExecutionState.deadLetter
    }.contains(state)) {
      throw ArgumentError.value(
          state, 'state', 'Expected a terminal failure state.');
    }
    return FunctionFailure._(executionId, expiresAt, state, code, message);
  }
  const FunctionFailure._(
      super.executionId, super.expiresAt, super.state, this.code, this.message);

  /// Safe machine code and human-readable error message.
  final String code, message;
  @override

  /// Encodes the canonical wire representation.
  Map<String, dynamic> toJson() => {
        'execution_id': executionId,
        'expires_at': expiresAt.toIso8601String(),
        'state': state.wire,
        'error': {'code': code, 'message': message}
      };
}

@immutable

/// Invocation admission acknowledgment or completed terminal result.
sealed class InvocationOutcome<T> {
  /// Initializes the associated execution metadata.
  const InvocationOutcome(this.execution);

  /// Durable execution handle used for status, result and cancellation.
  final FunctionExecution execution;

  /// Decodes an outcome and rejects completed execution/result mismatches.
  static InvocationOutcome<T> fromJson<T>(
      Map<String, dynamic> j, T Function(Object?) decoder) {
    final execution =

        /// Decodes execution metadata and normalizes timestamps to UTC.
        // ignore: prefer_const_constructors_in_immutables
        FunctionExecution.fromJson(j['execution'] as Map<String, dynamic>);
    if (j['kind'] == 'accepted' && !j.containsKey('result')) {
      return AcceptedInvocation<T>(execution);
    }
    if (j['kind'] == 'completed') {
      final rawResult = j['result'] as Map<String, dynamic>;
      // Correlate before application code can observe or decode output.
      if (_wireUUID(rawResult['execution_id']).toLowerCase() != execution.id.toLowerCase() ||
          rawResult['state'] != execution.rawState) {
        throw const FormatException('Execution/result mismatch.');
      }
      final result = FunctionResult.fromJson(rawResult, decoder);
      if (result.executionId.toLowerCase() != execution.id.toLowerCase() ||
          result.state != execution.state) {
        throw const FormatException('Execution/result mismatch.');
      }
      return CompletedInvocation(execution, result);
    }
    throw const FormatException('Invalid Functions invocation outcome.');
  }
}

@immutable

/// The server accepted execution; poll status and result separately.
final class AcceptedInvocation<T> extends InvocationOutcome<T> {
  /// Creates an admission acknowledgment.
  const AcceptedInvocation(super.execution);
}

@immutable

/// The execution reached a terminal state during the synchronous wait.
final class CompletedInvocation<T> extends InvocationOutcome<T> {
  /// Creates a completed execution outcome.
  factory CompletedInvocation(
      FunctionExecution execution, FunctionResult<T> result) {
    if (execution.id.toLowerCase() != result.executionId.toLowerCase() || execution.state != result.state) {
      throw ArgumentError('Completed execution/result mismatch.');
    }
    return CompletedInvocation._(execution, result);
  }
  const CompletedInvocation._(super.execution, this.result);

  /// Terminal business result; failure does not imply an HTTP error.
  final FunctionResult<T> result;
}
