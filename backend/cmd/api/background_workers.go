package main

import (
	"errors"
	"strings"
)

// backgroundWorkerPolicy controls startup, without changing persisted jobs.
// Provider request paths and egress isolation remain separate controls.
type backgroundWorkerPolicy struct{ enabled map[string]bool }

var backgroundWorkerNames = [...]string{"management", "infrastructure", "notification_queue", "notification_schedule", "media_sweeper"}

func (p backgroundWorkerPolicy) Enabled(name string) bool { return p.enabled[name] }

// workerPolicy keeps the all-enabled default in every environment. Only exact
// nonproduction modes permit explicit selection or disablement. Fixed errors
// avoid disclosing configuration values through startup logs.
func workerPolicy(appEnv, raw string) (backgroundWorkerPolicy, error) {
	p := backgroundWorkerPolicy{enabled: make(map[string]bool, len(backgroundWorkerNames))}
	value := strings.TrimSpace(raw)
	if value == "" || value == "all" {
		for _, name := range backgroundWorkerNames {
			p.enabled[name] = true
		}
		return p, nil
	}
	switch appEnv {
	case "development", "staging", "test":
	default:
		return backgroundWorkerPolicy{}, errors.New("background worker selection requires an explicit nonproduction environment")
	}
	if value == "none" {
		return p, nil
	}
	known := make(map[string]bool, len(backgroundWorkerNames))
	for _, name := range backgroundWorkerNames {
		known[name] = true
	}
	for _, item := range strings.Split(value, ",") {
		name := strings.TrimSpace(item)
		if !known[name] || p.enabled[name] {
			return backgroundWorkerPolicy{}, errors.New("invalid or duplicate background worker selection")
		}
		p.enabled[name] = true
	}
	return p, nil
}
