package unit

import (
	"context"
	"fmt"
	"testing"

	"github.com/linode/linodego/v3"
	"github.com/stretchr/testify/assert"
	"golang.org/x/exp/slices"
)

func TestListRegions(t *testing.T) {
	// Load the fixture data for regions
	fixtureData, err := fixtures.GetFixture("regions_list")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("regions", fixtureData)

	regions, err := base.Client.ListRegions(context.Background(), &linodego.ListOptions{})
	assert.NoError(t, err)
	assert.NotEmpty(t, regions, "Expected non-empty region list")

	// Validate a specific region using slices.ContainsFunc
	exists := slices.ContainsFunc(regions, func(region linodego.Region) bool {
		return region.ID == "us-east"
	})
	assert.True(t, exists, "Expected region list to contain 'us-east'")

	// Additional assertions
	for _, region := range regions {
		assert.NotEmpty(t, region.Country, "Expected region country to be set")
		assert.NotEmpty(t, region.Capabilities, "Expected region capabilities to be set")
		assert.NotEmpty(t, region.Status, "Expected region status to be set")
		assert.NotEmpty(t, region.Label, "Expected region label to be set")
		assert.NotEmpty(t, region.SiteType, "Expected region site type to be set")
		assert.NotNil(t, region.Resolvers, "Expected region resolvers to be set")
		assert.NotEmpty(t, region.Resolvers.IPv4, "Expected IPv4 resolver to be set")
		assert.NotEmpty(t, region.Resolvers.IPv6, "Expected IPv6 resolver to be set")
		assert.NotNil(t, region.PlacementGroupLimits, "Expected placement group limits to be set")
		if region.PlacementGroupLimits != nil {
			assert.Greater(t, region.PlacementGroupLimits.MaximumPGsPerCustomer, 0, "Expected MaximumPGsPerCustomer to be greater than 0")
			assert.Greater(t, region.PlacementGroupLimits.MaximumLinodesPerPG, 0, "Expected MaximumLinodesPerPG to be greater than 0")
			assert.Greater(t, region.PlacementGroupLimits.MaximumLinodesPerFlexiblePG, 0, "Expected MaximumLinodesPerFlexiblePG to be greater than 0")
		}
		assert.Contains(t, region.Capabilities, string(linodego.CapabilityLinodes), "Expected region to support Linodes")
		// Test monitors field
		assert.NotNil(t, region.Monitors.Alerts, "Expected monitors alerts to be initialized")
		assert.NotNil(t, region.Monitors.Metrics, "Expected monitors metrics to be initialized")
	}
}

func TestGetRegion(t *testing.T) {
	// Load the fixture data for a specific region
	fixtureData, err := fixtures.GetFixture("region_get")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	regionID := "us-east"
	base.MockGet(fmt.Sprintf("regions/%s", regionID), fixtureData)

	region, err := base.Client.GetRegion(context.Background(), regionID)
	assert.NoError(t, err)
	assert.NotNil(t, region, "Expected region object to be returned")
	assert.Equal(t, "us-east", region.ID, "Expected region ID to be 'us-east'")
	assert.NotEmpty(t, region.Country, "Expected Country field to be populated")
	assert.NotEmpty(t, region.Capabilities, "Expected Capabilities field to be populated")
	assert.NotEmpty(t, region.Status, "Expected Status field to be populated")
	assert.NotEmpty(t, region.Label, "Expected Label field to be populated")
	assert.NotEmpty(t, region.SiteType, "Expected SiteType field to be populated")
	assert.NotNil(t, region.Resolvers, "Expected Resolvers field to be populated")
	assert.NotEmpty(t, region.Resolvers.IPv4, "Expected IPv4 resolver to be set")
	assert.NotEmpty(t, region.Resolvers.IPv6, "Expected IPv6 resolver to be set")
	assert.NotNil(t, region.PlacementGroupLimits, "Expected PlacementGroupLimits field to be set")
	if region.PlacementGroupLimits != nil {
		assert.Greater(t, region.PlacementGroupLimits.MaximumPGsPerCustomer, 0, "Expected MaximumPGsPerCustomer to be greater than 0")
		assert.Greater(t, region.PlacementGroupLimits.MaximumLinodesPerPG, 0, "Expected MaximumLinodesPerPG to be greater than 0")
		assert.Greater(t, region.PlacementGroupLimits.MaximumLinodesPerFlexiblePG, 0, "Expected MaximumLinodesPerFlexiblePG to be greater than 0")
	}
	assert.Contains(t, region.Capabilities, string(linodego.CapabilityLinodes), "Expected region to support Linodes")
	// Test monitors field
	assert.NotNil(t, region.Monitors.Alerts, "Expected monitors alerts to be initialized")
	assert.NotNil(t, region.Monitors.Metrics, "Expected monitors metrics to be initialized")
}

