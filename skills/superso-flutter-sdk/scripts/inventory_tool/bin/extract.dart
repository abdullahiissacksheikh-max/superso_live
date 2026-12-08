import 'dart:convert';
import 'dart:io';

import 'package:analyzer/dart/analysis/results.dart';

import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:path/path.dart' as p;

typedef Row = Map<String, Object?>;

bool isPublic(String name) => !name.startsWith('_');

void main(List<String> args) {
  if (args.length != 2) {
    throw ArgumentError('Usage: dart run bin/extract.dart PACKAGE INVENTORIES');
  }
  final root = p.absolute(args.first);
  final output = Directory(args.last)..createSync(recursive: true);
  final files =
      Directory(p.join(root, 'lib'))
          .listSync(recursive: true)
          .whereType<File>()
          .where((file) => file.path.endsWith('.dart'))
          .toList()
        ..sort((a, b) => a.path.compareTo(b.path));
  final libraries = <String, LibraryScan>{};
  for (final file in files) {
    final rel = p.relative(file.path, from: root);
    libraries[rel] = LibraryScan(rel, file.readAsStringSync())..scan();
  }
  Map<String, Row> exports(String file, [Set<String> ancestors = const {}]) {
    if (ancestors.contains(file)) throw StateError('Export cycle at $file');
    final library = libraries[file]!;
    final all = {for (final r in library.declarations) r['name']! as String: r};
    for (final directive in library.exports) {
      final target = directive['target']! as String;
      final incoming = exports(target, {...ancestors, file});
      for (final combinator in directive['combinators']! as List<Row>) {
        final names = combinator['names']! as List<String>;
        incoming.removeWhere(
          (key, _) => combinator['kind'] == 'show'
              ? !names.contains(key)
              : names.contains(key),
        );
      }
      for (final entry in incoming.entries) {
        if (all.containsKey(entry.key) &&
            !identical(all[entry.key], entry.value)) {
          throw StateError('Conflicting export ${entry.key} at $file');
        }
        all[entry.key] = entry.value;
      }
    }
    return all;
  }

  final entrypoints = libraries.keys
      .where((f) => !f.startsWith('lib/src/'))
      .toList();
  final rootExports = <String, Row>{};
  for (final file in entrypoints) {
    rootExports.addAll(exports(file));
  }
  final public = rootExports.values.toList()
    ..sort((a, b) => (a['name']! as String).compareTo(b['name']! as String));
  final dispatches = libraries.values.expand((l) => l.http).toList();
  final calls = libraries.values.expand((l) => l.helperCalls).toList();
  void write(String filename, Object value) {
    File(p.join(output.path, '$filename.json')).writeAsStringSync(
      '${const JsonEncoder.withIndent('  ').convert(value)}\n',
    );
  }

  write('public-api', public);
  write('libraries', [
    for (final l in libraries.values)
      {
        'file': l.file,
        'entrypoint': entrypoints.contains(l.file),
        'exports': l.exports,
        'publicDeclarations': [for (final d in l.declarations) d['name']],
        'exportNamespace': exports(l.file).keys.toList()..sort(),
      },
  ]);
  write('internal-library-declarations', [
    for (final l in libraries.values)
      for (final d in l.declarations)
        if (!identical(rootExports[d['name']], d)) d,
  ]);
  write('http-dispatches', dispatches);
  write('dispatch-helper-calls', calls);
  write(
    'transport-sites',
    libraries.values.expand((l) => l.transports).toList(),
  );
  write(
    'serialization',
    libraries.values.expand((l) => l.serializers).toList(),
  );
  stdout.writeln(
    '${libraries.length} libraries, ${public.length} root symbols, '
    '${dispatches.length} SDK HTTP call sites',
  );
}

class LibraryScan extends RecursiveAstVisitor<void> {
  LibraryScan(this.file, this.source)
    : result = parseString(
        content: source,
        path: file,
        throwIfDiagnostics: true,
      );
  final String file;
  final String source;
  final ParseStringResult result;
  final declarations = <Row>[];
  final exports = <Row>[];
  final http = <Row>[];
  final helperCalls = <Row>[];
  final transports = <Row>[];
  final serializers = <Row>[];

  int line(int offset) => result.lineInfo.getLocation(offset).lineNumber;
  String text(AstNode n) => source.substring(n.offset, n.end);
  String prefix(AnnotatedNode n, int end) => source
      .substring(n.firstTokenAfterCommentAndMetadata.offset, end)
      .trimRight();
  List<String> annotations(AnnotatedNode n) => n.metadata.map(text).toList();

