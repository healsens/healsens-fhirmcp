// SPDX-License-Identifier: AGPL-3.0-only

package r5

// OperationOutcome is used for upstream FHIR error mapping.
type OperationOutcome struct {
	ResourceCommon
	Issue []OperationOutcomeIssue `json:"issue,omitempty"`
}

type OperationOutcomeIssue struct {
	Severity    string `json:"severity,omitempty"`
	Code        string `json:"code,omitempty"`
	Diagnostics string `json:"diagnostics,omitempty"`
	Details     *CodeableConcept `json:"details,omitempty"`
}

type CodeableConcept struct {
	Text string `json:"text,omitempty"`
	Coding []Coding `json:"coding,omitempty"`
}

type Coding struct {
	System string `json:"system,omitempty"`
	Code   string `json:"code,omitempty"`
	Display string `json:"display,omitempty"`
}
