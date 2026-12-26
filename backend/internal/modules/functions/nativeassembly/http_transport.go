package nativeassembly

import (
	"context"
	"errors"
	"net"
	h "superso.io/core/internal/modules/functions/httpingress"
	"superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

type HTTPTransport h.Transport

func (t HTTPTransport) valid(enabled bool) bool {
	if !enabled {
		return t == HTTPTransport{}
	}
	return h.Transport(t).Valid()
}

// RunWithHTTP starts the optional private signed event socket only when the
// same native worker engine and qualified DB are running under this supervisor.
func (s Supervised) RunWithHTTP(ctx context.Context, j Jobs, l net.Listener, observe func(Batch, error)) error {
	if ctx == nil || missing(l) {
		return w.ErrUnavailable
	}
	if s.HTTPTransport == (HTTPTransport{}) && (s.Config.triggerJobs == nil || s.Config.triggerJobs.HTTP == nil) {
		return j.RunControl(ctx, l, s.Authority, s.Interval, observe)
	}
	defer l.Close()
	db := s.Config.Services.DB
	v := s.Config.triggerJobs
	policy, ok := s.Authority.(*supervisorproof.Policy)
	if !ok || policy == nil || policy.DB != db || policy.Stage != "development" && policy.Stage != "staging" && policy.Stage != "production" || v == nil || v.HTTP == nil || v.DB != db || j.Runtime == nil || j.Runtime.graph == nil || j.Runtime.graph.Engine == nil || j.Runtime.graph.Engine.TriggerVerifier != v || j.Runtime.graph.Engine.DB != db {
		return w.ErrUnavailable
	}
	check := func(c context.Context) error {
		if migrations.CheckHTTPStage(c, db) != nil || policy.CheckWorkerControl(c, db) != nil {
			return w.ErrUnavailable
		}
		return nil
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	done, err := h.Transport(s.HTTPTransport).Start(ctx, check, v.HTTP.Admit)
	if err != nil {
		return err
	}
	other := make(chan error, 1)
	go func() { defer stop(); other <- <-done }()
	e := j.RunControl(ctx, l, s.Authority, s.Interval, observe)
	stop()
	return errors.Join(e, <-other)
}
