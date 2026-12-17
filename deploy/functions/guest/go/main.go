// Trusted guest runner source. Compile-only fixture; never run against host code.
package main

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"superso.functions/guest/function"
)

const protocol = "superso.functions/1"
const maxFrame = 320 << 10

type request struct {
	JobID              string          `json:"job_id,omitempty"`
	Protocol           string          `json:"protocol"`
	ExecutionID        string          `json:"execution_id"`
	ExecutionAttemptID *string         `json:"execution_attempt_id,omitempty"`
	LeaseID            *string         `json:"lease_id,omitempty"`
	Attempt            int             `json:"attempt"`
	DeadlineAt         time.Time       `json:"deadline_at"`
	Input              json.RawMessage `json:"input"`
	Context            map[string]any  `json:"context"`
}

func finite(v any, depth int) bool {
	if depth > 32 {
		return false
	}
	switch x := v.(type) {
	case nil, bool:
		return true
	case string:
		return utf8.ValidString(x)
	case float64:
		return !math.IsInf(x, 0) && !math.IsNaN(x)
	case []any:
		for _, c := range x {
			if !finite(c, depth+1) {
				return false
			}
		}
	case map[string]any:
		for k, c := range x {
			if !utf8.ValidString(k) || !finite(c, depth+1) {
				return false
			}
		}
	default:
		return false
	}
	return true
}
func input(readiness bool) (request, error) {
	var r request
	in := os.NewFile(3, "control-input")
	if in == nil {
		return r, errors.New("control")
	}
	defer in.Close()
	var header [4]byte
	if _, e := io.ReadFull(in, header[:]); e != nil {
		return r, e
	}
	n := binary.BigEndian.Uint32(header[:])
	if n == 0 || n > maxFrame {
		return r, errors.New("frame")
	}
	body := make([]byte, n)
	if _, e := io.ReadFull(in, body); e != nil {
		return r, e
	}
	var extra [1]byte
	if n, e := in.Read(extra[:]); n != 0 || e != io.EOF {
		return r, errors.New("trailing")
	}
	if !utf8.Valid(body) {
		return r, errors.New("utf8")
	}
	var generic any
	if json.Unmarshal(body, &generic) != nil || !finite(generic, 0) {
		return r, errors.New("json")
	}
	// The trusted supervisor rejects duplicate keys and Unicode surrogate errors
	// before sending frames; worker-side response validation remains mandatory.
	if e := json.Unmarshal(body, &r); e != nil {
		return r, e
	}
	if r.Protocol != protocol || (!readiness && (r.ExecutionID == "" || r.Attempt < 1)) || r.Context == nil || r.Input == nil || len(r.Input) > 256<<10 || !r.DeadlineAt.After(time.Now()) {
		return r, errors.New("request")
	}
	if readiness {
		fields, ok := generic.(map[string]any)
		if !ok || len(fields) != 6 || string(r.Input) != "null" || len(r.Context) != 4 || !guestUUID(r.JobID) || r.LeaseID == nil || !guestUUID(*r.LeaseID) {
			return r, errors.New("probe")
		}
		for _, k := range []string{"protocol", "job_id", "lease_id", "deadline_at", "input", "context"} {
			if _, ok := fields[k]; !ok {
				return r, errors.New("probe")
			}
		}
		for _, k := range []string{"project_id", "function_id", "deployment_id"} {
			v, ok := r.Context[k].(string)
			if !ok || !guestUUID(v) {
				return r, errors.New("identity")
			}
		}
		if r.Context["environment"] != "development" && r.Context["environment"] != "production" {
			return r, errors.New("environment")
		}
	}
	return r, nil
}
func guestUUID(s string) bool {
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return false
	}
	b, e := hex.DecodeString(strings.ReplaceAll(s, "-", ""))
	if e != nil || len(b) != 16 {
		return false
	}
	for _, v := range b {
		if v != 0 {
			return true
		}
	}
	return false
}
func call(r request) (out any, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("user")
		}
	}()
	ctx, cancel := context.WithDeadline(context.Background(), r.DeadlineAt)
	defer cancel()
	// Public context key is adapter-owned; no host credentials/capabilities exist.
	r.Context["execution_id"] = r.ExecutionID
	if r.ExecutionAttemptID != nil {
		r.Context["execution_attempt_id"] = *r.ExecutionAttemptID
	}
	ctx = context.WithValue(ctx, "superso.functions/1", r.Context)
	socket := os.NewFile(5, "guest-service")
	if socket == nil {
		return nil, errors.New("service unavailable")
	}
	defer socket.Close()
	ctx = context.WithValue(ctx, "superso.functions/call", newCaller(ctx, socket))
	return function.Handler(ctx, r.Input)
}
func main() {
	response := map[string]any{"protocol": protocol}
	readiness := len(os.Args) == 2 && os.Args[1] == "--readiness"
	r, e := request{}, errors.New("mode")
	if len(os.Args) == 1 || readiness {
		r, e = input(readiness)
	}
	if e != nil {
		response["error"] = map[string]string{"code": "PROTOCOL_ERROR", "message": "Invalid runtime request."}
	} else if readiness {
		response["output"] = map[string]bool{"ready": true}
	} else {
		out, e := call(r)
		var data []byte
		if e == nil {
			data, e = json.Marshal(out)
		}
		var generic any
		if e != nil || len(data) > 256<<10 || json.Unmarshal(data, &generic) != nil || !finite(generic, 0) {
			response["error"] = map[string]string{"code": "USER_ERROR", "message": "Function failed."}
		} else {
			response["output"] = json.RawMessage(data)
		}
	}
	body, e := json.Marshal(response)
	if e != nil || len(body) > maxFrame {
		os.Exit(1)
	}
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(body)))
	out := os.NewFile(4, "control-output")
	if out == nil {
		os.Exit(1)
	}
	defer out.Close()
	for _, b := range [][]byte{header[:], body} {
		for len(b) > 0 {
			n, e := out.Write(b)
			if e != nil || n <= 0 {
				os.Exit(1)
			}
			b = b[n:]
		}
	}
}

