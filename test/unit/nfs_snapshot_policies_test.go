package unit

import (
	"context"
	"testing"

	"github.com/linode/linodego/v2"
	"github.com/stretchr/testify/assert"
)

func TestNFSSnapshotPolicy_Get(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot_policy")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockGet("nfs/spaces/123/filesystems/456/snapshot-policy", fixtureData)

	snapshotPolicy, err := base.Client.GetNFSSnapshotPolicy(context.Background(), 123, 456)
	assert.NoError(t, err)
	assertNFSSnapshotPolicy(t, snapshotPolicy)
}

func TestNFSSnapshotPolicy_Upsert(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot_policy")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockPut("nfs/spaces/123/filesystems/456/snapshot-policy", fixtureData)

	opts := linodego.NFSSnapshotPolicyUpdateOptions{
		Enabled:    new(bool),
		NamePrefix: "training-data-clone",
		Schedules:  &[]linodego.NFSSnapshotScheduleEntry{},
	}

	snapshotPolicy, err := base.Client.UpsertNFSSnapshotPolicy(context.Background(), 123, 456, opts)
	assert.NoError(t, err)
	assertNFSSnapshotPolicy(t, snapshotPolicy)
}

func TestNFSSnapshotPolicy_Delete(t *testing.T) {
	fixtureData, err := fixtures.GetFixture("nfs_snapshot_policy")
	assert.NoError(t, err)

	var base ClientBaseCase
	base.SetUp(t)
	defer base.TearDown(t)

	base.MockDelete("nfs/spaces/123/filesystems/456/snapshot-policy", fixtureData)
	err = base.Client.DeleteNFSSnapshotPolicy(context.Background(), 123, 456)
	assert.NoError(t, err)
}

func assertNFSSnapshotPolicy(t *testing.T, snapshotPolicy *linodego.NFSSnapshotPolicy) {
	t.Helper()
	if !assert.NotNil(t, snapshotPolicy) {
		return
	}

	assert.Equal(t, 456, snapshotPolicy.FilesystemID)
	if assert.NotNil(t, snapshotPolicy.Enabled) {
		assert.Equal(t, true, snapshotPolicy.Enabled)
	}
	if assert.NotNil(t, snapshotPolicy.Schedules) {
		assert.Len(t, snapshotPolicy.Schedules, 2)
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
	}
	assert.Equal(t, "auto", snapshotPolicy.NamePrefix)
}
