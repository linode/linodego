package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/linode/linodego/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	nfsFilesystemLabelPrefix = "go-test-nfs-filesystem-"
	customQuotaPrefix        = "test-dx-"
)

func setNFSFilesystemCreateOptions(t *testing.T, client *linodego.Client) linodego.NFSFilesystemCreateOptions {
	return linodego.NFSFilesystemCreateOptions{
		Label: nfsFilesystemLabelPrefix + randLabel(),
		Region: getRegionsWithCaps(t, client, []linodego.RegionCapability{
			linodego.CapabilityVPCs, linodego.CapabilityVPCDualStack, linodego.CapabilityNFSStorage,
		})[0],
		MaxCapacityBytes: linodego.Pointer(int64(1099511627776)),
		MaxFileCount:     linodego.DoublePointer(int64(1500)),
		ProtocolVersions: linodego.Pointer([]linodego.NFSProtocolVersion{linodego.NFSProtocolVersionV4}),
		Tags:             linodego.Pointer([]string{"testing"}),
	}
}

func waitForNFSFilesystemDeleted(
	ctx context.Context,
	client *linodego.Client,
	spaceID int,
) error {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			filesystems, err := client.ListNFSFilesystems(ctx, spaceID, nil)

			if err == nil && len(filesystems) != 0 {
				continue
			}

			// if API returns [404] Not found, deletion is done
			if linodego.IsNotFound(err) {
				return nil
			}

			return err
		}
	}
}

func findExistingNFSFilesystem(
	t *testing.T,
	client *linodego.Client,
) (*linodego.NFSSpace, *linodego.NFSFilesystem, linodego.NFSFilesystemCreateOptions, bool) {
	t.Helper()

	ctx := waitContext(t, 180*time.Second)
	spaces, err := client.ListNFSSpaces(ctx, nil)
	require.NoErrorf(t, err, "Error listing NFS Spaces: %v", err)

	for _, space := range spaces {
		if space.Status != linodego.NFSSpaceStatusActive {
			continue
		}

		filesystems, err := client.ListNFSFilesystems(ctx, space.ID, nil)
		require.NoErrorf(t, err, "Error listing NFS Filesystems in Space %d: %v", space.ID, err)

		for _, fs := range filesystems {
			if fs.Status != linodego.NFSFilesystemStatusActive {
				continue
			}

			filesystemOpts := linodego.NFSFilesystemCreateOptions{
				Label:            fs.Label,
				Region:           fs.Region,
				MaxCapacityBytes: &fs.MaxCapacityBytes,
				ProtocolVersions: &fs.ProtocolVersions,
				Tags:             &fs.Tags,
			}

			if fs.MaxFileCount != nil {
				filesystemOpts.MaxFileCount = linodego.Pointer(fs.MaxFileCount)
			}

			return &space, &fs, filesystemOpts, true
		}
	}

	return nil, nil, linodego.NFSFilesystemCreateOptions{}, false
}