// The handler receives no lease token or host-selected authorization data.
func newCaller(ctx context.Context, socket io.ReadWriter) func(string, string, string, any) (json.RawMessage, error) {
	var mu sync.Mutex
	broken := false
	unavailable := errors.New("service unavailable")
	return func(id, action, resource string, input any) (json.RawMessage, error) {
		id = strings.ToLower(id)
		if !guestUUID(id) || action == "" || resource == "" {
			return nil, unavailable
		}
		raw, e := json.Marshal(map[string]any{"operation_id": id, "action": action, "resource": resource, "input": input})
		if e != nil || len(raw) > 65536 {
			return nil, unavailable
		}
		mu.Lock()
		defer mu.Unlock()
		if broken || ctx.Err() != nil {
			return nil, unavailable
		}
		broken = true
		var head [4]byte
		binary.BigEndian.PutUint32(head[:], uint32(len(raw)))
		for _, b := range [][]byte{head[:], raw} {
			for len(b) > 0 {
				n, e := socket.Write(b)
				if e != nil || n <= 0 {
					return nil, unavailable
				}
				b = b[n:]
			}
		}
		if _, e = io.ReadFull(socket, head[:]); e != nil {
			return nil, unavailable
		}
		n := binary.BigEndian.Uint32(head[:])
		if n == 0 || n > maxFrame {
			return nil, unavailable
		}
		data := make([]byte, n)
		var reply struct {
			ID     string          `json:"operation_id"`
			OK     bool            `json:"ok"`
			Output json.RawMessage `json:"output"`
		}
		if _, e = io.ReadFull(socket, data); e != nil || !utf8.Valid(data) || json.Unmarshal(data, &reply) != nil || reply.ID != id || ctx.Err() != nil {
			return nil, unavailable
		}
		broken = false
		if !reply.OK || len(reply.Output) == 0 || len(reply.Output) > 256<<10 {
			return nil, unavailable
		}
		return reply.Output, nil
	}
}
