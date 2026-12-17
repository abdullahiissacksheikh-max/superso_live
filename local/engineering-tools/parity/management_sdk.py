"""Offline inventory of the two typed management clients' request calls.

Only the current direct-call grammar is supported. Check the transport templates
before composing paths. The main parity gate compares these rows with Core.
"""
from pathlib import Path
import re


CLIENTS = {
    'js': 'supersosdk/src/management/client.ts',
    'flutter': 'superso_flutter_sdk/lib/src/management/client.dart',
}
TRANSPORT = {
    'js': (
        'this.projectId = uuid(options.projectId);',
        'auth = true, global = false)',
        "const url = new URL(`${this.base}/management${global ? '' : `/projects/${this.projectId}`}${path}`);",
        'this.fetcher(url, { method,',
    ),
    'flutter': (
        'managementUuid(projectId);',
        'bool auth = true, bool global = false}',
        "final uri = Uri.parse( '$_base/management${global ? '' : '/projects/$projectId'}$path') .replace(queryParameters:",
        '_sender(ManagementHttpRequest( method: method, uri: uri,',
    ),
}
PARAMETERS = {
    'js': {'id(resourceId)', 'id(planId)', 'id(operationId)', 'scope(ruleScope)', 'segment(name)'},
    'flutter': {'managementId(id)', 'managementId(planId)', 'managementScope(scope)', 'name.wire'},
}
BOOTSTRAP = {'/authorizations', '/token', '/revoke'}
TOKEN = re.compile(r"""//[^\n]*|/\*.*?\*/|'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|`(?:\\.|[^`\\])*`|\w+|\S""", re.S)


def _arguments(tokens, start):
    """Split top-level arguments, retaining nested objects, lambdas and calls."""
    end = [')']
    pairs = {'(': ')', '{': '}', '[': ']'}
    args = []
    current = []
    for token in tokens[start:]:
        if token in pairs:
            end.append(pairs[token])
        elif token in (')', '}', ']'):
            if token != end.pop():
                raise ValueError('unbalanced request arguments')
            if not end:
                return args + ([current] if current else [])
        elif token == ',' and len(end) == 1:
            args.append(current)
            current = []
            continue
        current.append(token)
    raise ValueError('unterminated request')


def _route(sdk, args):
    if len(args) < 2 or len(args[0]) != 1 or len(args[1]) != 1:
        raise ValueError('expected literal method and path')
    verb, literal = args[0][0], args[1][0]
    if not re.fullmatch(r"'(GET|POST|PUT|DELETE|PATCH)'", verb):
        raise ValueError('unsupported method')
    method = verb[1:-1]
    if literal[0] not in ("'`" if sdk == 'js' else "'") or not literal.startswith('/', 1):
        raise ValueError('unsupported path literal')
    path = literal[1:-1]
    if ':p' in path:
        raise ValueError('literal parameter marker in request path')
    if sdk == 'flutter' or literal[0] == '`':
        for expression in PARAMETERS[sdk]:
            path = path.replace('${' + expression + '}', ':p')
    if not re.fullmatch(r'(?:/(?:[a-z][a-z0-9-]*|:p))+', path):
        raise ValueError('unknown path or interpolation')

    # Global dispatch is explicit, and revoke still requires authentication.
    bootstrap = path in BOOTSTRAP
    if bootstrap and method != 'POST':
        raise ValueError('unexpected authorization method')
    if sdk == 'js':
        expected = [['true' if path == '/revoke' else 'false'], ['true']] if bootstrap else []
        if args[5:] != expected or any(arg[:3] == ['.', '.', '.'] for arg in args):
            raise ValueError('unexpected positional auth/global flags')
    else:
        flags = [arg for arg in args[2:] if arg and arg[0] in ('auth', 'global')]
        expected = [['global', ':', 'true']] if bootstrap else []
        if bootstrap and path != '/revoke':
            expected.insert(0, ['auth', ':', 'false'])
        if flags != expected:
            raise ValueError('unexpected named auth/global flags')
    return method, ('/management' if bootstrap else '/management/projects/:p') + path


def extract(repo: Path) -> dict:
    failures = []
    result = {'failures': failures}
    for sdk, filename in CLIENTS.items():
        rows = result[sdk] = []
        client = repo / filename
        transport = client.with_name('transport' + client.suffix)
        try:
            source = client.read_text(encoding='utf-8')
            template = transport.read_text(encoding='utf-8')
        except (OSError, UnicodeError):
            failures.append(f'{filename}: unreadable management client or transport')
            continue
        template = re.sub(r'/\*.*?\*/|//[^\n]*', '', template, flags=re.S)
        template = ' '.join(template.split())
        if any(template.count(part) != 1 for part in TRANSPORT[sdk]):
            failures.append(f'{transport.relative_to(repo)}: unrecognized management transport')
            continue
        matches = [m for m in TOKEN.finditer(source) if not m[0].startswith(('//', '/*'))]
        tokens = [m[0] for m in matches]
        receiver = ['this', '.', 'transport'] if sdk == 'js' else ['_t']
        seen = set()
        for i, token in enumerate(tokens):
            if token in ("'request'", '"request"') and tokens[i-1] == '[':
                failures.append(f'{filename}: indirect request call')
            if token != 'request' or tokens[i-1] != '.' or tokens[i-3:i] == ['.', '.', '.']:
                continue
            site = f'{filename}:{source.count(chr(10), 0, matches[i].start()) + 1}'
            try:
                if tokens[i-1-len(receiver):i-1] != receiver:
                    raise ValueError('unknown management receiver')
                j = i + 1
                if tokens[j:j+1] == ['<']:
                    while j < len(tokens) and tokens[j] not in ('(', ';'):
                        j += 1
                    if tokens[j-1] != '>':
                        raise ValueError('unknown request type arguments')
                if tokens[j:j+1] != ['(']:
                    raise ValueError('indirect request call')
                method, path = _route(sdk, _arguments(tokens, j+1))
                if (method, path) in seen:
                    raise ValueError('duplicate management route')
                seen.add((method, path))
                rows.append(dict(method=method, path=path, kind='http', site=site))
            except ValueError as error:
                failures.append(f'{site}: {error}')
        if len(seen) < 49 or any(('POST', '/management' + p) not in seen for p in BOOTSTRAP):
            failures.append(f'{filename}: incomplete management dispatch inventory ({len(seen)})')
    return result
