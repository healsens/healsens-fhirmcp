// SPDX-License-Identifier: AGPL-3.0-only

package validate

import "regexp"

var idPattern = regexp.MustCompile(`^[A-Za-z0-9\-.]{1,64}$`)

// ID reports whether the input satisfies the FHIR id primitive constraints.
func ID(value string) bool {
	return idPattern.MatchString(value)
}
