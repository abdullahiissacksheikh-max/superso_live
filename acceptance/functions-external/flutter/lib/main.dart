import 'package:flutter/material.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';
import 'functions_app.dart';

/// Uses official SDK methods only. No credentials are embedded in this fixture.
Future<Object?> verifyFunctions(Superso s,String functionId,String email,String password, {required String syncKey, required String asyncKey, required String cancelKey}) async {
  await s.auth.login(email:email,password:password);
  try {
    final sync=await s.functions.invoke<Object?>(functionId,{'name':'Ada'},idempotencyKey:syncKey,decoder:(v)=>v);
    final accepted=await s.functions.invokeAsync(functionId,{'name':'Ada'},idempotencyKey:asyncKey);
    final execution=await s.functions.getExecution(accepted.data.execution.id);
    final cancel=await s.functions.cancelExecution(execution.data.id,reason:'candidate verification',idempotencyKey:cancelKey);
    final terminal={FunctionExecutionState.succeeded,FunctionExecutionState.failed,FunctionExecutionState.timedOut,FunctionExecutionState.canceled,FunctionExecutionState.deadLetter}.contains(cancel.data.state);
    final result=terminal ? await s.functions.getResult<Object?>(execution.data.id,decoder:(v)=>v) : null;
    return {'sync':sync.data,'execution':execution.data,'cancel':cancel.data,'result':result?.data};
  } on SupersoError catch(e) { return {'status':e.status,'code':e.backendCode ?? e.code}; }
}
// Empty target policy until exact nonproduction tuples are separately approved.
void main()=>runApp(const MaterialApp(home:FunctionsApp()));
