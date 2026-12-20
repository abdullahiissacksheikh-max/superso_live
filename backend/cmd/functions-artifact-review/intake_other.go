//go:build !linux

package main

const intakeUnit = "/run/credentials/superso-artifact-intake.service"

func intake() error { return denied }
