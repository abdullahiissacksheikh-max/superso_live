package logcapture

import "superso.io/core/internal/modules/functions/logpolicy"

// Filter performs local literal filtering only. The mTLS append endpoint must
// independently enforce current SQL policy, authority and durable custody.
// A single owner serializes both streams and calls Destroy even on abort.
type Filter struct {
	matcher *logpolicy.Matcher
	stream  stream
	total   int
}

func NewFilter(patterns [][]byte) (*Filter, error) {
	m, e := logpolicy.NewLiteralMatcher(patterns)
	if e != nil {
		return nil, ErrUnavailable
	}
	return &Filter{matcher: m, stream: stream{policy: m}}, nil
}
func (f *Filter) Destroy() {
	if f != nil && f.matcher != nil {
		f.stream.destroy()
		f.matcher.Destroy()
		f.matcher = nil
	}
}
func (f *Filter) Feed(data []byte, final bool, send func([]byte) error) error {
	if f == nil || f.matcher == nil || send == nil || final != (len(data) == 0) || len(data) > 64<<10 || len(data)+f.total > 1<<20 {
		f.Destroy()
		return ErrUnavailable
	}
	f.total += len(data)
	for {
		n := min(len(data), 4096)
		if f.stream.feed(data[:n], final) != nil {
			f.Destroy()
			return ErrUnavailable
		}
		out := f.stream.output
		if len(out) > 0 && (final || len(out) >= 4096) {
			if f.matcher.Validate(out) == nil {
				if send(out) != nil {
					f.Destroy()
					return ErrUnavailable
				}
				clear(out)
				f.stream.output = nil
			} else if final {
				f.Destroy()
				return ErrUnavailable
			}
		}
		data = data[n:]
		if len(data) == 0 {
			break
		}
	}
	if final {
		f.Destroy()
	}
	return nil
}
