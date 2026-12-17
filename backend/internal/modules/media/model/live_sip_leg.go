package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// SipDirection indicates whether the call leg is inbound or outbound.
type SipDirection string

const (
	SipDirectionInbound  SipDirection = "inbound"
	SipDirectionOutbound SipDirection = "outbound"
)

// SipLegState is the lifecycle state of a SIP call leg.
type SipLegState string

const (
	SipLegStateDialing   SipLegState = "dialing"
	SipLegStateRinging   SipLegState = "ringing"
	SipLegStateConnected SipLegState = "connected"
	SipLegStateHeld      SipLegState = "held"
	SipLegStateEnded     SipLegState = "ended"
	SipLegStateFailed    SipLegState = "failed"
)

// LiveSipLeg is a SIP/PSTN call leg attached to a session.
type LiveSipLeg struct {
	ID              uuid.UUID       `db:"id"               json:"id"`
	SessionID       uuid.UUID       `db:"session_id"       json:"session_id"`
	ProjectID       uuid.UUID       `db:"project_id"       json:"project_id"`
	Direction       SipDirection    `db:"direction"        json:"direction"`
	PhoneNumber     string          `db:"phone_number"     json:"phone_number"`
	DisplayName     *string         `db:"display_name"     json:"display_name,omitempty"`
	State           SipLegState     `db:"state"            json:"state"`
	CarrierRef      *string         `db:"carrier_ref"      json:"carrier_ref,omitempty"`
	CarrierProvider string          `db:"carrier_provider" json:"carrier_provider"`
	Metadata        json.RawMessage `db:"metadata"         json:"metadata"`
	CreatedAt       time.Time       `db:"created_at"       json:"created_at"`
	UpdatedAt       time.Time       `db:"updated_at"       json:"updated_at"`
}
