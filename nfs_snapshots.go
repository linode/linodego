package linodego

import (
	"context"
	"encoding/json"
	"time"

	"github.com/linode/linodego/v3/internal/parseabletime"
)

// NFSSnapshotStatus is the lifecycle state of an NFS Snapshot.
type NFSSnapshotStatus string

const (
	// NFSSnapshotStatusCreating indicates that an NFS Snapshot is being created.
	NFSSnapshotStatusCreating NFSSnapshotStatus = "creating"
	// NFSSnapshotStatusActive indicates that an NFS Snapshot is active.
	NFSSnapshotStatusActive NFSSnapshotStatus = "active"
	// NFSSnapshotStatusDeleting indicates that an NFS Snapshot is being deleted.
	NFSSnapshotStatusDeleting NFSSnapshotStatus = "deleting"
	// NFSSnapshotStatusFailed indicates that an NFS Snapshot failed to be created.
	NFSSnapshotStatusFailed NFSSnapshotStatus = "failed"
)

// NFSSnapshotSource describes how an NFS Snapshot was created.
type NFSSnapshotSource string

const (
	// NFSSnapshotSourceManual indicates that an NFS Snapshot was created on demand.
	NFSSnapshotSourceManual NFSSnapshotSource = "manual"
	// NFSSnapshotSourcePolicy indicates that an NFS Snapshot was created by an NFS Snapshot Policy.
	NFSSnapshotSourcePolicy NFSSnapshotSource = "policy"
)

// NFSSnapshot represents a point-in-time capture of an NFS Filesystem.
// Snapshots do not consume filesystem quota.
type NFSSnapshot struct {
	ID           int `json:"id"`
	FilesystemID int `json:"filesystem_id"`
	SpaceID      int `json:"space_id"`
	// Label is immutable after creation and is also the directory name used to access the snapshot
	// over NFS at {mount_target}/.snapshot/{label}/.
	Label  string            `json:"label"`
	Status NFSSnapshotStatus `json:"status"`
	// Created is the snapshot creation timestamp.
	Created *time.Time `json:"-"`
	// Expiry is the time at which the snapshot is automatically deleted. It is nil if the snapshot never expires.
	Expiry *time.Time `json:"-"`
	// Locked indicates that deletion protection is enabled. A locked snapshot cannot be deleted.
	Locked bool              `json:"locked"`
	Source NFSSnapshotSource `json:"source"`
	// PolicyID is the ID of the NFS Snapshot Policy that created this snapshot, not a snapshot ID.
	// It is nil for manually created snapshots.
	PolicyID *int `json:"policy_id"`
	// SizeBytes is the capacity that would be freed if only this snapshot were deleted.
	SizeBytes int64 `json:"size_bytes"`
	// AggregatedSizeBytes is the capacity that would be freed by deleting this snapshot and all older snapshots
	// on the filesystem.
	AggregatedSizeBytes int64 `json:"aggregated_size_bytes"`
}

// NFSSnapshotCreateOptions contains fields accepted when creating an NFS Snapshot.
type NFSSnapshotCreateOptions struct {
	// Label must be unique within the filesystem, is 3-48 lowercase alphanumeric or hyphen characters,
	// and is immutable after creation.
	Label string `json:"label"`
	// Expiry is a duration relative to creation time (for example, "24h" or "30d").
	// If omitted, the snapshot never expires.
	Expiry *string `json:"expiry,omitzero"`
	// Locked enables deletion protection.
	Locked *bool `json:"locked,omitzero"`
}

// NFSSnapshotUpdateOptions contains fields accepted when updating an NFS Snapshot.
type NFSSnapshotUpdateOptions struct {
	// Expiry is a duration relative to the time of the update (for example, "30d").
	// Set it to a pointer to a nil *string to remove automatic expiry.
	Expiry **string `json:"expiry,omitzero"`
	// Locked enables deletion protection. A locked snapshot cannot be unlocked without administrative authorization.
	Locked *bool `json:"locked,omitzero"`
}

