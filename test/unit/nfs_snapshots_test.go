package unit

import (
	"context"
	"testing"
	"time"

	"github.com/jarcoal/httpmock"
	"github.com/linode/linodego/v2"
	"github.com/stretchr/testify/assert"
)

func TestNFSSnapshot_List(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshots_list")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("nfs/spaces/123/filesystems/456/snapshots", fixtureData)

	snapshots, err := base.Client.ListNFSSnapshots(context.Background(), 123, 456, &linodego.ListOptions{})
	assert.NoError(t, err)
	if assert.Len(t, snapshots, 1) {
		assertNFSSnapshot(t, &snapshots[0])
	}
}

func TestNFSSnapshot_Get(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("nfs/spaces/123/filesystems/456/snapshots/789", fixtureData)

	snapshot, err := base.Client.GetNFSSnapshot(context.Background(), 123, 456, 789)
	assert.NoError(t, err)
	assertNFSSnapshot(t, snapshot)
}

func TestNFSSnapshot_Create(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot")
	assert.NoError(t, err)

	client := createMockClient(t)
	opts := linodego.NFSSnapshotCreateOptions{
		Label:      "training-data-clone",
		Expiration: new("30d"),
		Locked:     new(false),
		Tags:       nil,
	}

	httpmock.RegisterRegexpResponder(
		"POST",
		mockRequestURL(t, "nfs/spaces/123/filesystems/456/snapshots"),
		mockRequestBodyValidate(t, opts, fixtureData),
	)

	snapshot, err := client.CreateNFSSnapshot(context.Background(), 123, 456, opts)
	assert.NoError(t, err)
	assertNFSSnapshot(t, snapshot)
}

func TestNFSSnapshot_Update(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot")
	assert.NoError(t, err)

	client := createMockClient(t)
	opts := linodego.NFSSnapshotUpdateOptions{
		Expiration: new("30d"),
		Locked:     new(false),
		Tags:       new([]string{"tag1", "tag2"}),
	}

	httpmock.RegisterRegexpResponder(
		"PUT",
		mockRequestURL(t, "nfs/spaces/123/filesystems/456/snapshots/789"),
		mockRequestBodyValidate(t, opts, fixtureData),
	)

	snapshot, err := client.UpdateNFSSnapshot(context.Background(), 123, 456, 789, opts)
	assert.NoError(t, err)
	assertNFSSnapshot(t, snapshot)
}

func TestNFSSnapshot_Delete(t *testing.T) {
	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockDelete("nfs/spaces/123/filesystems/456/snapshots/789", nil)

	assert.NoError(t, base.Client.DeleteNFSSnapshot(context.Background(), 123, 456, 789))
}

func TestNFSSnapshot_Clone(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot_clone")
	assert.NoError(t, err)

	client := createMockClient(t)
	opts := linodego.NFSSnapshotCloneOptions{
		Label:   "training-data-clone",
		Region:  "us-east",
		SpaceID: new(123),
		SizeGib: new(10),
		Tags:    new([]string{"tag1", "tag2"}),
	}

	httpmock.RegisterRegexpResponder(
		"POST",
		mockRequestURL(t, "nfs/spaces/123/filesystems/456/snapshots/789/clone"),
		mockRequestBodyValidate(t, opts, fixtureData),
	)

	clonedFS, err := client.CloneNFSSnapshot(context.Background(), 123, 456, 789, opts)
	assert.NoError(t, err)
	assertNFSSnapshotClone(t, clonedFS)
}

func assertNFSSnapshot(t *testing.T, snapshot *linodego.NFSSnapshot) {
	t.Helper()
	if !assert.NotNil(t, snapshot) {
		return
	}

	assert.Equal(t, 789, snapshot.ID)
	assert.Equal(t, 456, snapshot.FilesystemID)
	assert.Equal(t, "training-data-clone", snapshot.Label)
	assert.Equal(t, "2026-05-01T14:00:00Z", snapshot.Created.Format(time.RFC3339))
	assert.Equal(t, "2026-05-31T14:00:00Z", snapshot.Expiration.Format(time.RFC3339))
}

func assertNFSSnapshotClone(t *testing.T, filesystem *linodego.NFSFilesystem) {
	t.Helper()
	if !assert.NotNil(t, filesystem) {
		return
	}

	assert.Equal(t, 987, filesystem.ID)
	assert.Equal(t, 123, filesystem.SpaceID)
	assert.Equal(t, "training-data-clone", filesystem.Label)
	assert.Equal(t, "us-east", filesystem.Region)
	assert.Equal(t, []linodego.NFSProtocolVersion{linodego.NFSProtocolVersionV4}, filesystem.ProtocolVersions)
	assert.Equal(t, linodego.NFSFilesystemStatusCreating, filesystem.Status)
	assert.Empty(t, filesystem.MountTargetIPs)
	assert.Nil(t, filesystem.MountTargetFQDN)
	assert.NotNil(t, filesystem.SourceSnapshotID)
	if filesystem.SourceSnapshotID != nil {
		assert.Equal(t, 789, *filesystem.SourceSnapshotID)
	}
	assert.Equal(t, int64(10737418240), filesystem.MaxCapacityBytes)
	assert.Equal(t, []string{"tag1", "tag2"}, filesystem.Tags)
	assert.Equal(t, "2026-05-01T14:00:00Z", filesystem.Created.Format(time.RFC3339))
}