  void scan() {
    for (final directive
        in result.unit.directives.whereType<ExportDirective>()) {
      if (directive.configurations.isNotEmpty) {
        throw StateError('Conditional export requires review at $file');
      }
      exports.add({
        'target': p.normalize(
          p.join(p.dirname(file), directive.uri.stringValue!),
        ),
        'line': line(directive.offset),
        'combinators': [
          for (final c in directive.combinators)
            if (c is ShowCombinator)
              {
                'kind': 'show',
                'names': c.shownNames.map((n) => n.name).toList(),
              }
            else if (c is HideCombinator)
              {
                'kind': 'hide',
                'names': c.hiddenNames.map((n) => n.name).toList(),
              },
        ],
      });
    }
    for (final n in result.unit.declarations) {
      switch (n) {
        case ClassDeclaration():
          addType(n, n.name.lexeme, 'class', n.leftBracket.offset, n.members);
        case EnumDeclaration():
          addType(
            n,
            n.name.lexeme,
            'enum',
            n.leftBracket.offset,
            n.members,
            constants: [
              for (final c in n.constants)
                row(c, c.name.lexeme, 'enumValue', prefix(c, c.end)),
            ],
          );
        case MixinDeclaration():
          addType(n, n.name.lexeme, 'mixin', n.leftBracket.offset, n.members);
        case ExtensionDeclaration():
          final name = n.name?.lexeme;
          if (name != null)
            addType(n, name, 'extension', n.leftBracket.offset, n.members);
        case ExtensionTypeDeclaration():
          addType(
            n,
            n.name.lexeme,
            'extensionType',
            n.leftBracket.offset,
            n.members,
          );
        case FunctionDeclaration():
          if (isPublic(n.name.lexeme)) {
            declarations.add(
              row(
                n,
                n.name.lexeme,
                n.isGetter
                    ? 'getter'
                    : n.isSetter
                    ? 'setter'
                    : 'function',
                prefix(n, n.functionExpression.body.offset),
                parameters: n.functionExpression.parameters,
                returns: n.returnType,
              ),
            );
          }
        case TypeAlias():
          if (isPublic(n.name.lexeme)) {
            declarations.add(
              row(n, n.name.lexeme, 'typedef', prefix(n, n.end)),
            );
          }
        case TopLevelVariableDeclaration():
          declarations.addAll(fields(n, n.variables, 'variable'));
        default:
          throw StateError(
            'Unclassified declaration ${n.runtimeType} at $file:${line(n.offset)}',
          );
      }
    }
    result.unit.accept(this);
  }

  String parameterType(FormalParameter parameter, AnnotatedNode declaration) {
    final actual = parameter is DefaultFormalParameter
        ? parameter.parameter
        : parameter;
    if (actual is SimpleFormalParameter)
      return actual.type?.toSource() ?? 'dynamic';
    if (actual is FieldFormalParameter) {
      if (actual.type != null) return actual.type!.toSource();
      final container = declaration.parent;
      final fields = switch (container) {
        ClassDeclaration() => container.members,
        EnumDeclaration() => container.members,
        _ => <ClassMember>[],
      };
      for (final field in fields.whereType<FieldDeclaration>()) {
        if (field.fields.variables.any(
          (v) => v.name.lexeme == actual.name.lexeme,
        )) {
          return field.fields.type?.toSource() ??
              'inferred from field initializer';
        }
      }
      return 'field formal; see enclosing declaration';
    }
    if (actual is FunctionTypedFormalParameter) {
      return '${actual.returnType?.toSource() ?? 'dynamic'} Function${actual.typeParameters?.toSource() ?? ''}${actual.parameters.toSource()}${actual.question != null ? '?' : ''}';
    }
    return 'see exact parameter signature';
  }

  Row row(
    AnnotatedNode n,
    String name,
    String kind,
    String signature, {
    FormalParameterList? parameters,
    TypeAnnotation? returns,
    bool? isStatic,
    String? owner,
  }) => {
    'name': name,
    'kind': kind,
    'file': file,
    'line': line(n.firstTokenAfterCommentAndMetadata.offset),
    'signature': signature,
    if (owner != null) 'owner': owner,
    if (isStatic != null) 'static': isStatic,
    if (returns != null) 'returnType': text(returns),
    if (n.metadata.isNotEmpty) 'annotations': annotations(n),
    if (parameters != null)
      'parameters': [
        for (final a in parameters.parameters)
          {
            'name': a.name?.lexeme,
            'signature': text(a),
            'type': parameterType(a, n),
            'named': a.isNamed,
            'required': a.isRequired,
            if (a is DefaultFormalParameter && a.defaultValue != null)
              'default': text(a.defaultValue!),
          },
      ],
  };

