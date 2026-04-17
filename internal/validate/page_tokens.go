// SPDX-License-Identifier: AGPL-3.0-only

package validate

// PageToken reports whether a paging token is present.
func PageToken(value string) bool {
	return value != ""
}