func TestListRegionsAvailability(t *testing.T) {
	// Load the fixture data for region availability
	fixtureData, err := fixtures.GetFixture("regions_availability_list")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("regions/availability", fixtureData)

	availability, err := base.Client.ListRegionsAvailability(context.Background(), &linodego.ListOptions{})
	assert.NoError(t, err)
	assert.NotEmpty(t, availability, "Expected non-empty region availability list")

	// Check if a specific region availability exists using slices.ContainsFunc
	exists := slices.ContainsFunc(availability, func(a linodego.RegionAvailability) bool {
		return a.Region == "us-east" && a.Available
	})
	assert.True(t, exists, "Expected region availability list to contain 'us-east' with available status")

	// Additional assertions
	for _, avail := range availability {
		assert.NotEmpty(t, avail.Plan, "Expected plan to be set")
	}
}

func TestGetRegionAvailability(t *testing.T) {
	// Load the fixture data for a specific region availability
	fixtureData, err := fixtures.GetFixture("region_availability_get")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	regionID := "us-east"
	base.MockGet(fmt.Sprintf("regions/%s/availability", regionID), fixtureData)

	availability, err := base.Client.GetRegionAvailability(context.Background(), regionID)
	assert.NoError(t, err)
	assert.NotEmpty(t, availability, "Expected region availability list to be returned")
	assert.Equal(t, "us-east", availability[0].Region, "Expected region ID to be 'us-east'")
	assert.True(t, availability[0].Available, "Expected region to be available")
	assert.NotEmpty(t, availability[0].Plan, "Expected plan to be set")
}

func TestListRegionsVPCAvailability(t *testing.T) {
	// Load the fixture data for regions vpc availability
	fixtureData, err := fixtures.GetFixture("regions_vpc_availability_list")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("regions/vpc-availability", fixtureData)

	availability, err := base.Client.ListRegionsVPCAvailability(context.Background(), &linodego.ListOptions{})
	assert.NoError(t, err)
	assert.NotEmpty(t, availability, "Expected non-empty region vpc availability list")

	expected := []linodego.RegionVPCAvailability{
		{
			Region:                     "us-east",
			Available:                  true,
			AvailableIPV6PrefixLengths: []int{52, 48},
			AvailableVPCTypes:          []linodego.VPCType{linodego.VPCTypeRegular, linodego.VPCTypeRDMA},
		},
		{
			Region:                     "us-west",
			Available:                  true,
			AvailableIPV6PrefixLengths: []int{56, 52, 48},
			AvailableVPCTypes:          []linodego.VPCType{linodego.VPCTypeRegular},
		},
		{
			Region:                     "us-central",
			Available:                  false,
			AvailableIPV6PrefixLengths: []int{},
			AvailableVPCTypes:          []linodego.VPCType{},
		},
	}

	assert.Equal(t, expected, availability, "Expected region vpc availability list to match expected data")
}

func TestGetRegionVPCAvailability(t *testing.T) {
	// Load the fixture data for a specific region vpc availability
	fixtureData, err := fixtures.GetFixture("region_vpc_availability_get")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	regionID := "us-east"
	base.MockGet(fmt.Sprintf("regions/%s/vpc-availability", regionID), fixtureData)

	availability, err := base.Client.GetRegionVPCAvailability(context.Background(), regionID)
	assert.NoError(t, err)
	assert.NotNil(t, availability, "Expected region vpc availability object to be returned")

	expected := &linodego.RegionVPCAvailability{
		Region:                     "us-east",
		Available:                  true,
		AvailableIPV6PrefixLengths: []int{52, 60},
		AvailableVPCTypes:          []linodego.VPCType{linodego.VPCTypeRegular, linodego.VPCTypeRDMA},
		AvailableIPv6Ranges: []linodego.RegionVPCAvailableIPv6Range{
			{
				Scope:                      linodego.VPCIPv6RangeScopeGlobal,
				VPCTypes:                   []linodego.VPCType{linodego.VPCTypeRegular},
				AvailableIPv6PrefixLengths: []int{44, 48, 52},
			},
			{
				Scope:           linodego.VPCIPv6RangeScopeVPC,
				VPCTypes:        []linodego.VPCType{linodego.VPCTypeRegular},
				AllowedRanges:   []string{"2000::/3", "fd00::/8"},
				ForbiddenRanges: []string{"2600:3c00::/24", "fd00:a9fe:a9fe::/48"},
			},
		},
	}

	assert.Equal(t, expected, availability, "Expected region vpc availability to match expected data")
}
