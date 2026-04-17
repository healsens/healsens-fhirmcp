// SPDX-License-Identifier: AGPL-3.0-only

package validate

// OperationScope reports whether the scope/id/type combination is structurally valid.
func OperationScope(scope, resourceType, id string) bool {
	switch scope {
	case "system":
		return resourceType == "" && id == ""
	case "type":
		return resourceType != "" && id == ""
	case "instance":
		return resourceType != "" && id != ""
	default:
		return false
	}
}