func setupNFSFilesystem(
	t *testing.T,
	fixtureYaml string,
	findExisting bool,
	requireActive bool,
	modifiers ...func(opts *linodego.NFSFilesystemCreateOptions),
) (*linodego.Client, *linodego.NFSSpace, *linodego.NFSFilesystem, linodego.NFSFilesystemCreateOptions) {
	t.Helper()
	client, fixtureTeardown := createTestClient(t, fixtureYaml)
	t.Cleanup(fixtureTeardown)

	// To avoid creating a new filesystem for every test run, especially when quotas are created
	if findExisting {
		space, filesystem, filesystemOpts, found := findExistingNFSFilesystem(t, client)

		if found {
			return client, space, filesystem, filesystemOpts
		}
	}

	createOpts := setNFSFilesystemCreateOptions(t, client)

	for _, modifier := range modifiers {
		modifier(&createOpts)
	}

	spaceCreateOpts := getNFSSpaceCreateOptions()
	space, err := client.CreateNFSSpace(context.Background(), spaceCreateOpts)
	require.NoErrorf(t, err, "Error creating NFS Space: %v", err)

	t.Cleanup(func() {
		if err := client.DeleteNFSSpace(context.Background(), space.ID); err != nil {
			t.Errorf("Error deleting NFS Space: %v", err)
		}
	})

	filesystem, err := client.CreateNFSFilesystem(context.Background(), space.ID, createOpts)
	require.NoErrorf(t, err, "Error creating NFS Filesystem: %v", err)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()

		if err := client.DeleteNFSFilesystem(context.Background(), space.ID, filesystem.ID); err != nil {
			t.Errorf("Error deleting NFS Filesystem: %v", err)
		}

		err := waitForNFSFilesystemDeleted(ctx, client, space.ID)
		require.NoErrorf(t, err, "Error waiting for NFS Filesystem to be deleted: %v", err)
	})

	// Wait for NFS Filesystem status to be 'active' to read the details (if needed)
	if requireActive {
		ctx := waitContext(t, 240*time.Second)
		_, err = client.WaitForNFSFilesystemStatus(
			ctx,
			space.ID,
			filesystem.ID,
			linodego.NFSFilesystemStatusActive,
		)
		require.NoErrorf(t, err, "Failed to wait for Filesystem status to be active: %s", err)
	}

	return client, space, filesystem, createOpts
}

func setupNFSFilesystemCustomQuota(
	t *testing.T,
	client *linodego.Client,
	space *linodego.NFSSpace,
	filesystem *linodego.NFSFilesystem,
	modifiers ...func(opts *linodego.NFSQuotaCreateOptions),
) (*linodego.NFSQuota, linodego.NFSQuotaCreateOptions) {
	t.Helper()

	_, mountDir, isFound := strings.Cut(*filesystem.MountTargetFQDN, ":/")
	quotaDir := customQuotaPrefix + randString(5, digits)
	require.True(t, isFound, "Mount Target FQDN does not contain ':/'")

	createOpts := linodego.NFSQuotaCreateOptions{
		Path:             "/" + strings.Join([]string{mountDir, quotaDir}, "/"),
		MaxCapacityBytes: linodego.Pointer(filesystem.MaxCapacityBytes),
	}

	for _, modifier := range modifiers {
		modifier(&createOpts)
	}

	quota, err := client.CreateNFSQuota(context.Background(), space.ID, filesystem.ID, createOpts)
	require.NoErrorf(t, err, "Error creating Filesystem Quota: %v", err)

	t.Cleanup(func() {
		if err = client.DeleteNFSQuota(context.Background(), space.ID, filesystem.ID, quota.ID); err != nil {
			t.Errorf("Error deleting NFS Filesystem Quota: %v", err)
		}
	})

	return quota, createOpts
}

func verifyNFSFilesystemBasics(t *testing.T, space *linodego.NFSSpace, filesystem *linodego.NFSFilesystem, createOpts linodego.NFSFilesystemCreateOptions) {
	t.Helper()
	assert.Equal(t, space.ID, filesystem.SpaceID)
	assert.Contains(t, filesystem.Label, nfsFilesystemLabelPrefix)
	assert.Equal(t, createOpts.Region, filesystem.Region)
	assert.Equal(t, createOpts.Tags, linodego.Pointer(filesystem.Tags))
	assert.NotNil(t, filesystem.Status)
	assertDateSet(t, filesystem.Created)
	assertDateSet(t, filesystem.Updated)
}

func verifyNFSFilesystemDetails(t *testing.T, filesystem *linodego.NFSFilesystem, createOpts linodego.NFSFilesystemCreateOptions) {
	t.Helper()
	assert.NotEmpty(t, filesystem.ProtocolVersions)
	require.NotNil(t, createOpts.MaxCapacityBytes)
	require.NotNil(t, createOpts.MaxFileCount)
	assert.Equal(t, *createOpts.MaxCapacityBytes, filesystem.MaxCapacityBytes)
	assert.Equal(t, *createOpts.MaxFileCount, filesystem.MaxFileCount)
	assert.NotEmpty(t, filesystem.MountTargetIPs)
	assert.NotNil(t, filesystem.MountTargetFQDN)
	assert.NotNil(t, filesystem.Stats)
}

