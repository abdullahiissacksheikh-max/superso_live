package guestbridge

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"testing"
)

type serviceFixture struct{ calls int }

func (f *serviceFixture) Invoke(_ context.Context, b Binding, o Operation) (json.RawMessage, error) {
	f.calls++
	if o.Action != "ai.chat" || b.ExecutionID == nil {
		return nil, ErrProtocol
	}
	return json.RawMessage(`{"answer":42}`), nil
}
func TestBrokerFencesGuestIdentityAndRevocation(t *testing.T) {
	for _, variant := range []string{"valid", "foreign", "revoked"} {
		t.Run(variant, func(t *testing.T) {
			f := setup(t)
			a, b := pair(t)
			defer b.Close()
			service := new(serviceFixture)
			g := &guard{}
			if variant == "revoked" {
				g.denyAt = 2
			}
			host := Host{Broker: service, Guard: g}
			done := make(chan struct{})
			go func() { defer close(done); host.serveBroker(context.Background(), a, f.a.Binding) }()
			id := uuid.New()
			op := map[string]any{"operation_id": id, "action": "ai.chat", "resource": "ai/chat", "input": map[string]any{"messages": []int{1}}}
			if variant == "foreign" {
				op["execution_id"] = uuid.New()
			}
			if e := writeJSON(b, op); e != nil {
				t.Fatal(e)
			}
			b.CloseWrite()
			out, e := readOne(b)
			<-done
			if variant == "valid" {
				var response struct {
					ID     uuid.UUID `json:"operation_id"`
					OK     bool
					Output struct{ Answer int }
				}
				if e != nil || json.Unmarshal(out, &response) != nil || !response.OK || response.ID != id || response.Output.Answer != 42 {
					t.Fatal("wrong response")
				}
			} else if e == nil || (variant == "foreign" && service.calls != 0) {
				t.Fatal("untrusted response")
			}
		})
	}
}

type dualChannel struct {
	connector
	service ControlConn
}

func (c dualChannel) ConnectBroker(context.Context, Binding) (ControlConn, error) {
	return c.service, nil
}
func TestExecutionOpensBrokerPortEvenWithoutGrants(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		f := setup(t)
		a, b := pair(t)
		c, d := pair(t)
		h, st := hostFixture(f, a)
		h.Connector = dualChannel{connector{a}, c}
		if enabled {
			h.Broker = new(serviceFixture)
		}
		done := make(chan error, 1)
		go func() {
			defer b.Close()
			defer d.Close()
			done <- serve(context.Background(), b, f.profile, fakeRunner(func(context.Context, Assignment, io.Writer, io.Writer) ([]byte, error) {
				if enabled {
					if writeJSON(d, Operation{uuid.New(), "ai.chat", "ai/chat", json.RawMessage(`{}`)}) != nil {
						return nil, ErrProtocol
					}
				}
				_, err := readOne(d)
				if (err == nil) != enabled {
					return nil, ErrProtocol
				}
				return []byte(`{"protocol":"superso.functions/1","output":42}`), nil
			}))
		}()
		_, err := h.Run(context.Background(), f.s)
		if err != nil || <-done != nil || st.n != 1 {
			t.Fatal(enabled, err)
		}
	}
}
