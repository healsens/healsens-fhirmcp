#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_DIR="$(mktemp -d)"

cleanup() {
	rm -rf "$TMP_DIR"
}
trap cleanup EXIT

sync_release() {
	local release="$1"
	local url="$2"
	local out_dir="$ROOT_DIR/schemas/fhir/$release/core"
	local zip_path="$TMP_DIR/$release-definitions.json.zip"

	mkdir -p "$out_dir"
	curl -L -s "$url" -o "$zip_path"

	unzip -p "$zip_path" profiles-resources.json > "$TMP_DIR/$release-profiles-resources.json"
	unzip -p "$zip_path" profiles-types.json > "$TMP_DIR/$release-profiles-types.json"
	unzip -p "$zip_path" profiles-others.json > "$TMP_DIR/$release-profiles-others.json"

	jq -s '[.[].entry[].resource | select(.resourceType == "StructureDefinition")]' \
		"$TMP_DIR/$release-profiles-resources.json" \
		"$TMP_DIR/$release-profiles-types.json" \
		"$TMP_DIR/$release-profiles-others.json" \
		> "$out_dir/structuredefinitions.json"

	jq '[.entry[].resource | select(.resourceType == "OperationDefinition")]' \
		"$TMP_DIR/$release-profiles-others.json" \
		> "$out_dir/operationdefinitions.json"

	echo "Synced FHIR $release core artifacts into $out_dir"
}

sync_release "r4" "https://hl7.org/fhir/R4/definitions.json.zip"
sync_release "r5" "https://hl7.org/fhir/R5/definitions.json.zip"