func verifyNFSFilesystemAccessPolicyUpdate(
	t *testing.T,
	filesystemAccPolicy *linodego.NFSFilesystemAccessPolicy,
	opts linodego.NFSFilesystemAccessPolicyUpdateOptions,
) {
	assert.True(t, filesystemAccPolicy.Enabled)
	assert.Len(t, filesystemAccPolicy.LinodeACL, 1)
	assert.Equal(t, (*opts.LinodeIDs)[0], filesystemAccPolicy.LinodeACL[0].ID)
	assert.Equal(t, opts.SquashPolicy, linodego.Pointer(filesystemAccPolicy.SquashPolicy))
	assertDateSet(t, filesystemAccPolicy.Created)
}

func verifyNFSFilesystemQuota(
	t *testing.T,
	quota *linodego.NFSQuota,
	filesystem *linodego.NFSFilesystem,
) {
	assert.Equal(t, filesystem.ID, quota.FilesystemID)
	assert.Equal(t, filesystem.MaxCapacityBytes, *quota.MaxCapacityBytes)
	assert.Equal(t, linodego.NFSQuotaStatusActive, quota.Status)
	assertDateSet(t, quota.Created)
	assertDateSet(t, quota.Updated)
}

func TestNFSFilesystem_Create_smoke(t *testing.T) {
	_, space, filesystem, createOpts := setupNFSFilesystem(t, "fixtures/TestNFSFilesystem_Create", false, false)
	verifyNFSFilesystemBasics(t, space, filesystem, createOpts)
}

func TestNFSFilesystem_Get(t *testing.T) {
	client, space, filesystem, createOpts := setupNFSFilesystem(t, "fixtures/TestNFSFilesystem_Get", false, true)

	filesystemGet, err := client.GetNFSFilesystemInSpace(context.Background(), space.ID, filesystem.ID)
	require.NoErrorf(t, err, "Error retrieving NFS Filesystem in Space: %v", err)
	verifyNFSFilesystemBasics(t, space, filesystemGet, createOpts)
	verifyNFSFilesystemDetails(t, filesystemGet, createOpts)
}

func TestNFSFilesystem_GetWithoutNFSSpace(t *testing.T) {
	client, space, filesystem, createOpts := setupNFSFilesystem(t, "fixtures/TestNFSFilesystem_GetWithoutNFSSpace", false, false)

	filesystemGet, err := client.GetNFSFilesystem(context.Background(), filesystem.ID)
	require.NoErrorf(t, err, "Error retrieving NFS Filesystem with no Space: %v", err)
	verifyNFSFilesystemBasics(t, space, filesystemGet, createOpts)
}

func TestNFSFilesystem_List(t *testing.T) {
	client, space, filesystem, createOpts := setupNFSFilesystem(t, "fixtures/TestNFSFilesystem_List", false, false)

	f := linodego.Filter{}
	f.AddField(linodego.Eq, "label", filesystem.Label)
	filter, err := f.MarshalJSON()
	require.NoErrorf(t, err, "Failed to marshal filter: %v", err)

	filesystemList, err := client.ListNFSFilesystems(context.Background(), space.ID, &linodego.ListOptions{Filter: string(filter)})
	require.NoErrorf(t, err, "Error listing NFS Spaces: %v", err)
	assert.Len(t, filesystemList, 1)
	verifyNFSFilesystemBasics(t, space, linodego.Pointer(filesystemList[0]), createOpts)
}

