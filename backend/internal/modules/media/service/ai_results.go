package service

// AIResult holds structured output from a meeting summary request.
type AIResult struct {
	Summary     string   `json:"summary"`
	ActionItems []string `json:"action_items"`
	Topics      []string `json:"topics"`
}

// AIClassification holds structured output from a content classification request.
type AIClassification struct {
	Appropriate bool    `json:"appropriate"`
	Confidence  float64 `json:"confidence"`
	Reason      string  `json:"reason"`
}

// AISentiment is the structured result of a sentiment job.
type AISentiment struct {
	Sentiment  string  `json:"sentiment"`
	Confidence float64 `json:"confidence"`
	Reason     string  `json:"reason"`
}

// maxTranscriptLen caps user-supplied transcript/content to bound token cost and
// prevent prompt injection from overflowing the structured system instruction.
const maxTranscriptLen = 8000
