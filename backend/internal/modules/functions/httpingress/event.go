package httpingress

import (
	"bytes"
	"encoding/json"
	"unicode/utf8"

	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

// MaxEventEnvelopeBytes bounds the raw signed envelope, including whitespace.
// The signature verifier's independent body bound is unchanged by this helper.
const MaxEventEnvelopeBytes = 320 << 10

// SignedEventInput is a detached, canonical full-envelope function input. It
// contains no signature, key, tenant authority or execution admission result.
type SignedEventInput struct {
	EventType string
	Input     json.RawMessage
}

// MapSignedEvent validates the closed canonical SignedEvent schema and maps the
// entire envelope to function input. Trusted custody MUST authenticate the exact
// original raw body before calling this helper, then reauthenticate in its
// admission transaction. This pure helper does not authenticate or admit work.
func MapSignedEvent(raw []byte) (SignedEventInput, error) {
	var out SignedEventInput
	if fnruntime.ValidateJSON(raw, MaxEventEnvelopeBytes) != nil {
		return out, ErrInvalid
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 2 {
		return out, ErrInvalid
	}
	typeJSON, typeOK := fields["event_type"]
	dataJSON, dataOK := fields["data"]
	if !typeOK || !dataOK {
		return out, ErrInvalid
	}
	var eventType *string
	if json.Unmarshal(typeJSON, &eventType) != nil || eventType == nil || utf8.RuneCountInString(*eventType) > 100 {
		return out, ErrInvalid
	}
	if fnruntime.ValidateJSON(dataJSON, fnruntime.MaxValueBytes) != nil {
		return out, ErrInvalid
	}
	var data any
	decoder := json.NewDecoder(bytes.NewReader(dataJSON))
	decoder.UseNumber()
	if decoder.Decode(&data) != nil {
		return out, ErrInvalid
	}
	// Use the existing input convention: sorted object keys with json.Number,
	// preserving integer precision and number spellings rather than float64.
	input, err := json.Marshal(map[string]any{"event_type": *eventType, "data": data})
	if err != nil || fnruntime.ValidateJSON(input, fnruntime.MaxValueBytes) != nil {
		return out, ErrInvalid
	}
	return SignedEventInput{EventType: *eventType, Input: input}, nil
}
