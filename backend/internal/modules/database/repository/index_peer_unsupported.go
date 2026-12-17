//go:build !darwin && !linux

package repository

import "net"

func socketOwner(string, bool) (int, error) { return -1, errWorker }
func indexPeer(*net.UnixConn, int) bool     { return false }
