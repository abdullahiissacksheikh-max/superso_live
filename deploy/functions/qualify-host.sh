#!/bin/sh
# Read-only preflight, not OP01 qualification or permission to boot a guest.
set -eu
exec python3 -I - <<'PY'
import fcntl, hashlib, json, os, platform, shutil, stat, sys
system = platform.system().lower()
arch = {'x86_64':'amd64','aarch64':'arm64','arm64':'arm64'}.get(platform.machine(), platform.machine())
report = {'os':system,'arch':arch,'kernel_release':platform.release(),'qualification':'NOT_QUALIFIED','guest_started':False}
if system == 'linux':
    try:
        with open('/etc/machine-id','rb') as f:
            report['host_id'] = hashlib.sha256(f.read().strip()).hexdigest()
    except OSError:
        report['host_id_available'] = False
    try:
        with open('/proc/cpuinfo',encoding='utf8') as f:
            flags=f.read().split()
        report['hardware_virtualization_flag'] = any(x in flags for x in ('vmx','svm'))
    except OSError:
        report['hardware_virtualization_flag'] = False
    try:
        fd=os.open('/dev/kvm',os.O_RDWR | os.O_CLOEXEC)
        try:
            report['kvm_character_device']=stat.S_ISCHR(os.fstat(fd).st_mode)
            report['kvm_api_version']=fcntl.ioctl(fd,0xAE00,0)
        finally:
            os.close(fd)
    except OSError:
        report['kvm_character_device']=False
    try:
        with open('/sys/fs/cgroup/cgroup.controllers',encoding='utf8') as f:
            controllers=f.read().split()
        report['required_cgroup_v2_controllers']=all(x in controllers for x in ('cpu','memory','pids'))
    except OSError:
        report['required_cgroup_v2_controllers']=False
else:
    report['kvm_character_device']=False
report['tools_present']={x:shutil.which(x) is not None for x in ('firecracker','jailer')}
report['remaining_gates']=['signed host/image/adapter receipts','OP01 hostile corpus','OP02–OP09 operational evidence','independent approval']
print(json.dumps(report,sort_keys=True))
ready=system=='linux' and arch=='amd64' and report.get('kvm_character_device') and report.get('kvm_api_version')==12 and report.get('required_cgroup_v2_controllers') and all(report['tools_present'].values())
sys.exit(0 if ready else 3)
PY
