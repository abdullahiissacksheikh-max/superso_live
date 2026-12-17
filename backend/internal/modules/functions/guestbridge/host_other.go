//go:build !linux

package guestbridge

import "context"

func (n *NativeConnector) Connect(context.Context, Binding) (ControlConn, error) {
	return nil, ErrUnavailable
}

func (n *NativeConnector) ConnectSource(context.Context, Binding) (ControlConn, error) {
	return nil, ErrUnavailable
}
