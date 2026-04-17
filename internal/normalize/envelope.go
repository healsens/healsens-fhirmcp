// SPDX-License-Identifier: AGPL-3.0-only

package normalize

// Error describes a normalized tool failure.
type Error struct {
	Category   string `json:"category"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"http_status,omitempty"`
	Retryable  bool   `json:"retryable"`
}

// Envelope is the standard tool result shape returned to MCP clients.
type Envelope struct {
	OK       bool           `json:"ok"`
	Tool     string         `json:"tool"`
	Request  map[string]any `json:"request,omitempty"`
	Target   map[string]any `json:"target,omitempty"`
	Source   map[string]any `json:"source,omitempty"`
	Result   map[string]any `json:"result,omitempty"`
	Raw      any            `json:"raw,omitempty"`
	Warnings []string       `json:"warnings"`
	Error    *Error         `json:"error,omitempty"`
	RawError any            `json:"raw_error,omitempty"`
}

// Success creates a success envelope.
func Success(tool string) Envelope {
	return Envelope{OK: true, Tool: tool, Warnings: []string{}}
}

// Failure creates a failure envelope.
func Failure(tool string, err *Error) Envelope {
	return Envelope{OK: false, Tool: tool, Error: err, Warnings: []string{}}
}
