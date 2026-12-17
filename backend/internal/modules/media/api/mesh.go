package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"net"
	"regexp"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
	"superso.io/core/internal/modules/media/service"
)

// Match only session-scoped API traffic and the three authenticated callbacks.
// The ordinary application router still enforces every authorization check.
const uuidSegment = "[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}"

var ownerPath = regexp.MustCompile("^/(v1/media/signal|internal/(rtmp|sip|sip/africastalking)/webhook|(v1|api/v1/projects/" + uuidSegment + ")/media/(sessions|voice-rooms)/" + uuidSegment + "(/[a-zA-Z0-9_-]+)*/?)$")

type OwnerListener struct {
	listener net.Listener
	server   *fasthttp.Server
	Done     <-chan error
}

func PrepareOwnerListener(app *fiber.App, svc *service.MediaServices) (*OwnerListener, error) {
	address, config := svc.OwnerServerTLS()
	if config == nil {
		return &OwnerListener{}, nil
	}
	ln, err := tls.Listen("tcp", address, config)
	if err != nil {
		return nil, err
	}
	handler := app.Handler()
	srv := &fasthttp.Server{ReadTimeout: 10 * time.Second, IdleTimeout: 20 * time.Second, MaxRequestBodySize: app.Config().BodyLimit, Handler: func(c *fasthttp.RequestCtx) {
		path := c.URI().PathOriginal()
		if !bytes.Equal(path, c.Path()) || !ownerPath.Match(path) || len(c.Request.Header.Peek(ownerEpochHeader)) == 0 {
			c.Error("not found", 404)
			return
		}
		handler(c)
	}}
	done := make(chan error, 1)
	app.Hooks().OnListen(func(fiber.ListenData) error {
		go func() { done <- srv.Serve(ln); close(done) }()
		return nil
	})
	return &OwnerListener{listener: ln, server: srv, Done: done}, nil
}

func (l *OwnerListener) Shutdown(ctx context.Context) error {
	if l.server == nil {
		return nil
	}
	defer l.listener.Close()
	return l.server.ShutdownWithContext(ctx)
}