func TestNFSFilesystem_Update(t *testing.T) {
	client, space, filesystem, createOpts := setupNFSFilesystem(t, "fixtures/TestNFSFilesystem_Update", false, true)

	filesystem, err := client.GetNFSFilesystemInSpace(context.Background(), space.ID, filesystem.ID)
	require.NoErrorf(t, err, "Error retrieving NFS Filesystem in Space: %v", err)

	updateOpts := filesystem.GetUpdateOptions()
	updateOpts.Label = linodego.Pointer(filesystem.Label + "-updated")
	updateOpts.Tags = linodego.Pointer([]string{"updated"})
	updateOpts.MaxCapacityBytes = linodego.Pointer(int64(1099511628000))
	updateOpts.MaxFileCount = linodego.Pointer(linodego.Pointer(int64(3210)))

	filesystemUpdate, err := client.UpdateNFSFilesystem(context.Background(), space.ID, filesystem.ID, updateOpts)
	require.NoErrorf(t, err, "Error updating NFS Space: %v", err)

	verifyOpts := linodego.NFSFilesystemCreateOptions{
		Label:            *updateOpts.Label,
		Region:           createOpts.Region,
		Tags:             updateOpts.Tags,
		MaxCapacityBytes: updateOpts.MaxCapacityBytes,
		MaxFileCount:     updateOpts.MaxFileCount,
	}
	verifyNFSFilesystemBasics(t, space, filesystemUpdate, verifyOpts)
	verifyNFSFilesystemDetails(t, filesystemUpdate, verifyOpts)
}

func TestNFSFilesystem_GetAccessPolicy_smoke(t *testing.T) {
	client, space, filesystem, _ := setupNFSFilesystem(t, "fixtures/TestNFSFilesystem_GetAccessPolicy", false, false)

	// Configure the Filesystem AP with update before it can be retrieved
	updateOpts := linodego.NFSFilesystemAccessPolicyUpdateOptions{
		Enabled: linodego.Pointer(false),
	}

	_, err := client.UpdateNFSFilesystemAccessPolicy(
		context.Background(),
		space.ID,
		filesystem.ID,
		updateOpts,
	)
	require.NoErrorf(t, err, "Error updating NFS Filesystem Access Policy: %v", err)

	// Wait for Filesystem AP status to be 'active' to read the details
	ctx := waitContext(t, 180*time.Second)
	_, err = client.WaitForNFSFilesystemAccessPolicyStatus(
		ctx,
		space.ID,
		filesystem.ID,
		linodego.NFSAccessPolicyStatusActive,
	)
	require.NoErrorf(t, err, "Failed to wait for Filesystem Access Policy status: %s", err)

	filesystemAccPolicy, err := client.GetNFSFilesystemAccessPolicy(context.Background(), space.ID, filesystem.ID)
	require.NoErrorf(t, err, "Error retrieving NFS Filesystem Access Policy: %v", err)
	assert.Equal(t, filesystem.ID, filesystemAccPolicy.FilesystemID)
	assert.Contains(t, filesystemAccPolicy.Label, nfsFilesystemLabelPrefix)
	assert.False(t, filesystemAccPolicy.Enabled)
	assert.False(t, filesystemAccPolicy.Inherit)
	assert.NotEmpty(t, filesystemAccPolicy.Protocols)
	assert.Empty(t, filesystemAccPolicy.LinodeACL)
	assert.NotNil(t, filesystemAccPolicy.SquashPolicy)
	assert.Equal(t, linodego.NFSAccessPolicyStatusActive, filesystemAccPolicy.Status)
	assertDateSet(t, filesystemAccPolicy.Created)
	assert.Nil(t, filesystemAccPolicy.Updated)
}

