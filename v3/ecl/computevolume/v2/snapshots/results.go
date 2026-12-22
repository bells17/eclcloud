package snapshots

import (
	"encoding/json"
	"time"

	"github.com/nttcom/eclcloud/v3"
	"github.com/nttcom/eclcloud/v3/pagination"
)

// Snapshot contains all the information associated with an Enterprise Cloud
// Snapshot.
type Snapshot struct {
	// Unique identifier for the snapshot.
	ID string `json:"id"`

	// Date created.
	CreatedAt time.Time `json:"-"`

	// Date updated.
	UpdatedAt time.Time `json:"-"`

	// Display name.
	Name string `json:"name"`

	// Display description.
	Description string `json:"description"`

	// ID of the Volume from which this Snapshot was created.
	VolumeID string `json:"volume_id"`

	// Currect status of the Snapshot.
	Status string `json:"status"`

	// Size of the Snapshot, in GB.
	Size int `json:"size"`

	// User-defined key-value pairs.
	Metadata map[string]string `json:"metadata"`
}

// UnmarshalJSON converts our JSON API response into our snapshot struct.
func (r *Snapshot) UnmarshalJSON(b []byte) error {
	type tmp Snapshot
	var s struct {
		tmp
		CreatedAt eclcloud.JSONRFC3339MilliNoZ `json:"created_at"`
		UpdatedAt eclcloud.JSONRFC3339MilliNoZ `json:"updated_at"`
	}
	err := json.Unmarshal(b, &s)
	if err != nil {
		return err
	}
	*r = Snapshot(s.tmp)

	r.CreatedAt = time.Time(s.CreatedAt)
	r.UpdatedAt = time.Time(s.UpdatedAt)

	return err
}

// SnapshotPage is a pagination.Pager that is returned from a call to the List
// function.
type SnapshotPage struct {
	pagination.SinglePageBase
}

// IsEmpty returns true if a SnapshotPage contains no Snapshots.
func (r SnapshotPage) IsEmpty() (bool, error) {
	volumes, err := ExtractSnapshots(r)
	return len(volumes) == 0, err
}

// ExtractSnapshots extracts and returns Snapshots. It is used while iterating
// over a snapshots.List call.
func ExtractSnapshots(r pagination.Page) ([]Snapshot, error) {
	var s []Snapshot
	err := ExtractSnapshotsInto(r, &s)
	return s, err
}

// ExtractSnapshotsInto extracts the snapshots of a page into v.
func ExtractSnapshotsInto(r pagination.Page, v interface{}) error {
	return r.(SnapshotPage).Result.ExtractIntoSlicePtr(v, "snapshots")
}

type commonResult struct {
	eclcloud.Result
}

// Extract will get the Snapshot object out of the commonResult object.
func (r commonResult) Extract() (*Snapshot, error) {
	var s Snapshot
	err := r.ExtractInto(&s)
	return &s, err
}

// ExtractInto extracts the snapshot of a result into v.
func (r commonResult) ExtractInto(v interface{}) error {
	return r.Result.ExtractIntoStructPtr(v, "snapshot")
}

// CreateResult contains the response body and error from a Create request.
type CreateResult struct {
	commonResult
}

// GetResult contains the response body and error from a Get request.
type GetResult struct {
	commonResult
}

// UpdateResult contains the response body and error from an Update request.
type UpdateResult struct {
	commonResult
}

// DeleteResult contains the response body and error from a Delete request.
type DeleteResult struct {
	eclcloud.ErrResult
}