  List<Row> fields(
    AnnotatedNode n,
    VariableDeclarationList list,
    String kind, {
    String? owner,
    bool? isStatic,
  }) => [
    for (final v in list.variables.where((v) => isPublic(v.name.lexeme)))
      {
        ...row(
          n,
          v.name.lexeme,
          kind,
          '${source.substring(n.firstTokenAfterCommentAndMetadata.offset, list.variables.first.offset)}${text(v)}',
          owner: owner,
          isStatic: isStatic,
        ),
        'line': line(v.name.offset),
        if (list.type != null) 'type': text(list.type!),
      },
  ];

  void addType(
    AnnotatedNode n,
    String name,
    String kind,
    int end,
    Iterable<ClassMember> members, {
    List<Row> constants = const [],
  }) {
    if (!isPublic(name)) return;
    final rows = <Row>[...constants];
    for (final member in members) {
      if (member is ConstructorDeclaration &&
          isPublic(member.name?.lexeme ?? name)) {
        final ctor = member.name?.lexeme;
        rows.add(
          row(
            member,
            ctor == null ? name : '$name.$ctor',
            'constructor',
            prefix(member, member.parameters.end),
            owner: name,
            parameters: member.parameters,
          ),
        );
        if (ctor != null && ctor.startsWith('from')) {
          serializers.add({
            'owner': name,
            'file': file,
            'line': line(member.parameters.end),
            'name': ctor,
            'implementation': source
                .substring(member.parameters.end, member.end)
                .trim(),
          });
        }
      } else if (member is MethodDeclaration && isPublic(member.name.lexeme)) {
        rows.add(
          row(
            member,
            member.name.lexeme,
            member.isGetter
                ? 'getter'
                : member.isSetter
                ? 'setter'
                : member.isOperator
                ? 'operator'
                : 'method',
            prefix(member, member.body.offset),
            owner: name,
            parameters: member.parameters,
            returns: member.returnType,
            isStatic: member.isStatic,
          ),
        );
        if (member.name.lexeme.startsWith('toJson') ||
            member.name.lexeme.startsWith('fromJson')) {
          serializers.add({
            'owner': name,
            'file': file,
            'line': line(member.body.offset),
            'name': member.name.lexeme,
            'implementation': text(member.body),
          });
        }
      } else if (member is FieldDeclaration) {
        rows.addAll(
          fields(
            member,
            member.fields,
            'field',
            owner: name,
            isStatic: member.isStatic,
          ),
        );
      }
    }
    declarations.add({...row(n, name, kind, prefix(n, end)), 'members': rows});
  }

  Row call(MethodInvocation n) {
    String? owner;
    String? method;
    for (AstNode? a = n.parent; a != null; a = a.parent) {
      if (a is MethodDeclaration) method ??= a.name.lexeme;
      if (a is FunctionDeclaration) method ??= a.name.lexeme;
      if (a is ConstructorDeclaration)
        method ??= a.name?.lexeme ?? a.returnType.toSource();
      if (a is ClassDeclaration) owner ??= a.name.lexeme;
    }
    final args = n.argumentList.arguments;
    return {
      'file': file,
      'line': line(n.methodName.offset),
      'owner': owner,
      'operation': method,
      'callee': n.methodName.name,
      'target': n.realTarget == null ? null : text(n.realTarget!),
      'typeArguments': n.typeArguments?.arguments.map(text).toList(),
      'arguments': args.map(text).toList(),
      'named': {
        for (final a in args.whereType<NamedExpression>())
          a.name.label.name: text(a.expression),
      },
    };
  }

  @override
  void visitMethodInvocation(MethodInvocation n) {
    final name = n.methodName.name;
    const verbs = {
      'get': 'GET',
      'post': 'POST',
      'patch': 'PATCH',
      'put': 'PUT',
      'delete': 'DELETE',
      'postMultipart': 'POST',
      'send': null,
    };
    final target = n.realTarget?.toSource();
    if (verbs.containsKey(name) &&
        (target == '_client' || target == 'client')) {
      final args = n.argumentList.arguments;
      final send = name == 'send';
      http.add({
        ...call(n),
        'method': send ? text(args.first) : verbs[name],
        'pathExpression': text(args[send ? 1 : 0]),
      });
    }
    if (name == 'get' && target == 'http') {
      http.add({
        ...call(n),
        'method': 'GET',
        'pathExpression': text(n.argumentList.arguments.first),
        'transport': 'absolute URL through package:http',
      });
    }
    if (name.startsWith('_') &&
        (file.endsWith('/media_module.dart') ||
            file.endsWith('/notification_module.dart') ||
            file.endsWith('/payment_module.dart'))) {
      helperCalls.add(call(n));
    }
    if (name == 'resolveUrl' ||
        (name == 'connect' && target == 'WebSocketChannel') ||
        (name == 'send' && target == '_http'))
      transports.add(call(n));
    super.visitMethodInvocation(n);
  }
}