// NFSSnapshotCloneOptions contains fields accepted when cloning an NFS Snapshot to a new NFS Filesystem.
type NFSSnapshotCloneOptions struct {
	// Label is the label of the new filesystem and must be unique within the destination NFS Space.
	Label string `json:"label"`
	// SpaceID is the NFS Space to create the clone in. It defaults to the NFS Space of the source filesystem.
	SpaceID *int `json:"space_id,omitzero"`
	// SizeGib is the quota of the clone in GiB and must be at least the size of the snapshot data.
	SizeGib *int `json:"size_gib,omitzero"`
	// Tags are the tags of the new filesystem.
	Tags *[]string `json:"tags,omitzero"`
}

// UnmarshalJSON implements json.Unmarshaler.
func (n *NFSSnapshot) UnmarshalJSON(b []byte) error {
	type Mask NFSSnapshot

	p := struct {
		*Mask

		Created *parseabletime.ParseableTime `json:"created"`
		Expiry  *parseabletime.ParseableTime `json:"expiry"`
	}{
		Mask: (*Mask)(n),
	}

	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}

	n.Created = (*time.Time)(p.Created)
	n.Expiry = (*time.Time)(p.Expiry)

	return nil
}

// ListNFSSnapshots lists NFS Snapshots of an NFS Filesystem. This endpoint requires the v4beta API.
func (c *Client) ListNFSSnapshots(
	ctx context.Context,
	spaceID int,
	filesystemID int,
	opts *ListOptions,
) ([]NFSSnapshot, error) {
	return getPaginatedResults[NFSSnapshot](
		ctx,
		c,
		formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshots", spaceID, filesystemID),
		opts,
	)
}

// GetNFSSnapshot returns an NFS Snapshot of an NFS Filesystem. This endpoint requires the v4beta API.
func (c *Client) GetNFSSnapshot(
	ctx context.Context,
	spaceID int,
	filesystemID int,
	snapshotID int,
) (*NFSSnapshot, error) {
	return doGETRequest[NFSSnapshot](
		ctx,
		c,
		formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshots/%d", spaceID, filesystemID, snapshotID),
	)
}

// CreateNFSSnapshot creates an NFS Snapshot of an NFS Filesystem. The label must be unique within the filesystem;
// a duplicate label is rejected with a 409 Conflict. This endpoint requires the v4beta API.
func (c *Client) CreateNFSSnapshot(
	ctx context.Context,
	spaceID int,
	filesystemID int,
	opts NFSSnapshotCreateOptions,
) (*NFSSnapshot, error) {
	return doPOSTRequest[NFSSnapshot](
		ctx,
		c,
		formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshots", spaceID, filesystemID),
		opts,
	)
}

// DeleteNFSSnapshot deletes an NFS Snapshot of an NFS Filesystem. Deleting a locked snapshot is rejected
// with a 409 Conflict. This endpoint requires the v4beta API.
func (c *Client) DeleteNFSSnapshot(ctx context.Context, spaceID int, filesystemID int, snapshotID int) error {
	return doDELETERequest(
		ctx,
		c,
		formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshots/%d", spaceID, filesystemID, snapshotID),
	)
}

// UpdateNFSSnapshot updates the lock state and expiry of an NFS Snapshot. This endpoint requires the v4beta API.
func (c *Client) UpdateNFSSnapshot(
	ctx context.Context,
	spaceID int,
	filesystemID int,
	snapshotID int,
	opts NFSSnapshotUpdateOptions,
) (*NFSSnapshot, error) {
	return doPUTRequest[NFSSnapshot](
		ctx,
		c,
		formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshots/%d", spaceID, filesystemID, snapshotID),
		opts,
	)
}

// CloneNFSSnapshot creates a new, independent NFS Filesystem from an NFS Snapshot.
// The clone starts with an empty access policy, so no clients can mount it until one is configured.
// This endpoint requires the v4beta API.
func (c *Client) CloneNFSSnapshot(
	ctx context.Context,
	spaceID int,
	filesystemID int,
	snapshotID int,
	opts NFSSnapshotCloneOptions,
) (*NFSFilesystem, error) {
	return doPOSTRequest[NFSFilesystem](
		ctx,
		c,
		formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshots/%d/clone", spaceID, filesystemID, snapshotID),
		opts,
	)
}
