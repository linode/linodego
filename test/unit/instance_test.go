package unit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/linode/linodego/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInstances_List(t *testing.T) {
	fixtures := NewTestFixtures()

	fixtureData, err := fixtures.GetFixture("linodes_list")
	if err != nil {
		t.Fatalf("Failed to load fixture: %v", err)
	}

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("linode/instances", fixtureData)

	instances, err := base.Client.ListInstances(context.Background(), nil)
	if err != nil {
		t.Fatalf("Error listing instances: %v", err)
	}

	assert.Equal(t, 1, len(instances))
	linode := instances[0]
	assert.Equal(t, 123, linode.ID)
	assert.Equal(t, "linode123", linode.Label)
	assert.Equal(t, "running", string(linode.Status))
	assert.Equal(t, "203.0.113.1", linode.IPv4[0].String())
	assert.Equal(t, "g6-standard-1", linode.Type)
	assert.Equal(t, "us-east", linode.Region)
	assert.Equal(t, 4096, linode.Specs.Memory)
	assert.Equal(t, "2018-01-01 00:01:01 +0000 UTC", linode.Backups.LastSuccessful.String())
	require.NotNil(t, linode.PlacementGroup.MigratingTo)
	assert.Equal(t, 2468, *linode.PlacementGroup.MigratingTo)
	assert.Equal(t, "linode/migrate", linode.MaintenancePolicy)
	assert.Equal(t, []int{123, 456}, linode.Alerts.SystemAlerts)
	assert.Equal(t, []int{555}, linode.Alerts.UserAlerts)
}

func TestInstance_Get(t *testing.T) {
	fixtures := NewTestFixtures()

	fixtureData, err := fixtures.GetFixture("instance_get")
	if err != nil {
		t.Fatalf("Failed to load fixture: %v", err)
	}

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	instanceID := 123
	base.MockGet(fmt.Sprintf("linode/instances/%d", instanceID), fixtureData)

	instance, err := base.Client.GetInstance(context.Background(), instanceID)
	if err != nil {
		t.Fatalf("Error fetching instance: %v", err)
	}

	assert.Equal(t, 123, instance.ID)
	assert.Equal(t, "linode123", instance.Label)
	assert.Equal(t, "running", string(instance.Status))
	assert.Equal(t, "203.0.113.1", instance.IPv4[0].String())
	assert.Equal(t, "g6-standard-1", instance.Type)
	assert.Equal(t, "us-east", instance.Region)
	assert.Equal(t, 4096, instance.Specs.Memory)
	assert.Equal(t, "2018-01-01 00:01:01 +0000 UTC", instance.Backups.LastSuccessful.String())
	assert.Equal(t, "linode/migrate", instance.MaintenancePolicy)
	require.NotNil(t, instance.PlacementGroup.MigratingTo)
	assert.Equal(t, 2468, *instance.PlacementGroup.MigratingTo)
	assert.Equal(t, []int{123, 456}, instance.Alerts.SystemAlerts)
	assert.Equal(t, []int{555}, instance.Alerts.UserAlerts)
}

func TestInstance_Migrate(t *testing.T) {
	client := createMockClient(t)

	upgrade := false

	requestData := linodego.InstanceMigrateOptions{
		Type:    "cold",
		Region:  "us-west",
		Upgrade: &upgrade,
	}

	httpmock.RegisterRegexpResponder("POST", mockRequestURL(t, "/linode/instances/123456/migrate"),
		mockRequestBodyValidate(t, requestData, nil))

	if err := client.MigrateInstance(context.Background(), 123456, requestData); err != nil {
		t.Fatal(err)
	}
}

func TestInstance_ResetPassword(t *testing.T) {
	client := createMockClient(t)

	requestData := linodego.InstancePasswordResetOptions{
		RootPass: "@v3ry53cu3eP@s5w0rd",
	}

	httpmock.RegisterRegexpResponder("POST", mockRequestURL(t, "linode/instances/123456/password"),
		mockRequestBodyValidate(t, requestData, nil))

	if err := client.ResetInstancePassword(context.Background(), 123456, requestData); err != nil {
		t.Fatal(err)
	}
}

func TestInstance_Get_MonthlyTransfer(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("instance_monthly_transfer_get")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("linode/instances/12345/transfer/2024/11", fixtureData)

	stats, err := base.Client.GetInstanceTransferMonthly(context.Background(), 12345, 2024, 11)
	assert.NoError(t, err)

	assert.Equal(t, uint64(30471077120), stats.BytesIn)
	assert.Equal(t, uint64(22956600198), stats.BytesOut)
	assert.Equal(t, uint64(53427677318), stats.BytesTotal)
}

