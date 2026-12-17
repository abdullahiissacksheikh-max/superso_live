import 'dart:convert';
import 'dart:io';
import 'package:superso_flutter_sdk/superso_management.dart';
Future<void> main() async {
 final p=jsonDecode(await stdin.transform(utf8.decoder).join());
 final view=(await SupersoManagement(baseUrl:p['base'],projectId:p['project'],credentialProvider:()=>ManagementCredential(accessToken:p['grant'],projectId:p['project'])).security.wouldDeny.summary()).data;
 stdout.write(jsonEncode([for(final row in view.totals) {'policy':row.policy,'count':row.count}]));
}
