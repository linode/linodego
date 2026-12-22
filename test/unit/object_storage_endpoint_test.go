package unit

import (
	"context"
	"testing"

	"github.com/linode/linodego/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestObjectStorageEndpoint_List(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("object_storage_endpoints_list")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("object-storage/endpoints", fixtureData)

	endpoints, err := base.Client.ListObjectStorageEndpoints(context.Background(), nil)
	if err != nil {
		t.Fatalf("Error getting endpoints: %v", err)
	}

	require.Len(t, endpoints, 3)
	assert.Equal(t, "us-east-1", endpoints[0].Region)
	assert.Equal(t, "https://s3.us-east-1.linodeobjects.com", *endpoints[0].S3Endpoint)
	assert.Equal(t, linodego.ObjectStorageEndpointE0, endpoints[0].EndpointType)
	assert.Equal(t, []linodego.ObjectStorageKeyClass{linodego.ObjectStorageKeyClassE}, endpoints[0].SupportedKeyClasses)

	// The fixture omits the Infrequent Access fields on the second endpoint.
	assert.Nil(t, endpoints[1].SupportedKeyClasses)
	assert.Nil(t, endpoints[1].Country)
	assert.Nil(t, endpoints[1].RegionLabel)

	ia := endpoints[2]
	assert.Equal(t, "us-iad-obj", ia.Region)
	assert.Equal(t, linodego.ObjectStorageEndpointIA0, ia.EndpointType)
	assert.Equal(t, []linodego.ObjectStorageKeyClass{linodego.ObjectStorageKeyClassIA}, ia.SupportedKeyClasses)
	assert.Equal(t, linodego.Pointer("us"), ia.Country)
	assert.Equal(t, linodego.Pointer("Washington, DC"), ia.RegionLabel)
}
