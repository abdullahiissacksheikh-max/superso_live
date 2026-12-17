"""Run the named disposable controls. No shared connections or provider settings."""
from pathlib import Path
import hashlib
import json
import os
import secrets
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
ENV = dict(HOME=str(Path.home()), PATH=os.environ['PATH'], TMPDIR='/tmp', GOENV='off',
           GOPROXY='off', GOTOOLCHAIN='go1.25.0', LANG='en_US.UTF-8', LC_ALL='en_US.UTF-8')
CASES = {
    'internal/managementauth': [
        'PGTransactionalGrantFenceSerializesRevocation', 'PGActorVersionInvalidatesGrantAndPrincipal',
        'PGDeviceGrantLifecycleAndRawHTTPBoundaries', 'PGCIPrincipalExpiryRevocationAndSourceConstraints',
        'PGAuditFailureRollsBackGrantAndRedemption', 'PGSelfRevocationIsIdempotentAndOnlyRevokesPossessedGrant'],
    'cmd/api': [
        'ManagementCompositeHTTPDevicePlanAndLiveDraft',
        'ManagementCompositeHTTPRawCredentialAndCurrentOwnerBoundaries',
        'ManagementCompositeHTTPQueuedWorkRechecksRealDelegation',
        'DashboardIntentCompositeRejectsForeignOwnersAndStaleSessions',
        'ManagementPhysicalCompositeHTTPUsesStoredGrantAndCore',
        'ProjectIndexLifecycleHTTPReceiptAuditRetryAndParentCascade'],
    'internal/modules/apikey/policy': [
        'FunctionsScopesAreExactAndNeedLegacyPermission','PermissionMatrixFollowsDocumentedHierarchy',
        'ExpiryBoundaryWithControlledClock','IPAllowlist','OriginAllowlist'],
    'internal/modules/realtime/engine': [
        'MediaDeliveryRechecksAudienceAndOrder', 'MediaUnsubscribeDuringAuthorization',
        'MediaDeliveryCancellationDoesNotBlockHub'],
    'internal/modules/apikey/tests': [
        'SecretRevealOnceAndRotation','PermissionMatrixDocumentedHierarchy','AllowedDomains',
        'AllowedIPsAndTrustedProxy','ExpiryOptionsBoundaryAndKeep','ArchiveRestore',
        'DeleteRemovesAllProjectDataOnly','DeleteFailsSafelyAndRetriesIdempotently',
        'ProjectObjectCleanupRetry','EveryProjectTableIsRemovedWithItsProject'],
    'internal/modules/media/tests': [
        'JobsAndSessionResourcesStayIsolated', 'EventAuthorizationF04', 'TenantIsolation',
        'HostAuthorizationAndRanks','F12CrossTenantIsolation','AfricasTalkingWebhookAuthGuard'],
    'internal/testsupport/providercheck': ['ExplicitRunOnly', 'LocalOnly'],
}


def run(*args, env=ENV, cwd=ROOT, timeout=120):
    result = subprocess.run(args, cwd=cwd, env=env, timeout=timeout,
                            stdin=subprocess.DEVNULL, capture_output=True)
    if result.returncode:
        raise RuntimeError(Path(args[0]).name + ' failed')
    return result.stdout


def receipts(data):
    expected = {('superso.io/core/'+pkg, 'Test'+case) for pkg in CASES for case in CASES[pkg]}
    passed, packages, failed = set(), set(), set()
    for line in data.splitlines():
        event = json.loads(line)
        action, pkg, test = event.get('Action'),event.get('Package'),event.get('Test')
        if action in ('fail','skip','build-fail'):
            failed.add((pkg or 'build', (test or '').split('/')[0]))
        if action == 'pass':
            if not test:
                packages.add(pkg)
            elif '/' not in test:
                passed.add((pkg,test))
    if failed or passed != expected or packages != {p for p,_ in expected}:
        raise RuntimeError('unverified named cases '+repr(sorted((expected-passed)|failed)))
    return sorted(passed)


def qualify():
    if ROOT != Path.home()/'Desktop/superso_final_integration':
        raise RuntimeError('requires dedicated integration worktree')
    base = ROOT/'.run'
    if base.resolve() != base:
        raise RuntimeError('unexpected fixture root')
    os.umask(0o077)
    base.mkdir(exist_ok=True)
    rev = run('git','rev-parse','HEAD').decode().strip()
    dirty = bool(run('git','status','--porcelain'))
    with tempfile.TemporaryDirectory(prefix='controls-',dir=base) as wd:
        work=Path(wd)
        # Exact same unshared path constraint as the full regression overlay.
        overlay={}
        for n,rel in enumerate(['internal/managementauth/integration_test.go',
                                'cmd/api/management_integration_test.go']):
            source=ROOT/'backend'/rel
            text=source.read_text()
            if text.count('/superso_live/.run/') != 1:
                raise RuntimeError('review fixture path change')
            copy=work/f'fixture{n}.go'
            copy.write_text(text.replace('/superso_live/.run/','/superso_final_integration/.run/'))
            overlay[str(source)]=str(copy)
        (work/'overlay.json').write_text(json.dumps({'Replace':overlay}))
        run('initdb','-U','postgres','-D',str(work/'pg'),'--no-locale','-E','UTF8','-A','trust')
        pg=['pg_ctl','-D',str(work/'pg'),'-w']
        run(*pg,'-l',str(work/'pg.log'),'-o',f"-k {work} -p 55510 -c listen_addresses=''","start")
        try:
            env=dict(ENV, GOFLAGS='-overlay='+str(work/'overlay.json'))
            for var,name in [('MGMT_AUTH_TEST_DSN','prog11_auth'),('MGMT_CORE_TEST_DSN','prog12_core'),
                             ('MEDIA_TEST_DATABASE_URL','prog_qa_media_migration_'+secrets.token_hex(16))]:
                run('createdb','-h',wd,'-p','55510','-U','postgres',name)
                env[var]=f'postgres:///{name}?host={work}&port=55510&user=postgres&sslmode=disable'
            pattern='^Test('+'|'.join(name for group in CASES.values() for name in group)+')$'
            proc=subprocess.run(['../local/go.sh','test','-json','-race','-count=1','-p','1',
                                 '-run',pattern,*['./'+p for p in CASES]],cwd=ROOT/'backend',env=env,
                                stdin=subprocess.DEVNULL,capture_output=True,timeout=360)
            cases=receipts(proc.stdout)
            if proc.returncode or rev != run('git','rev-parse','HEAD').decode().strip():
                raise RuntimeError('test process failed or revision changed')
        finally:
            run(*pg,'-m','fast','stop')
    result=dict(revision=rev, clean=not dirty and not run('git','status','--porcelain'),
                race=True, passed=cases, private_cluster_stopped=True,
                raw_digest=hashlib.sha256(proc.stdout).hexdigest())
    print(json.dumps(result,sort_keys=True))


if __name__=='__main__':
    qualify()
