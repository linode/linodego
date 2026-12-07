package integration

import (
	"context"
	"slices"
	"testing"

	"github.com/linode/linodego/v3"
)

func TestObjectStorageEndpoints_IA(t *testing.T) {
	client, teardown := createTestClient(t, "fixtures/TestObjectStorageEndpoints_IA")
	defer teardown()

	endpoints, err := client.ListObjectStorageEndpoints(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListObjectStorageEndpoints() error = %v", err)
	}

	var iaEndpoints []linodego.ObjectStorageEndpoint
	for _, e := range endpoints {
		if e.EndpointType == linodego.ObjectStorageEndpointIA0 {
			iaEndpoints = append(iaEndpoints, e)
		}
	}
	if len(iaEndpoints) == 0 {
		t.Fatal("ListObjectStorageEndpoints() returned no IA0 endpoint")
	}

	wantClasses := []linodego.ObjectStorageKeyClass{linodego.ObjectStorageKeyClassIA}
	for _, e := range iaEndpoints {
		if !slices.Equal(e.SupportedKeyClasses, wantClasses) {
			t.Errorf("IA0 endpoint %q supported_key_classes = %v, want %v", e.Region, e.SupportedKeyClasses, wantClasses)
		}
		if len(e.Country) != 2 {
			t.Errorf("IA0 endpoint %q country = %q, want a two-letter country code", e.Region, e.Country)
		}
		if e.RegionLabel == "" {
			t.Errorf("IA0 endpoint %q region_label is empty, want a label", e.Region)
		}
	}
}