func TestInstance_Upgrade(t *testing.T) {
	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockPost("linode/instances/12345/mutate", nil)

	err := base.Client.UpgradeInstance(context.Background(), 12345, linodego.InstanceUpgradeOptions{
		AllowAutoDiskResize: true,
	})
	assert.NoError(t, err)
}

func TestInstance_Create(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("instance_create")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	createOptions := linodego.InstanceCreateOptions{
		Region:            "us-east",
		Type:              "g6-standard-1",
		Label:             "new-instance",
		Image:             "linode/ubuntu22.04",
		RootPass:          "securepassword",
		MaintenancePolicy: linodego.Pointer("linode/migrate"),
		Kernel:            linodego.Pointer("linode/6.15.7-x86_64-linode169"),
		BootSize:          linodego.Pointer(9000),
		Alerts: &linodego.InstanceACLPAlertsOptions{
			SystemAlerts: []int{123, 456},
			UserAlerts:   []int{555},
		},
	}

	httpmock.RegisterRegexpResponder(
		"POST",
		mockRequestURL(t, "/linode/instances"),
		mockRequestBodyValidate(t, createOptions, fixtureData),
	)

	instance, err := base.Client.CreateInstance(context.Background(), createOptions)
	assert.NoError(t, err)
	assert.Equal(t, "new-instance", instance.Label)
	assert.Equal(t, "linode/migrate", instance.MaintenancePolicy)
	assert.Equal(t, []int{123, 456}, instance.Alerts.SystemAlerts)
	assert.Equal(t, []int{555}, instance.Alerts.UserAlerts)
}

func TestInstance_Update(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("instance_update")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	updateOptions := linodego.InstanceUpdateOptions{
		Label:             "updated-instance",
		MaintenancePolicy: linodego.Pointer("linode/power_off_on"),
		Alerts: &linodego.InstanceAlert{
			SystemAlerts: []int{123, 456},
			UserAlerts:   []int{555},
		},
	}

	base.MockPut("linode/instances/123", fixtureData)

	instance, err := base.Client.UpdateInstance(context.Background(), 123, updateOptions)
	assert.NoError(t, err)
	assert.Equal(t, "updated-instance", instance.Label)
	assert.Equal(t, "linode/power_off_on", instance.MaintenancePolicy)
	assert.Equal(t, []int{123, 456}, instance.Alerts.SystemAlerts)
	assert.Equal(t, []int{555}, instance.Alerts.UserAlerts)
}

func TestInstance_Delete(t *testing.T) {
	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockDelete("linode/instances/123", nil)

	err := base.Client.DeleteInstance(context.Background(), 123)
	assert.NoError(t, err)
}

func TestInstance_Boot(t *testing.T) {
	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockPost("linode/instances/123/boot", nil)

	opts := linodego.InstanceBootOptions{ConfigID: linodego.Pointer(0)}

	err := base.Client.BootInstance(context.Background(), 123, opts)
	assert.NoError(t, err)
}

func TestInstance_Reboot(t *testing.T) {
	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockPost("linode/instances/123/reboot", nil)

	opts := linodego.InstanceRebootOptions{ConfigID: linodego.Pointer(0)}

	err := base.Client.RebootInstance(context.Background(), 123, opts)
	assert.NoError(t, err)
}

func TestInstance_Clone(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("instance_clone")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	cloneOptions := linodego.InstanceCloneOptions{
		Region: "us-east",
		Type:   "g6-standard-1",
		Label:  "cloned-instance",
		Alerts: &linodego.InstanceACLPAlertsOptions{
			SystemAlerts: []int{123, 456},
			UserAlerts:   []int{555},
		},
	}

	base.MockPost("linode/instances/123/clone", fixtureData)

	instance, err := base.Client.CloneInstance(context.Background(), 123, cloneOptions)
	assert.NoError(t, err)
	assert.Equal(t, "cloned-instance", instance.Label)
	assert.Equal(t, "linode/migrate", instance.MaintenancePolicy)
	assert.Equal(t, []int{123, 456}, instance.Alerts.SystemAlerts)
	assert.Equal(t, []int{555}, instance.Alerts.UserAlerts)
}

func TestInstance_Resize(t *testing.T) {
	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	resizeOptions := linodego.InstanceResizeOptions{
		Type: "g6-standard-2",
	}

	base.MockPost("linode/instances/123/resize", "{}")

	err := base.Client.ResizeInstance(context.Background(), 123, resizeOptions)
	assert.NoError(t, err)
}

