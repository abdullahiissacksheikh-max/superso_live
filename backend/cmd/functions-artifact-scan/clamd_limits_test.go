package main

import (
	"archive/zip"
	"bytes"
	"net"
	"os"
	"testing"
)

// P2 against a REAL clamd (disposable VM): content beyond MaxFileSize with an
// EICAR test string at its end must NOT be answered "stream: OK"; with
// AlertExceedsMax it is a detection. SKIP, NOT A PASS without CLAMD_SOCKET.
func TestOverLimitArchiveIsRefused(t *testing.T) {
	sock := os.Getenv("CLAMD_SOCKET")
	if sock == "" {
		t.Skip("SKIP, NOT A PASS: needs CLAMD_SOCKET of a disposable clamd with the pinned clamd.conf")
	}
	eicar := []byte(`X5O!P%@AP[4\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*`)
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, _ := w.CreateHeader(&zip.FileHeader{Name: "big.bin", Method: zip.Store})
	f.Write(make([]byte, 111<<20)) // > MaxFileSize 110M
	f.Write(eicar)
	w.Close()
	c, e := net.Dial("unix", sock)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	if protocol(c, policy{}, bytes.NewReader(b.Bytes())) == nil {
		t.Fatal("over-limit archive answered stream: OK")
	}
	small := []byte("print(1)\n")
	c2, _ := net.Dial("unix", sock)
	defer c2.Close()
	if protocol(c2, policy{}, bytes.NewReader(small)) != nil {
		t.Fatal("clean small input refused (daemon misconfigured?)")
	}
}
