"""Build portable callable/endpoint traceability from analyzer inventories; no live claims."""
from pathlib import Path
import json,re,collections
root=Path(__file__).resolve().parents[1]
def read(n):return json.loads((root/'inventories'/f'{n}.json').read_text())
def write(n,v):(root/'inventories'/f'{n}.json').write_text(json.dumps(v,indent=2)+'\n')
rows=read('public-api'); routes=read('http-routes'); coverage=read('coverage')
domains={'auth':'authentication','ai':'ai-gateways','notification':'notifications','payment':'payments'}
endpoints=[]
for i,r in enumerate(routes):
 endpoints.append({'id':f'http-{i+1:03}','method':r['method'],'path':r['path'] or r['dynamicUrl'],'classification':'dynamic CDN' if not r['path'] else 'SDK-supported admin' if r['path'].startswith('/users') else 'SDK-supported HTTP','methodIds':[r['operation']],'source':r['site'],'requestSchema':r['wire'],'responseSchema':r['typeArguments']})
methods=[];bydomain=collections.defaultdict(list)
for row in rows:
 declarations=[row] if row['kind']=='function' else row.get('members',[])
 for m in declarations:
  if m['kind'] not in {'method','function','constructor','getter','operator','setter'}:continue
  owner=m.get('owner'); id=f"{owner}.{m['name']}" if owner else m['name'];parts=m['file'].split('/');domain=parts[2] if len(parts)>2 else 'core'
  ref=f"references/api/{domain}/{Path(m['file']).stem}.md"; linked=[e for e in endpoints if id in e['methodIds']]
  if owner == 'AuthModule' and m['name'] in {'register','login','logout','refresh','me','deleteAccount'}:
   linked=[e for e in endpoints if 'SessionModule.'+m['name'] in e['methodIds']]
   for e in linked:
    if id not in e['methodIds']:e['methodIds'].append(id)
  params=m.get('parameters',[]);args=', '.join((x['name']+': ' if x['named'] else '')+x['name'] for x in params)
  if m['kind']=='constructor':usage=f"{m['name']}({args})"
  elif m['kind']=='getter':usage=f"receiver.{m['name']}"
  elif m['kind']=='operator':usage=f"receiver {m['name']} {params[0]['name']}"
  else:usage=f"{'receiver.' if owner else ''}{m['name']}({args})"
  example=f"references/callable-examples/{domain}.md#{re.sub(r'[^a-z0-9 -]','',id.lower()).replace(' ','-')}"
  admin=any(e['classification']=='SDK-supported admin' for e in linked)
  server_payment=id in {'HppModule.refund','PaymentModule.reversal','PaymentModule.commit','PaymentModule.cancel','StripeModule.capturePaymentIntent','StripeModule.cancelPaymentIntent','StripeModule.createRefund'}
  deprecated=id in {'QueueModule.get','QueueModule.statistics','QueueModule.worker','QueueModule.history','NotificationModule.logs'}
  contract='deprecated dashboard-only: rejects with UnsupportedOperationError without a request (removed in 0.6.0)' if deprecated else 'HTTP' if linked else 'no direct fixed HTTP dispatch; local/model/delegating or socket interface; see source and domain guide'
  methods.append({'id':id,'kind':m['kind'],'service':domain,'signature':m['signature'],'parameters':params,'requestSchema':{'classification':contract,'dispatches':[{'endpointId':e['id'],'wire':e['requestSchema']} for e in linked],'declaration':ref,'serializers':'inventories/serialization.json'},'responseSchema':{'returnType':m.get('returnType',owner if m['kind']=='constructor' else 'see signature'),'models':'inventories/models-and-types.json','declaration':ref},'authentication':'signed-in app admin access token (users.* policy) or trusted server key' if admin else 'configured x-api-key and optional bearer on HTTP; local helpers need no credentials; sockets use configured credentials' if linked else 'local/helper classification; see domain guide for any socket connection credentials','permissions':'a signed-in app admin allowed by the project users.* policy for the action (PolicyDeniedError otherwise), or a trusted server key on your server; legacy users:admin keys keep working; never a public key in a client app' if admin else 'server-side authority (0.6.0): a trusted server or payments:server key on your server, or a signed-in user allowed by payments.merchant; otherwise TrustedKeyRequiredError (403 TRUSTED_KEY_REQUIRED)' if server_payment else 'server enforces service/key/user permissions for HTTP; SDK does not grant permissions' if linked else 'not a standalone HTTP permission boundary','errorBehavior':'references/transport-and-errors.md; decoder and local validation errors from source; OAuth start/complete disable retry' if linked else 'local constructor/serializer/validation or socket errors: see source declaration and domain guide','platforms':'references/platform-compatibility.md; Flutter dependency, no native capture plugin bundled','example':example,'source':f"{m['file']}:{m['line']}",'reference':ref,'verification':{'status':'source-inventoried; call-shape documented; HTTP adapters compiled where linked; no individual runtime claim','evidence':'evaluations/verification-0.7.0.md'},'endpointIds':[e['id'] for e in linked]})
  bydomain[domain].append(f"## {id}\n\nPublished `{m['file']}:{m['line']}`; [{id} declaration](../api/{domain}/{Path(m['file']).stem}.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.\n\n```dart\n{usage};\n```\n")
(root/'references/callable-examples').mkdir(exist_ok=True)
for domain,examples in bydomain.items():(root/'references/callable-examples'/f'{domain}.md').write_text(f'# {domain} callable examples\n\n'+ '\n'.join(examples))
examples=[{'path':str(p.relative_to(root)),'status':'analyzed and locally mocked; see verification report' if '/test/' in str(p) else 'compiled with exact 0.8.0; selected flows runtime tested','evidence':'evaluations/verification-0.7.0.md'} for p in sorted((root/'examples').rglob('*.dart')) if '.dart_tool' not in str(p) and '/build/' not in str(p)]
write('coverage-manifest',{'schemaVersion':1,'coverageInventoryVersion':'1','sdkVersion':'0.8.0','skillRevision':1,'counting':'Explicit public callables at their declaring root-exported class; inherited members counted once, field accessors and synthetic constructors excluded. HTTP endpoint denominator is normalized verb/path shape, not dispatch count. Call-shape examples are documentation, not all runtime tests.','interfaces':{'websocket':{'inventory':'inventories/websocket-events.json','surfaces':4,'upgradePaths':['/realtime','/media/signal']},'localCallableIds':[m['id'] for m in methods if not m['endpointIds']]},'methods':methods,'endpoints':endpoints,'examples':examples,'metrics':{'callablesByKind':dict(collections.Counter(m['kind'] for m in methods)),'callablesWithDocumentation':len(methods),'callablesWithUsageShape':len(methods),'httpDispatchRows':len(endpoints),'uniqueFixedHttpEndpoints':coverage['normalizedVerbAndPathShapes'],'dynamicCdn':1,'fullSourceInventory':coverage,'runtimeRouteCoverage':'evaluations/coverage-report.md; explicit selected mocks only'}})
print('Bridge:',len(methods),'callables;',len(endpoints),'HTTP dispatch rows')
