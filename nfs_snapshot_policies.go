package linodego

import (
	"context"
	"encoding/json"
	"time"

	"github.com/linode/linodego/v3/internal/parseabletime"
)

// NFSSnapshotFrequency is the interval between snapshots created by a schedule, as a duration string.
// The constants cover common values; the API accepts other durations such as "12h".
type NFSSnapshotFrequency string

const (
	// NFSSnapshotFrequencyHourly creates a snapshot every hour.
	NFSSnapshotFrequencyHourly NFSSnapshotFrequency = "1h"
	// NFSSnapshotFrequencyDaily creates a snapshot every day.
	NFSSnapshotFrequencyDaily NFSSnapshotFrequency = "1d"
	// NFSSnapshotFrequencyWeekly creates a snapshot every 7 days.
	NFSSnapshotFrequencyWeekly NFSSnapshotFrequency = "7d"
	// NFSSnapshotFrequencyMonthly creates a snapshot every 30 days.
	NFSSnapshotFrequencyMonthly NFSSnapshotFrequency = "30d"
)

// NFSSnapshotPolicyStatus is the convergence status of an NFS Snapshot Policy.
type NFSSnapshotPolicyStatus string

const (
	// NFSSnapshotPolicyStatusActive indicates that an NFS Snapshot Policy is active.
	NFSSnapshotPolicyStatusActive NFSSnapshotPolicyStatus = "active"
	// NFSSnapshotPolicyStatusUpdating indicates that an NFS Snapshot Policy is being updated.
	NFSSnapshotPolicyStatusUpdating NFSSnapshotPolicyStatus = "updating"
	// NFSSnapshotPolicyStatusError indicates that an NFS Snapshot Policy is in an error state.
	NFSSnapshotPolicyStatusError NFSSnapshotPolicyStatus = "error"
)

// NFSSnapshotPolicy represents the singleton policy that controls scheduled automatic snapshots
// of an NFS Filesystem.
type NFSSnapshotPolicy struct {
	Created      *time.Time              `json:"-"`
	FilesystemID int                     `json:"filesystem_id"`
	Status       NFSSnapshotPolicyStatus `json:"status"`
	// Enabled indicates whether automatic snapshot creation is active.
	Enabled bool `json:"enabled"`
	// Prefix is the prefix of generated snapshot labels, which follow the format {prefix}_{timestamp}.
	Prefix string `json:"prefix"`
	// Schedules contains at most 4 entries.
	Schedules []NFSSnapshotScheduleEntry `json:"schedules"`
	Updated   *time.Time                 `json:"-"`
}

// NFSSnapshotScheduleEntry represents a single schedule within an NFS Snapshot Policy.
type NFSSnapshotScheduleEntry struct {
	// Frequency is the interval between snapshots. Each schedule in a policy must use a different frequency.
	Frequency NFSSnapshotFrequency `json:"frequency"`
	// Keep is the retention duration of snapshots created by this schedule (for example, "7d" or "1y").
	// Older snapshots are pruned automatically.
	Keep string `json:"keep"`
	// StartAt is the time of the first snapshot. If omitted, the schedule takes effect immediately
	// on creation and preserves its existing anchor on update.
	StartAt *time.Time `json:"start_at,omitzero"`
}

// NFSSnapshotPolicyUpdateOptions contains fields accepted when creating or updating an NFS Snapshot Policy.
// Omitted fields use their defaults on creation and keep their current values on update.
type NFSSnapshotPolicyUpdateOptions struct {
	// Enabled enables automatic snapshot creation. Schedules are required when enabling a policy.
	Enabled *bool `json:"enabled,omitzero"`
	// Prefix may contain only lowercase alphanumeric characters and hyphens. It defaults to "auto".
	Prefix *string `json:"prefix,omitzero"`
	// Schedules replaces the existing schedules. It accepts 1-4 entries with distinct frequencies.
	Schedules *[]NFSSnapshotScheduleEntry `json:"schedules,omitzero"`
}

// UnmarshalJSON implements json.Unmarshaler.
func (n *NFSSnapshotPolicy) UnmarshalJSON(b []byte) error {
	type Mask NFSSnapshotPolicy

	p := struct {
		*Mask

		Created *parseabletime.ParseableTime `json:"created"`
		Updated *parseabletime.ParseableTime `json:"updated"`
	}{
		Mask: (*Mask)(n),
	}

	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}

	n.Created = (*time.Time)(p.Created)
	n.Updated = (*time.Time)(p.Updated)

	return nil
}

// GetNFSSnapshotPolicy returns the NFS Snapshot Policy of an NFS Filesystem.
// A 404 is returned if no policy has been configured. This endpoint requires the v4beta API.
func (c *Client) GetNFSSnapshotPolicy(ctx context.Context, spaceID int, filesystemID int) (*NFSSnapshotPolicy, error) {
	return doGETRequest[NFSSnapshotPolicy](ctx, c, formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshot-policy", spaceID, filesystemID))
}

// UpsertNFSSnapshotPolicy creates or updates the NFS Snapshot Policy of an NFS Filesystem.
// This endpoint requires the v4beta API.
func (c *Client) UpsertNFSSnapshotPolicy(ctx context.Context, spaceID int, filesystemID int, opts NFSSnapshotPolicyUpdateOptions) (*NFSSnapshotPolicy, error) {
	return doPUTRequest[NFSSnapshotPolicy](ctx, c, formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshot-policy", spaceID, filesystemID), opts)
}

// DeleteNFSSnapshotPolicy deletes the NFS Snapshot Policy of an NFS Filesystem.
// Snapshots already created by the policy are not deleted and expire on their own schedule.
// This endpoint requires the v4beta API.
func (c *Client) DeleteNFSSnapshotPolicy(ctx context.Context, spaceID int, filesystemID int) error {
	return doDELETERequest(ctx, c, formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshot-policy", spaceID, filesystemID))
}
