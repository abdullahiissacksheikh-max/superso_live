#!/bin/sh
# Guest-image init only. Never execute on the workstation or API/worker host.
set -efu
mount -t proc proc /proc
# Kernel arguments are authored by the verified supervisor, never the manifest.
# Reject absent, duplicated or out-of-profile values rather than use defaults.
pool="" tmp_mib="" pids="" scratch_mib=""
for arg in $(cat /proc/cmdline); do
    case "$arg" in
        superso.pool|superso.tmp_mib|superso.pids|superso.scratch_mib|superso.pool=|superso.tmp_mib=|superso.pids=|superso.scratch_mib=) exit 78 ;;
        superso.pool=*) test -z "$pool"; pool=${arg#*=} ;;
        superso.tmp_mib=*) test -z "$tmp_mib"; tmp_mib=${arg#*=} ;;
        superso.pids=*) test -z "$pids"; pids=${arg#*=} ;;
        superso.scratch_mib=*) test -z "$scratch_mib"; scratch_mib=${arg#*=} ;;
    esac
done
case "$pool:$pids:$scratch_mib" in
    build:128:1024) test "$tmp_mib" = 64 ;;
    execution:64:0|readiness:64:0)
        case "$tmp_mib" in
            [1-9]|[1-5][0-9]|6[0-4]) ;;
            *) exit 78 ;;
        esac ;;
    *) exit 78 ;;
esac
mount -t devtmpfs devtmpfs /dev
if test "$pool" != build; then
    mount -t tmpfs -o size=108m,nosuid,nodev,mode=0755 tmpfs /app
    /superso/guest-unpack
    mount -o remount,ro,nosuid,nodev /app
fi
mount -t tmpfs -o size=${tmp_mib}m,nosuid,nodev,mode=0700 tmpfs /run/superso
mkdir /run/superso/tmp /run/superso/secrets
chown -R 10000:10000 /run/superso
# /tmp is a fixed image-owned symlink to /run/superso/tmp; one shared requested temporary-storage cap.
test -L /tmp
test "$(readlink /tmp)" = /run/superso/tmp
if test "$pool" = build; then
    # Image qualification proves an empty, exactly 1GiB ext4 workspace template.
    # A fresh private copy is the only writable block device supplied by host.
    test "$(blockdev --getsize64 /dev/vdb)" = 1073741824
    mount -t ext4 -o rw,nosuid,nodev /dev/vdb /workspace
    chown 10000:10000 /workspace
fi
test -x /superso/guest-agent
test -x /superso/adapter
ulimit -n 64
# util-linux prlimit works with dash as well as BusyBox. Set both hard and soft caps.
# The separately qualified vsock agent creates adapter descriptors3/4. It must
# accept exactly one trusted supervisor exchange, never expose worker authority.
exec /usr/bin/prlimit --nproc="$pids:$pids" -- /usr/bin/setpriv --reuid 10000 --regid 10000 --clear-groups --no-new-privs /superso/guest-agent /superso/adapter
