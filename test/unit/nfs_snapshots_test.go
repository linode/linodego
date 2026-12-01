package unit

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/jarcoal/httpmock"
	"github.com/linode/linodego/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNFSSnapshot_List(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshots_list")
	require.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("nfs/spaces/123/filesystems/456/snapshots", fixtureData)

	opts := &linodego.ListOptions{}
	snapshots, err := base.Client.ListNFSSnapshots(context.Background(), 123, 456, opts)
	require.NoError(t, err)
	require.Len(t, snapshots, 1)

	assertNFSSnapshot(t, &snapshots[0])
	assert.Equal(t, 1, opts.Page)
	assert.Equal(t, 1, opts.Pages)
	assert.Equal(t, 1, opts.Results)
}

func TestNFSSnapshot_Get(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot")
	require.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("nfs/spaces/123/filesystems/456/snapshots/789", fixtureData)

	snapshot, err := base.Client.GetNFSSnapshot(context.Background(), 123, 456, 789)
	require.NoError(t, err)
	assertNFSSnapshot(t, snapshot)
}

func TestNFSSnapshot_Create(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot")
	require.NoError(t, err)

	client := createMockClient(t)
	opts := linodego.NFSSnapshotCreateOptions{
		Label:  "training-data-clone",
		Expiry: new("30d"),
		Locked: new(false),
	}

	httpmock.RegisterRegexpResponder(
		"POST",
		mockRequestURL(t, "nfs/spaces/123/filesystems/456/snapshots"),
		mockRequestBodyValidate(t, opts, fixtureData),
	)

	snapshot, err := client.CreateNFSSnapshot(context.Background(), 123, 456, opts)
	require.NoError(t, err)
	assertNFSSnapshot(t, snapshot)
}

func TestNFSSnapshot_Update(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot_expiry_cleared")
	require.NoError(t, err)

	client := createMockClient(t)
	var expiry *string
	opts := linodego.NFSSnapshotUpdateOptions{
		Expiry: &expiry,
		Locked: new(false),
	}

	httpmock.RegisterRegexpResponder(
		"PUT",
		mockRequestURL(t, "nfs/spaces/123/filesystems/456/snapshots/789"),
		func(request *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(request.Body)
			require.NoError(t, err)
			assert.JSONEq(t, `{"expiry":null,"locked":false}`, string(body))
			return httpmock.NewJsonResponse(http.StatusOK, fixtureData)
		},
	)

	snapshot, err := client.UpdateNFSSnapshot(context.Background(), 123, 456, 789, opts)
	require.NoError(t, err)
	require.NotNil(t, snapshot)
	assert.Nil(t, snapshot.Expiry)
}

func TestNFSSnapshot_Delete(t *testing.T) {
	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockDelete("nfs/spaces/123/filesystems/456/snapshots/789", nil)

	require.NoError(t, base.Client.DeleteNFSSnapshot(context.Background(), 123, 456, 789))
}

func TestNFSSnapshot_Clone(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot_clone")
	require.NoError(t, err)

	client := createMockClient(t)
	opts := linodego.NFSSnapshotCloneOptions{
		Label:   "training-data-clone",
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
	require.NoError(t, err)
	assertNFSSnapshotClone(t, clonedFS)
}

func assertNFSSnapshot(t *testing.T, snapshot *linodego.NFSSnapshot) {
	t.Helper()
	if !assert.NotNil(t, snapshot) {
		return
	}

	assert.Equal(t, 789, snapshot.ID)
	assert.Equal(t, 456, snapshot.FilesystemID)
	assert.Equal(t, 123, snapshot.SpaceID)
	assert.Equal(t, "training-data-clone", snapshot.Label)
	assert.Equal(t, linodego.NFSSnapshotStatusCreating, snapshot.Status)
	assert.False(t, snapshot.Locked)
	assert.Equal(t, linodego.NFSSnapshotSourceManual, snapshot.Source)
	assert.Nil(t, snapshot.PolicyID)
	assert.Equal(t, int64(5368709120), snapshot.SizeBytes)
	assert.Equal(t, int64(10737418240), snapshot.AggregatedSizeBytes)
	if assert.NotNil(t, snapshot.Created) {
		assert.Equal(t, "2026-05-01T14:00:00Z", snapshot.Created.Format(time.RFC3339))
	}
	if assert.NotNil(t, snapshot.Expiry) {
		assert.Equal(t, "2026-05-31T14:00:00Z", snapshot.Expiry.Format(time.RFC3339))
	}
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
	if assert.NotNil(t, filesystem.SourceSnapshotID) {
		assert.Equal(t, 789, *filesystem.SourceSnapshotID)
	}
	assert.Equal(t, int64(10737418240), filesystem.MaxCapacityBytes)
	assert.Equal(t, []string{"tag1", "tag2"}, filesystem.Tags)
	if assert.NotNil(t, filesystem.Created) {
		assert.Equal(t, "2026-05-01T14:00:00Z", filesystem.Created.Format(time.RFC3339))
	}
	if assert.NotNil(t, filesystem.Updated) {
		assert.Equal(t, "2026-05-01T14:00:00Z", filesystem.Updated.Format(time.RFC3339))
	}
}