func TestNFSFilesystem_UpdateAccessPolicy(t *testing.T) {
	client, space, filesystem, _ := setupNFSFilesystem(t, "fixtures/TestNFSFilesystem_UpdateAccessPolicy", false, true)

	// NFS Space AP needs to be enabled before enabling NFS Filesystem AP
	_, err := client.UpdateNFSSpaceAccessPolicy(
		context.Background(),
		space.ID,
		linodego.NFSSpaceAccessPolicyUpdateOptions{
			Enabled: linodego.Pointer(true),
		},
	)
	require.NoErrorf(t, err, "Error updating NFS Space Access Policy: %v", err)

	// Wait for NFS Space AP status to be 'active'
	ctx := waitContext(t, 180*time.Second)
	_, err = client.WaitForNFSSpaceAccessPolicyStatus(
		ctx,
		space.ID,
		linodego.NFSAccessPolicyStatusActive,
	)
	require.NoErrorf(t, err, "Failed to wait for Space Access Policy status: %s", err)

	linode, err := createInstance(
		t,
		client,
		true,
		func(client *linodego.Client, opts *linodego.InstanceCreateOptions) {
			opts.Type = "g8-dedicated-4-2"
			opts.Region = filesystem.Region
			opts.Booted = linodego.Pointer(true)
		},
	)
	require.NoErrorf(t, err, "Error creating Linode for NFS Filesystem Access Policy: %v", err)

	t.Cleanup(func() {
		if err := client.DeleteInstance(context.Background(), linode.ID); err != nil {
			if t != nil {
				t.Errorf("Error deleting Linode instance: %s", err)
			}
		}
	})

	updateOpts := linodego.NFSFilesystemAccessPolicyUpdateOptions{
		Enabled:      linodego.Pointer(true),
		LinodeIDs:    linodego.Pointer([]int{linode.ID}),
		SquashPolicy: linodego.Pointer(linodego.NFSSquashPolicyNone),
	}

	filesystemAccPolicyUpdate, err := client.UpdateNFSFilesystemAccessPolicy(
		context.Background(),
		space.ID,
		filesystem.ID,
		updateOpts,
	)
	require.NoErrorf(t, err, "Error updating NFS Filesystem Access Policy: %v", err)
	verifyNFSFilesystemAccessPolicyUpdate(t, filesystemAccPolicyUpdate, updateOpts)

	// Wait for Filesystem AP status to be 'active' to read the details
	ctx = waitContext(t, 180*time.Second)
	_, err = client.WaitForNFSFilesystemAccessPolicyStatus(
		ctx,
		space.ID,
		filesystem.ID,
		linodego.NFSAccessPolicyStatusActive,
	)
	require.NoErrorf(t, err, "Failed to wait for Filesystem Access Policy status: %s", err)

	filesystemAccPolicyGet, err := client.GetNFSFilesystemAccessPolicy(context.Background(), space.ID, filesystem.ID)
	require.NoErrorf(t, err, "Error getting NFS Filesystem Access Policy: %v", err)
	verifyNFSFilesystemAccessPolicyUpdate(t, filesystemAccPolicyGet, updateOpts)
}

func TestNFSFilesystem_GetRootQuota_smoke(t *testing.T) {
	client, space, filesystem, _ := setupNFSFilesystem(t, "fixtures/TestNFSFilesystem_GetRootQuota", false, true)

	filesystem, err := client.GetNFSFilesystemInSpace(context.Background(), space.ID, filesystem.ID)
	require.NoErrorf(t, err, "Error retrieving NFS Filesystem in Space: %v", err)

	_, mountDir, isFound := strings.Cut(*filesystem.MountTargetFQDN, ":/")
	require.True(t, isFound, "Mount Target FQDN does not contain ':/'")

	quotas, err := client.ListNFSQuotas(context.Background(), space.ID, filesystem.ID, nil)
	require.NoErrorf(t, err, "Error listing Filesystem Quotas: %v", err)
	assert.Len(t, quotas, 1)
	assert.Contains(t, quotas[0].Path, mountDir)
	assert.True(t, quotas[0].IsRoot)
	assert.Equal(t, *filesystem.MaxFileCount, *quotas[0].MaxFileCount)
	verifyNFSFilesystemQuota(t, linodego.Pointer(quotas[0]), filesystem)
}

func TestNFSFilesystem_CreateCustomQuota(t *testing.T) {
	t.Log("New quotas require manual clean up to delete the newly created Filesystem and Space. " +
		"The test will either use an existing filesystem, or create a new one only if none is found.")
	client, space, filesystem, _ := setupNFSFilesystem(t, "fixtures/TestNFSFilesystem_CreateCustomQuota", true, true)

	filesystem, err := client.GetNFSFilesystemInSpace(context.Background(), space.ID, filesystem.ID)
	require.NoErrorf(t, err, "Error retrieving NFS Filesystem in Space: %v", err)

	quota, _ := setupNFSFilesystemCustomQuota(t, client, space, filesystem)
	assert.Contains(t, quota.Path, customQuotaPrefix)
	assert.False(t, quota.IsRoot)
	assert.Nil(t, quota.MaxFileCount)
	verifyNFSFilesystemQuota(t, quota, filesystem)

	quota, err = client.GetNFSQuota(context.Background(), space.ID, filesystem.ID, quota.ID)
	require.NoErrorf(t, err, "Error retrieving Filesystem Quota: %v", err)
	assert.Contains(t, quota.Path, customQuotaPrefix)
	assert.False(t, quota.IsRoot)
	assert.Nil(t, quota.MaxFileCount)
	verifyNFSFilesystemQuota(t, quota, filesystem)

	quotas, err := client.ListNFSQuotas(context.Background(), space.ID, filesystem.ID, nil)
	require.NoErrorf(t, err, "Error listing Filesystem Quotas: %v", err)
	assert.GreaterOrEqual(t, len(quotas), 2)
}

