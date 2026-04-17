// SPDX-License-Identifier: AGPL-3.0-only

package integration

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newFixtureServerWithMetadataFixture(t, "r5-server.json")
}

func newFixtureServerWithMetadataFixture(t *testing.T, metadataFixture string) *httptest.Server {
	t.Helper()
	read := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join("..", "testdata", name))
		if err != nil {
			t.Fatalf("read fixture %s: %v", name, err)
		}
		return data
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/fhir+json")
		switch {
		case r.URL.Path == "/metadata":
			_, _ = w.Write(read(filepath.Join("capabilitystatement", metadataFixture)))
		case r.URL.Path == "/Patient/123" && r.URL.Query().Get("_summary") == "text":
			w.Header().Set("Content-Type", "text/html;charset=UTF-8")
			_, _ = w.Write([]byte(`<div xmlns="http://www.w3.org/1999/xhtml">Patient narrative</div>`))
		case r.URL.Path == "/Patient/123":
			_, _ = w.Write(read(filepath.Join("resources", "patient-read.json")))
		case r.URL.Path == "/Patient/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write(read(filepath.Join("resources", "operationoutcome-not-found.json")))
		case r.URL.Path == "/Patient/deleted":
			w.WriteHeader(http.StatusGone)
			_, _ = w.Write(read(filepath.Join("resources", "operationoutcome-deleted.json")))
		case r.URL.Path == "/Observation" && r.URL.Query().Get("page") == "2":
			_, _ = w.Write(read(filepath.Join("pages", "observation-search-page2.json")))
		case r.URL.Path == "/Observation":
			_, _ = w.Write(read(filepath.Join("resources", "observation-search-bundle.json")))
		case strings.HasPrefix(r.URL.Path, "/StructureDefinition") && r.URL.Query().Get("url") == "https://example.org/fhir/StructureDefinition/custom-patient-profile":
			_, _ = w.Write([]byte(`{"resourceType":"Bundle","type":"searchset","entry":[{"resource":{"resourceType":"StructureDefinition","id":"custom-patient-profile","url":"https://example.org/fhir/StructureDefinition/custom-patient-profile","name":"CustomPatientProfile","status":"active","kind":"resource","abstract":false,"type":"Patient","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Patient","derivation":"constraint","differential":{"element":[{"path":"Patient"},{"path":"Patient.identifier","min":1,"max":"*","type":[{"code":"Identifier"}],"isSummary":true}]}}}]}`))
		case strings.HasPrefix(r.URL.Path, "/OperationDefinition") && r.URL.Query().Get("url") == "http://hl7.org/fhir/OperationDefinition/Patient-everything":
			_, _ = w.Write([]byte(`{"resourceType":"Bundle","type":"searchset","entry":[{"resource":{"resourceType":"OperationDefinition","id":"Patient-everything","url":"http://hl7.org/fhir/OperationDefinition/Patient-everything","name":"PatientEverything","status":"active","kind":"operation","code":"everything","system":false,"type":true,"instance":true,"resource":["Patient"],"affectsState":false,"parameter":[{"name":"start","use":"in","min":0,"max":"1","type":"date"},{"name":"return","use":"out","min":1,"max":"1","type":"Bundle"}]}}]}`))
		case r.URL.Path == "/Patient/123/$everything":
			_, _ = w.Write(read(filepath.Join("resources", "observation-search-bundle.json")))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write(read(filepath.Join("resources", "operationoutcome-not-found.json")))
		}
	}))
}
