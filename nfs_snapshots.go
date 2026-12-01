package linodego

import (
	"context"
	"encoding/json"
	"time"

	"github.com/linode/linodego/v2/internal/parseabletime"
)

type NFSSnapshotStatus string

const (
	NFSSnapshotStatusCreating NFSSnapshotStatus = "creating"
	NFSSnapshotStatusActive   NFSSnapshotStatus = "active"
	NFSSnapshotStatusDeleting NFSSnapshotStatus = "deleting"
	NFSSnapshotStatusFailed   NFSSnapshotStatus = "failed"
)

type NFSSnapshotSource string

const (
	NFSSnapshotSourceManual NFSSnapshotSource = "manual"
	NFSSnapshotSourcePolicy NFSSnapshotSource = "policy"
)

type NFSSnapshot struct {
	ID                  int               `json:"id"`
	FilesystemID        int               `json:"filesystem_id"`
	SpaceID             int               `json:"space_id"`
	Label               string            `json:"label"`
	Status              NFSSnapshotStatus `json:"status"`
	Created             *time.Time        `json:"-"`
	Expiry              *time.Time        `json:"-"`
	Locked              bool              `json:"locked"`
	Source              NFSSnapshotSource `json:"source"`
	PolicyID            *int              `json:"policy_id"`
	SizeBytes           int64             `json:"size_bytes"`
	AggregatedSizeBytes int64             `json:"aggregated_size_bytes"`
}

type NFSSnapshotCreateOptions struct {
	Label  string  `json:"label"`
	Expiry *string `json:"expiry,omitzero"`
	Locked *bool   `json:"locked,omitzero"`
}

type NFSSnapshotUpdateOptions struct {
	Expiry **string `json:"expiry,omitzero"`
	Locked *bool    `json:"locked,omitzero"`
}

type NFSSnapshotCloneOptions struct {
	Label   string    `json:"label"`
	SpaceID *int      `json:"space_id,omitzero"`
	SizeGib *int      `json:"size_gib,omitzero"`
	Tags    *[]string `json:"tags,omitzero"`
}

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

func (c *Client) DeleteNFSSnapshot(ctx context.Context, spaceID int, filesystemID int, snapshotID int) error {
	return doDELETERequest(
		ctx,
		c,
		formatAPIPath("nfs/spaces/%d/filesystems/%d/snapshots/%d", spaceID, filesystemID, snapshotID),
	)
}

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
