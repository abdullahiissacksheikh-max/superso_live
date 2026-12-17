#!/bin/sh
set -eu
case "$#" in
 0) ;;
 1) [ "$1" = --readiness ] || exit 64 ;;
 *) exit 64 ;;
esac
exec /usr/bin/python3 -I -B /superso/adapter.py "$@"
