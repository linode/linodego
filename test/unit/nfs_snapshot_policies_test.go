package unit

import (
	"context"
	"testing"
	"time"

	"github.com/jarcoal/httpmock"
	"github.com/linode/linodego/v3"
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
		Enabled: new(false),
		Prefix:  new("training-data-clone"),
		Schedules: &[]linodego.NFSSnapshotScheduleEntry{
			{
				Frequency: linodego.NFSSnapshotFrequencyHourly,
				Keep:      "24h",
				StartAt:   new(time.Date(2026, time.May, 1, 14, 0, 0, 0, time.UTC)),
			},
			{
				Frequency: linodego.NFSSnapshotFrequencyDaily,
				Keep:      "7d",
			},
		},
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
	assert.Equal(t, linodego.NFSSnapshotPolicyStatusActive, snapshotPolicy.Status)
	assert.True(t, snapshotPolicy.Enabled)
	require.Len(t, snapshotPolicy.Schedules, 2)
	startAt := time.Date(2026, time.May, 1, 14, 0, 0, 0, time.UTC)
	assert.Equal(t, linodego.NFSSnapshotScheduleEntry{
		Frequency: linodego.NFSSnapshotFrequencyHourly,
		Keep:      "24h",
		StartAt:   &startAt,
	}, snapshotPolicy.Schedules[0])
	assert.Equal(t, linodego.NFSSnapshotScheduleEntry{
		Frequency: linodego.NFSSnapshotFrequencyDaily,
		Keep:      "7d",
	}, snapshotPolicy.Schedules[1])
	assert.Equal(t, "auto", snapshotPolicy.Prefix)
}
