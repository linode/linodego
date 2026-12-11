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

	for _, endpoint := range iaEndpoints {
		if !slices.Contains(endpoint.SupportedKeyClasses, linodego.ObjectStorageKeyClassIA) {
			t.Errorf("IA0 endpoint %q supported_key_classes = %v, want it to hold %q",
				endpoint.Region, endpoint.SupportedKeyClasses, linodego.ObjectStorageKeyClassIA)
		}
		if endpoint.Country == nil || len(*endpoint.Country) != 2 {
			t.Errorf("IA0 endpoint %q country = %v, want a two-letter country code", endpoint.Region, endpoint.Country)
		}
		if endpoint.RegionLabel == nil || *endpoint.RegionLabel == "" {
			t.Errorf("IA0 endpoint %q region_label = %v, want a label", endpoint.Region, endpoint.RegionLabel)
		}
	}
}
