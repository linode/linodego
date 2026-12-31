package unit

import (
	"context"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/linode/linodego/v3"
	"github.com/stretchr/testify/require"
)

func TestVPC_IPv6CreateRequests(t *testing.T) {
	for _, tc := range []struct {
		name  string
		scope *linodego.VPCIPv6RangeScope
	}{
		{name: "omitted"},
		{name: "private", scope: linodego.Pointer(linodego.VPCIPv6RangeScopeVPC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var base ClientBaseCase
			base.SetUp(t)
			defer base.TearDown(t)

			vpc := linodego.VPC{
				Label:   "test-vpc",
				Region:  "us-iad",
				VPCType: linodego.VPCTypeRegular,
				IPv6:    []linodego.VPCIPv6Range{{Range: "2001:db8:1000::/48", Scope: tc.scope}},
				Subnets: []linodego.VPCSubnet{{
					Label: "test-subnet",
					IPv4:  "10.0.1.0/24",
					IPv6:  []linodego.VPCIPv6Range{{Range: "2001:db8:1000::/56", Scope: tc.scope}},
				}},
			}

			vpcRange := map[string]any{"range": "2001:db8:1000::/48"}
			subnetRange := map[string]any{"range": "2001:db8:1000::/56"}
			if tc.scope != nil {
				vpcRange["scope"] = "vpc"
				subnetRange["scope"] = "vpc"
			}
			subnetBody := map[string]any{
				"label": "test-subnet",
				"ipv4":  "10.0.1.0/24",
				"ipv6":  []any{subnetRange},
			}
			vpcBody := map[string]any{
				"label":    "test-vpc",
				"region":   "us-iad",
				"vpc_type": "regular",
				"ipv6":     []any{vpcRange},
				"subnets":  []any{subnetBody},
			}
			httpmock.RegisterResponder("POST", base.BaseURL+"vpcs", mockRequestBodyValidate(t, vpcBody, nil))
			httpmock.RegisterResponder("POST", base.BaseURL+"vpcs/123/subnets", mockRequestBodyValidate(t, subnetBody, nil))

			_, err := base.Client.CreateVPC(context.Background(), vpc.GetCreateOptions())
			require.NoError(t, err)
			_, err = base.Client.CreateVPCSubnet(context.Background(), vpc.Subnets[0].GetCreateOptions(), 123)
			require.NoError(t, err)
		})
	}
}

func TestVPC_InterfaceIPv6Requests(t *testing.T) {
	for _, tc := range []struct {
		name     string
		scope    *linodego.VPCIPv6RangeScope
		isPublic *bool
		wantIPv6 map[string]any
	}{
		{
			name: "omitted",
			wantIPv6: map[string]any{
				"slaac":  []any{map[string]any{"range": "2001:db8:1000:1::/64"}},
				"ranges": []any{map[string]any{"range": "2001:db8:1000:2::/64"}},
			},
		},
		{
			name:     "private",
			scope:    linodego.Pointer(linodego.VPCIPv6RangeScopeVPC),
			isPublic: linodego.Pointer(false),
			wantIPv6: map[string]any{
				"slaac":     []any{map[string]any{"range": "2001:db8:1000:1::/64", "scope": "vpc"}},
				"ranges":    []any{map[string]any{"range": "2001:db8:1000:2::/64", "scope": "vpc"}},
				"is_public": false,
			},
		},
		{
			name:     "global",
			scope:    linodego.Pointer(linodego.VPCIPv6RangeScopeGlobal),
			isPublic: linodego.Pointer(true),
			wantIPv6: map[string]any{
				"slaac":     []any{map[string]any{"range": "2001:db8:1000:1::/64", "scope": "global"}},
				"ranges":    []any{map[string]any{"range": "2001:db8:1000:2::/64", "scope": "global"}},
				"is_public": true,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var base ClientBaseCase
			base.SetUp(t)
			defer base.TearDown(t)

			interfaces := base.BaseURL + "linode/instances/123/interfaces"
			httpmock.RegisterResponder("POST", interfaces, mockRequestBodyValidate(t, map[string]any{
				"vpc": map[string]any{"subnet_id": float64(1), "ipv6": tc.wantIPv6},
			}, nil))
			httpmock.RegisterResponder("PUT", interfaces+"/4", mockRequestBodyValidate(t, map[string]any{
				"vpc": map[string]any{"ipv6": tc.wantIPv6},
			}, nil))

			ipv6 := &linodego.VPCInterfaceIPv6CreateOptions{
				SLAAC:    []linodego.VPCInterfaceIPv6SLAACCreateOptions{{Range: "2001:db8:1000:1::/64", Scope: tc.scope}},
				Ranges:   []linodego.VPCInterfaceIPv6RangeCreateOptions{{Range: "2001:db8:1000:2::/64", Scope: tc.scope}},
				IsPublic: tc.isPublic,
			}
			_, err := base.Client.CreateInterface(context.Background(), 123, linodego.LinodeInterfaceCreateOptions{
				VPC: &linodego.VPCInterfaceCreateOptions{SubnetID: 1, IPv6: ipv6},
			})
			require.NoError(t, err)
			_, err = base.Client.UpdateInterface(context.Background(), 123, 4, linodego.LinodeInterfaceUpdateOptions{
				VPC: &linodego.VPCInterfaceUpdateOptions{IPv6: ipv6},
			})
			require.NoError(t, err)

			configInterfaces := base.BaseURL + "linode/instances/123/configs/456/interfaces"
			httpmock.RegisterResponder("POST", configInterfaces, mockRequestBodyValidate(t, map[string]any{
				"purpose":   "vpc",
				"subnet_id": float64(1),
				"ipv6":      tc.wantIPv6,
			}, nil))
			httpmock.RegisterResponder("PUT", configInterfaces+"/4", mockRequestBodyValidate(t, map[string]any{
				"ipv6": tc.wantIPv6,
			}, nil))

			iface := linodego.InstanceConfigInterface{
				Purpose:  linodego.InterfacePurposeVPC,
				SubnetID: linodego.Pointer(1),
				IPv6: &linodego.InstanceConfigInterfaceIPv6{
					SLAAC:    []linodego.InstanceConfigInterfaceIPv6SLAAC{{Range: "2001:db8:1000:1::/64", Scope: tc.scope}},
					Ranges:   []linodego.InstanceConfigInterfaceIPv6Range{{Range: "2001:db8:1000:2::/64", Scope: tc.scope}},
					IsPublic: tc.isPublic,
				},
			}
			_, err = base.Client.AppendInstanceConfigInterface(context.Background(), 123, 456, iface.GetCreateOptions())
			require.NoError(t, err)
			_, err = base.Client.UpdateInstanceConfigInterface(context.Background(), 123, 456, 4, iface.GetUpdateOptions())
			require.NoError(t, err)
		})
	}
}
