package response

import (
	"encoding/json"
	"net/http"
)

// ErrorBody matches the consistent JSON error envelope described in APP.md.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail carries a stable machine-readable code and safe user message.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Envelope wraps v1 API responses with consistent provenance metadata.
type Envelope struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}

// Meta communicates source, freshness, and timestamp details for every payload.
type Meta struct {
	Provider    string `json:"provider"`
	Currency    string `json:"currency,omitempty"`
	Frequency   string `json:"frequency,omitempty"`
	Freshness   string `json:"freshness,omitempty"`
	ObservedAt  string `json:"observed_at,omitempty"`
	FetchedAt   string `json:"fetched_at,omitempty"`
	MarketState string `json:"market_state,omitempty"`
	Notice      string `json:"notice,omitempty"`
	Page        int    `json:"page,omitempty"`
	PageSize    int    `json:"page_size,omitempty"`
	Total       int    `json:"total,omitempty"`
}

// JSON writes a raw JSON payload with UTF-8 content type.
func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// OK writes a v1 enveloped success response.
func OK(w http.ResponseWriter, data any, meta Meta) {
	JSON(w, http.StatusOK, Envelope{Data: data, Meta: meta})
}

// Error writes a consistent v1 JSON error response.
func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, ErrorBody{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}
