package docs

import (
	"encoding/json"
	"testing"
)

func TestOpenAPISpecJSON(t *testing.T) {
	var obj map[string]interface{}
	err := json.Unmarshal([]byte(OpenAPISpecJSON), &obj)
	if err != nil {
		t.Fatalf("OpenAPISpecJSON is invalid JSON: %v", err)
	}
	t.Logf("OpenAPI JSON is valid! Title: %v", obj["info"].(map[string]interface{})["title"])
}

