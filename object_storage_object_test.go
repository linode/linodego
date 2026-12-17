package linodego

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetObjectStorageObjectACLConfig_EncodesObjectName(t *testing.T) {
	objects := []string{
		"report+final.txt",
		"folder&name.txt",
		"file#version.txt",
		"document name.txt",
	}

	for _, object := range objects {
		t.Run(object, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v4/object-storage/buckets/us-east/my-bucket/object-acl" {
					t.Errorf("path = %q", r.URL.Path)
				}
				if got := r.URL.Query().Get("name"); got != object {
					t.Errorf("name = %q, want %q", got, object)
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
				object,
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
