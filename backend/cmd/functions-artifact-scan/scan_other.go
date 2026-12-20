//go:build !linux

package main

import (
	"context"
	"io"
)

func clamScan(context.Context, policy, io.Reader) error { return denied }