func TestInstance_Rescue(t *testing.T) {
	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	rescueOptions := linodego.InstanceRescueOptions{}

	base.MockPost("linode/instances/123/rescue", nil)

	err := base.Client.RescueInstance(context.Background(), 123, rescueOptions)
	assert.NoError(t, err)
}

func TestInstance_Rebuild(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("instance_rebuild")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	rebuildOptions := linodego.InstanceRebuildOptions{
		RootPass: "@S3cur3p@ssw0rd",
		Image:    "linode/ubuntu22.04",
	}

	httpmock.RegisterRegexpResponder(
		"POST",
		mockRequestURL(t, "/linode/instances/123/rebuild"),
		mockRequestBodyValidate(t, rebuildOptions, fixtureData),
	)

	instance, err := base.Client.RebuildInstance(context.Background(), 123, rebuildOptions)
	assert.NoError(t, err)
	assert.Equal(t, "linode/ubuntu22.04", instance.Image)
}

func TestInstanceACLPAlerts_MarshalEmptyList(t *testing.T) {
	opts := linodego.InstanceACLPAlertsOptions{
		SystemAlerts: []int{},
		UserAlerts:   []int{},
	}

	buf, err := json.Marshal(opts)
	if err != nil {
		t.Fatalf("failed to marshal options: %v", err)
	}

	// The goal of omitzero here is to ensure empty list is present
	expected := `{"system_alerts":[],"user_alerts":[]}`
	if string(buf) != expected {
		t.Errorf("expected JSON %s, got %s", expected, string(buf))
	}
}

func TestCreateInstance_IPv4ReservedIPs(t *testing.T) {
	client := createMockClient(t)

	createOpts := linodego.InstanceCreateOptions{
		Region: "us-east",
		Type:   "g6-standard-1",
		IPv4:   []string{"192.0.2.1"},
	}

	httpmock.RegisterRegexpResponder("POST", mockRequestURL(t, "/linode/instances"),
		mockRequestBodyValidate(t, createOpts, nil))

	if _, err := client.CreateInstance(context.Background(), createOpts); err != nil {
		t.Fatal(err)
	}
}

const bulkOperationID = "550e8400-e29b-41d4-a716-446655440000"

func TestNewIdempotencyKey_IsUUIDv4(t *testing.T) {
	uuidV4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

	first := linodego.NewIdempotencyKey()
	second := linodego.NewIdempotencyKey()

	assert.Regexp(t, uuidV4, first)
	assert.Regexp(t, uuidV4, second)
	assert.NotEqual(t, first, second)
}

func TestInstance_BulkProvisionInstances(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("instance_bulk_provision_create")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	bulkOptions := linodego.InstanceBulkProvisioningOptions{
		Region: "us-east",
		Linodes: []linodego.InstanceBulkProvisioningLinodeOptions{
			{
				Type:           "g6-standard-1",
				Image:          "linode/ubuntu22.04",
				AuthorizedKeys: []string{"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIExample"},
				Networking: &linodego.InstanceBulkProvisioningLinodeNetworkingOptions{
					Interfaces: []linodego.InstanceBulkProvisioningLinodeNetworkingInterfaceOptions{
						{
							DefaultRoute: linodego.InstanceBulkProvisioningLinodeNetworkingInterfaceDefaultRouteOptions{
								IPv4: true,
							},
						},
					},
				},
				Quantity: 2,
			},
		},
	}

	httpmock.RegisterRegexpResponder(
		"POST",
		mockRequestURL(t, "/linode/bulk-provisions"),
		mockRequestBodyValidate(t, bulkOptions, fixtureData),
	)

	response, err := base.Client.BulkProvisionInstances(context.Background(), bulkOptions, nil)
	assert.NoError(t, err)
	require.NotNil(t, response)
	assert.Equal(t, bulkOperationID, response.OperationID)
}

