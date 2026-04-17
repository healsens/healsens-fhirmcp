// SPDX-License-Identifier: AGPL-3.0-only

package fhir

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/healsens/healsens-fhirmcp/internal/normalize"
	"github.com/healsens/healsens-fhirmcp/internal/r5"
)

// UpstreamError captures HTTP and FHIR-specific upstream failures.
type UpstreamError struct {
	StatusCode int
	Body       any
	Err        error
}

func (e *UpstreamError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("upstream fhir error (%d)", e.StatusCode)
}

// NormalizeError converts an upstream or validation failure into the standard envelope form.
func NormalizeError(status int, body []byte, fallback error) (*normalize.Error, any) {
	if fallback != nil {
		message := fallback.Error()
		if status == http.StatusUnauthorized || status == http.StatusForbidden {
			return &normalize.Error{Category: "auth", Code: "auth_failed", Message: message, HTTPStatus: status, Retryable: false}, nil
		}
		if strings.Contains(strings.ToLower(message), "timeout") {
			return &normalize.Error{Category: "timeout", Code: "timeout", Message: message, HTTPStatus: status, Retryable: true}, nil
		}
	}
	var outcome r5.OperationOutcome
	if len(body) > 0 && json.Unmarshal(body, &outcome) == nil && outcome.ResourceType == "OperationOutcome" {
		message := "upstream FHIR error"
		code := "operation_outcome"
		if len(outcome.Issue) > 0 {
			issue := outcome.Issue[0]
			if issue.Diagnostics != "" {
				message = issue.Diagnostics
			} else if issue.Details != nil && issue.Details.Text != "" {
				message = issue.Details.Text
			}
			if issue.Code != "" {
				code = issue.Code
			}
		}
		category := "upstream_fhir"
		switch status {
		case http.StatusNotFound:
			category = "not_found"
			code = "not_found"
		case http.StatusGone:
			category = "deleted"
			code = "deleted"
		case http.StatusUnauthorized, http.StatusForbidden:
			category = "auth"
			code = "auth_failed"
		}
		return &normalize.Error{Category: category, Code: code, Message: message, HTTPStatus: status, Retryable: status >= 500}, outcome
	}
	category := "upstream_http"
	code := "upstream_http_error"
	message := http.StatusText(status)
	if status == 0 {
		category = "upstream_http"
		code = "transport_error"
		if fallback != nil {
			message = fallback.Error()
		}
	}
	return &normalize.Error{Category: category, Code: code, Message: message, HTTPStatus: status, Retryable: status >= 500 || status == 0}, nil
}
