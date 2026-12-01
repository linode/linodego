package linodego

import (
	"context"
	"time"
)

type NFSSnapshotFrequency string

const (
	NFSSnapshotFrequencyHourly  NFSSnapshotFrequency = "1h"
	NFSSnapshotFrequencyDaily   NFSSnapshotFrequency = "1d"
	NFSSnapshotFrequencyWeekly  NFSSnapshotFrequency = "7d"
	NFSSnapshotFrequencyMonthly NFSSnapshotFrequency = "30d"
)

type NFSSnapshotPolicyStatus string

const (
	NFSSnapshotPolicyStatusActive   NFSSnapshotPolicyStatus = "active"
	NFSSnapshotPolicyStatusUpdating NFSSnapshotPolicyStatus = "updating"
	NFSSnapshotPolicyStatusError    NFSSnapshotPolicyStatus = "error"
)

type NFSSnapshotPolicy struct {
	FilesystemID int                        `json:"filesystem_id"`
	Status       NFSSnapshotPolicyStatus    `json:"status"`
	Enabled      bool                       `json:"enabled"`
	Prefix       string                     `json:"prefix"`
	Schedules    []NFSSnapshotScheduleEntry `json:"schedules"`
}

type NFSSnapshotScheduleEntry struct {
	Frequency NFSSnapshotFrequency `json:"frequency"`
	Keep      string               `json:"keep"`
	StartAt   *time.Time           `json:"start_at,omitzero"`
}

type NFSSnapshotPolicyUpdateOptions struct {
	Enabled   *bool                       `json:"enabled,omitzero"`
	Prefix    *string                     `json:"prefix,omitzero"`
	Schedules *[]NFSSnapshotScheduleEntry `json:"schedules,omitzero"`
}

func (c *Client) GetNFSSnapshotPolicy(
	ctx context.Context,
	spaceID int,
	filesystemID int,
) (*NFSSnapshotPolicy, error) {
	return doGETRequest[NFSSnapshotPolicy](
		ctx,
		c,
		formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshot-policy", spaceID, filesystemID),
	)
}

func (c *Client) UpsertNFSSnapshotPolicy(
	ctx context.Context,
	spaceID int,
	filesystemID int,
	opts NFSSnapshotPolicyUpdateOptions,
) (*NFSSnapshotPolicy, error) {
	return doPUTRequest[NFSSnapshotPolicy](
		ctx,
		c,
		formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshot-policy", spaceID, filesystemID),
		opts,
	)
}

func (c *Client) DeleteNFSSnapshotPolicy(ctx context.Context, spaceID int, filesystemID int) error {
	return doDELETERequest(
		ctx,
		c,
		formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshot-policy", spaceID, filesystemID),
	)
}
