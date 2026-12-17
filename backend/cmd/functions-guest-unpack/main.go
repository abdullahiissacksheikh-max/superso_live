// Image-only init helper. No user arguments or host path overrides.
package main

import (
	"io"
	"os"
	"runtime"
	"superso.io/core/internal/modules/functions/artifact"
)

func main() {
	if runtime.GOOS != "linux" || os.Getppid() != 1 || len(os.Args) != 1 {
		os.Exit(78)
	}
	f, e := os.Open("/dev/vdb")
	if e != nil {
		os.Exit(78)
	}
	defer f.Close()
	n, e := f.Seek(0, io.SeekEnd)
	if e != nil {
		os.Exit(78)
	}
	dst, e := os.OpenRoot("/app")
	if e != nil {
		os.Exit(78)
	}
	defer dst.Close()
	if artifact.UnpackDrive(f, n, dst) != nil {
		os.Exit(78)
	}
}