func TestInstance_BulkProvisionInstances_IdempotencyKey(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("instance_bulk_provision_create")
	assert.NoError(t, err)

	bulkOptions := linodego.InstanceBulkProvisioningOptions{
		Region: "us-east",
		Linodes: []linodego.InstanceBulkProvisioningLinodeOptions{
			{
				Type:           "g6-standard-1",
				Image:          "linode/ubuntu22.04",
				AuthorizedKeys: []string{},
				Networking: &linodego.InstanceBulkProvisioningLinodeNetworkingOptions{
					Interfaces: []linodego.InstanceBulkProvisioningLinodeNetworkingInterfaceOptions{
						{
							DefaultRoute: linodego.InstanceBulkProvisioningLinodeNetworkingInterfaceDefaultRouteOptions{
								IPv4: true,
							},
						},
					},
				},
				Quantity: 2,
			},
		},
	}

	uuidV4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

	t.Run("explicit key is sent as Idempotency-Key header", func(t *testing.T) {
		client := createMockClient(t)

		var received []string
		httpmock.RegisterRegexpResponder("POST", mockRequestURL(t, "/linode/bulk-provisions"),
			func(req *http.Request) (*http.Response, error) {
				received = append(received, req.Header.Get("Idempotency-Key"))
				return httpmock.NewJsonResponse(http.StatusOK, fixtureData)
			})

		key := "retry-safe-key-123"
		_, err := client.BulkProvisionInstances(context.Background(), bulkOptions, &key)
		require.NoError(t, err)

		// Retrying with the same key must send the same header.
		_, err = client.BulkProvisionInstances(context.Background(), bulkOptions, &key)
		require.NoError(t, err)

		assert.Equal(t, []string{key, key}, received)
	})

	t.Run("nil key generates a UUID v4 header", func(t *testing.T) {
		client := createMockClient(t)

		var received []string
		httpmock.RegisterRegexpResponder("POST", mockRequestURL(t, "/linode/bulk-provisions"),
			func(req *http.Request) (*http.Response, error) {
				received = append(received, req.Header.Get("Idempotency-Key"))
				return httpmock.NewJsonResponse(http.StatusOK, fixtureData)
			})

		_, err := client.BulkProvisionInstances(context.Background(), bulkOptions, nil)
		require.NoError(t, err)
		_, err = client.BulkProvisionInstances(context.Background(), bulkOptions, nil)
		require.NoError(t, err)

		require.Len(t, received, 2)
		assert.Regexp(t, uuidV4, received[0])
		assert.Regexp(t, uuidV4, received[1])
		assert.NotEqual(t, received[0], received[1], "each call without a key should get a new key")
	})

	t.Run("empty key is rejected", func(t *testing.T) {
		client := createMockClient(t)

		empty := ""
		_, err := client.BulkProvisionInstances(context.Background(), bulkOptions, &empty)
		assert.Error(t, err)
	})
}

func TestInstance_ListBulkProvisioningOperations(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("instance_bulk_provision_operations_list")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("linode/bulk-provisions", fixtureData)

	operations, err := base.Client.ListInstanceBulkProvisioningOperations(context.Background(), nil)
	assert.NoError(t, err)
	assert.Len(t, operations, 1)

	assert.Equal(t, bulkOperationID, operations[0].OperationID)
	assert.Equal(t, "BULK_CREATE", operations[0].Type)
	assert.Equal(t, "COMPLETED", operations[0].State)
	assert.Equal(t, 2, operations[0].RequestedQuantity)
	require.NotNil(t, operations[0].InsertTime)
	require.NotNil(t, operations[0].StartTime)
	require.NotNil(t, operations[0].EndTime)
	assert.Equal(t, "", operations[0].ErrorMessage)
	assert.Contains(t, operations[0].Links.Linodes, "/bulk-provisions/"+bulkOperationID+"/entities")
}

func TestInstance_GetBulkProvisioningOperation(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("instance_bulk_provision_operation_get")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("linode/bulk-provisions/"+bulkOperationID, fixtureData)

	operation, err := base.Client.GetInstanceBulkProvisioningOperation(context.Background(), bulkOperationID)
	assert.NoError(t, err)
	require.NotNil(t, operation)

	assert.Equal(t, bulkOperationID, operation.OperationID)
	assert.Equal(t, "BULK_CREATE", operation.Type)
	assert.Equal(t, "COMPLETED", operation.State)
	assert.Equal(t, 2, operation.RequestedQuantity)
	require.NotNil(t, operation.InsertTime)
	require.NotNil(t, operation.StartTime)
	require.NotNil(t, operation.EndTime)
	assert.Equal(t, "", operation.ErrorMessage)
	assert.Contains(t, operation.Links.Self, "/bulk-provisions/"+bulkOperationID)
}

func TestInstance_ListBulkProvisioningEntities(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("instance_bulk_provision_entities_list")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("linode/bulk-provisions/"+bulkOperationID+"/entities", fixtureData)

	entities, err := base.Client.ListInstanceBulkProvisioningEntities(context.Background(), bulkOperationID, nil)
	assert.NoError(t, err)
	assert.Len(t, entities, 2)
	assert.Equal(t, 1001, entities[0].Entity.ID)
	assert.Equal(t, 1002, entities[1].Entity.ID)
}
