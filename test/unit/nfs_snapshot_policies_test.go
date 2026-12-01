package unit

import (
	"context"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/linode/linodego/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNFSSnapshotPolicy_Get(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot_policy")
	require.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("nfs/spaces/123/filesystems/456/snapshot-policy", fixtureData)

	snapshotPolicy, err := base.Client.GetNFSSnapshotPolicy(context.Background(), 123, 456)
	require.NoError(t, err)
	assertNFSSnapshotPolicy(t, snapshotPolicy)
}

func TestNFSSnapshotPolicy_Upsert(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot_policy")
	require.NoError(t, err)

	opts := linodego.NFSSnapshotPolicyUpdateOptions{
		Enabled:    new(false),
		NamePrefix: "training-data-clone",
		Schedules:  &[]linodego.NFSSnapshotScheduleEntry{},
	}

	client := createMockClient(t)
	httpmock.RegisterRegexpResponder(
		"PUT",
		mockRequestURL(t, "nfs/spaces/123/filesystems/456/snapshot-policy"),
		mockRequestBodyValidate(t, opts, fixtureData),
	)

	snapshotPolicy, err := client.UpsertNFSSnapshotPolicy(context.Background(), 123, 456, opts)
	require.NoError(t, err)
	assertNFSSnapshotPolicy(t, snapshotPolicy)
}

func TestNFSSnapshotPolicy_Delete(t *testing.T) {
	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockDelete("nfs/spaces/123/filesystems/456/snapshot-policy", nil)
	require.NoError(t, base.Client.DeleteNFSSnapshotPolicy(context.Background(), 123, 456))
}

func assertNFSSnapshotPolicy(t *testing.T, snapshotPolicy *linodego.NFSSnapshotPolicy) {
	t.Helper()
	require.NotNil(t, snapshotPolicy)

	assert.Equal(t, 456, snapshotPolicy.FilesystemID)
	assert.True(t, snapshotPolicy.Enabled)
	require.Len(t, snapshotPolicy.Schedules, 2)
	assert.Equal(t, linodego.NFSSnapshotScheduleEntry{
		Frequency: linodego.NFSSnapshotFrequencyHourly,
		Minute:    new(0),
		Retain:    24,
	}, snapshotPolicy.Schedules[0])
	assert.Equal(t, linodego.NFSSnapshotScheduleEntry{
		Frequency: linodego.NFSSnapshotFrequencyDaily,
		Hour:      new(2),
		Retain:    7,
	}, snapshotPolicy.Schedules[1])
	assert.Equal(t, "auto", snapshotPolicy.NamePrefix)
}
