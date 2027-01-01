package generator

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOperationDeprecationDocs(t *testing.T) {
	t.Parallel()
	const spec = `{
        "openapi":"3.1.0", "info":{"title":"Test","version":"1"},
        "paths":{"/widgets":{
            "get":{"operationId":"listWidgets","tags":["Widgets"],"description":"Lists widgets.",
                "deprecated":true,"x-deprecation-notice":"Old notice",
                "x-deprecation":{"date":"2027-01-01","sunset":"2027-07-01","description":"Move to <v2>.",
                    "successor-version":"/v2/widgets","documentation":"https://example.com/guide?a=1&b=2"},
                "responses":{"204":{"description":"OK"}}},
            "post":{"operationId":"createWidget","tags":["Widgets"],"deprecated":true,
                "x-deprecation-notice":"Legacy notice","responses":{"204":{"description":"OK"}}},
            "delete":{"operationId":"deleteWidgets","tags":["Widgets"],
                "x-deprecation":{"documentation":"/policy"},"responses":{"204":{"description":"OK"}}}
        }}
    }`
	dir := t.TempDir()
	path := filepath.Join(dir, "openapi.json")
	if err := os.WriteFile(path, []byte(spec), 0600); err != nil {
		t.Fatal(err)
	}
	params := Params{SpecPath: path, OutputDir: dir, ResourceDir: filepath.Join(dir, "resources"), BasePackage: "com.test.sdk"}
	if err := Run(context.Background(), params); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"WidgetsClient.java", "WidgetsAsyncClient.java"} {
		data, err := os.ReadFile(filepath.Join(dir, "com", "test", "sdk", "clients", name))
		if err != nil {
			t.Fatal(err)
		}
		source := string(data)
		for _, want := range []string{"Lists widgets.", "<strong>Deprecated.</strong> Move to &lt;v2&gt;.", "Deprecation on 2027-01-01.", "Sunset on 2027-07-01.", "Use /v2/widgets instead.", "https://example.com/guide?a=1&amp;b=2", "<strong>Deprecated.</strong> Legacy notice", "/policy"} {
			if strings.Count(source, want) < 2 {
				t.Errorf("expected %q on both variants", want)
			}
		}
		if strings.Contains(source, "Old notice") || strings.Count(source, "Deprecated.") != 4 {
			t.Error("unexpected deprecation marker or duplicate notice")
		}
	}
}