func TestNFSFilesystem_UpdateCustomQuota(t *testing.T) {
	t.Log("New quotas require manual clean up to delete the newly created Filesystem and Space. " +
		"The test will either use an existing filesystem, or create a new one only if none is found.")
	client, space, filesystem, _ := setupNFSFilesystem(t, "fixtures/TestNFSFilesystem_UpdateCustomQuota", true, true)

	filesystem, err := client.GetNFSFilesystemInSpace(context.Background(), space.ID, filesystem.ID)
	require.NoErrorf(t, err, "Error retrieving NFS Filesystem in Space: %v", err)

	quotas, err := client.ListNFSQuotas(context.Background(), space.ID, filesystem.ID, nil)
	require.NoErrorf(t, err, "Error listing Filesystem Quotas: %v", err)

	// Find existing root quota
	var rootQuota *linodego.NFSQuota
	for _, quota := range quotas {
		if quota.IsRoot {
			rootQuota = &quota
			break
		}
	}
	require.NotNil(t, rootQuota, "Root quota not found")

	// User or Group limits cannot be higher than the root quota
	var newMaxFileCount int64
	if rootQuota.MaxFileCount == nil {
		newMaxFileCount = int64(500)
	} else {
		newMaxFileCount = min(int64(500), *rootQuota.MaxFileCount)
	}
	newMaxCapacityBytes := min(int64(268435456), *rootQuota.MaxCapacityBytes)

	updateOpts := linodego.NFSQuotaUpdateOptions{
		MaxCapacityBytes: linodego.Pointer(rootQuota.MaxCapacityBytes),
		MaxFileCount:     linodego.Pointer(rootQuota.MaxFileCount),
		UserGroupConfig: linodego.Pointer(
			linodego.Pointer(linodego.NFSUserGroupConfigOptions{
				DefaultUserLimit: &linodego.NFSCapacityLimitOptions{
					MaxCapacityBytes: new(newMaxCapacityBytes),
					MaxFileCount:     new(newMaxFileCount),
				},
				DefaultGroupLimit: &linodego.NFSCapacityLimitOptions{
					MaxCapacityBytes: new(newMaxCapacityBytes),
					MaxFileCount:     new(newMaxFileCount),
				},
			}),
		),
	}

	quota, _ := setupNFSFilesystemCustomQuota(t, client, space, filesystem)
	_, err = client.UpdateNFSQuota(context.Background(), space.ID, filesystem.ID, quota.ID, updateOpts)
	require.NoErrorf(t, err, "Error updating Filesystem Quota: %v", err)

	quota, err = client.GetNFSQuota(context.Background(), space.ID, filesystem.ID, quota.ID)
	require.NoErrorf(t, err, "Error retrieving Filesystem Quota: %v", err)
	assert.Equal(t, newMaxCapacityBytes, *quota.UserGroupConfig.DefaultUserLimit.MaxCapacityBytes)
	assert.Equal(t, newMaxFileCount, *quota.UserGroupConfig.DefaultUserLimit.MaxFileCount)
	assert.Equal(t, newMaxCapacityBytes, *quota.UserGroupConfig.DefaultGroupLimit.MaxCapacityBytes)
	assert.Equal(t, newMaxFileCount, *quota.UserGroupConfig.DefaultGroupLimit.MaxFileCount)
}
