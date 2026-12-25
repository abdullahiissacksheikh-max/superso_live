//go:build !linux

package main

func intake(string, string) error { return denied }
