//go:build !linux

package supervisor

import "os"

func hostLayout(Config) bool                  { return false }
func bindNative(*Plan) (*nativeLayout, error) { return nil, ErrUnqualified }
func (*nativeLayout) close() error            { return ErrUnqualified }
func (*nativeLayout) stop(*os.Process) error  { return ErrUnqualified }
