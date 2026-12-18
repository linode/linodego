package linodego

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestGetObjectStorageObjectACLConfig_EncodesObjectName(t *testing.T) {
	tests := []struct {
		name   string
		object string
	}{
		{name: "plus sign", object: "report+final.txt"},
		{name: "ampersand", object: "folder&name.txt"},
		{name: "fragment marker", object: "file#version.txt"},
		{name: "space", object: "document name.txt"},
		{name: "nested object path", object: "folder/subfolder/file.txt"},
		{name: "percent sign", object: "percent%value.txt"},
		{name: "question mark", object: "question?value.txt"},
		{name: "equals sign", object: "equals=value.txt"},
		{name: "unicode", object: "café-文件.txt"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v4/object-storage/buckets/us-east/my-bucket/object-acl" {
					t.Errorf("path = %q", r.URL.Path)
				}
				wantQuery := "name=" + url.QueryEscape(test.object)
				if r.URL.RawQuery != wantQuery {
					t.Errorf("raw query = %q, want %q", r.URL.RawQuery, wantQuery)
				}
				if got := r.URL.Query().Get("name"); got != test.object {
					t.Errorf("name = %q, want %q", got, test.object)
				}
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write([]byte(`{"acl":"private"}`)); err != nil {
					t.Errorf("write response: %v", err)
				}
			}))
			defer server.Close()

			client, err := NewClient(server.Client())
			if err != nil {
				t.Fatal(err)
			}
			client.SetBaseURL(server.URL).SetAPIVersion("v4").SetToken("test")
			client.UseCache(false)

			config, err := client.GetObjectStorageObjectACLConfig(
				context.Background(),
				"us-east",
				"my-bucket",
				test.object,
			)
			if err != nil {
				t.Fatal(err)
			}
			if config.ACL == nil || *config.ACL != "private" {
				t.Fatalf("ACL = %v, want private", config.ACL)
			}
		})
	}
}
