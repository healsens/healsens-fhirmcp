// SPDX-License-Identifier: AGPL-3.0-only

package validate

import "regexp"

var searchParamPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9\-\.]*$|^_[A-Za-z][A-Za-z0-9\-\.]*$`)

// SearchParamName reports whether the parameter key is syntactically safe.
func SearchParamName(value string) bool {
	return searchParamPattern.MatchString(value)
}
