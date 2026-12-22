package testing

import (
	"time"

	"github.com/nttcom/eclcloud/v4/ecl/computevolume/v2/snapshots"
)

const idSnapshot1 = "3fbbcccf-d058-4502-8844-6feeffdf4cb5"
const idSnapshot2 = "e8d5a8b8-0f4c-4d2c-8b4b-8d1b3d0b2c9f"
const idVolume1 = "5aa119a8-d25b-45a7-8d1b-88e127885635"

const listResponse = `{
	"snapshots": [{
		"id": "3fbbcccf-d058-4502-8844-6feeffdf4cb5",
		"name": "snapshot-001",
		"description": "Daily Backup",
		"volume_id": "5aa119a8-d25b-45a7-8d1b-88e127885635",
		"status": "available",
		"size": 30,
		"created_at": "2019-02-06T08:06:57.000000",
		"updated_at": "2019-02-06T08:08:00.000000",
		"metadata": {"key": "v1"}
	}, {
		"id": "e8d5a8b8-0f4c-4d2c-8b4b-8d1b3d0b2c9f",
		"name": "snapshot-002",
		"description": "Weekly Backup",
		"volume_id": "5aa119a8-d25b-45a7-8d1b-88e127885635",
		"status": "creating",
		"size": 30,
		"created_at": "2019-02-07T08:06:57.000000",
		"updated_at": "2019-02-07T08:06:57.000000",
		"metadata": {}
	}]
}`

const getResponse = `{
	"snapshot": {
		"id": "3fbbcccf-d058-4502-8844-6feeffdf4cb5",
		"name": "snapshot-001",
		"description": "Daily Backup",
		"volume_id": "5aa119a8-d25b-45a7-8d1b-88e127885635",
		"status": "available",
		"size": 30,
		"created_at": "2019-02-06T08:06:57.000000",
		"updated_at": "2019-02-06T08:08:00.000000",
		"metadata": {"key": "v1"}
	}
}`

const createRequest = `{
	"snapshot": {
		"volume_id": "5aa119a8-d25b-45a7-8d1b-88e127885635",
		"force": true,
		"name": "snapshot-001",
		"description": "Daily Backup",
		"metadata": {"key": "v1"}
	}
}`

const updateRequest = `{
	"snapshot": {
		"name": "snapshot-001-update",
		"description": "Daily Backup update"
	}
}`

const updateResponse = `{
	"snapshot": {
		"id": "3fbbcccf-d058-4502-8844-6feeffdf4cb5",
		"name": "snapshot-001-update",
		"description": "Daily Backup update",
		"volume_id": "5aa119a8-d25b-45a7-8d1b-88e127885635",
		"status": "available",
		"size": 30,
		"created_at": "2019-02-06T08:06:57.000000",
		"updated_at": "2019-02-06T09:00:00.000000",
		"metadata": {"key": "v1"}
	}
}`

var expectedSnapshot1 = snapshots.Snapshot{
	ID:          idSnapshot1,
	Name:        "snapshot-001",
	Description: "Daily Backup",
	VolumeID:    idVolume1,
	Status:      "available",
	Size:        30,
	CreatedAt:   time.Date(2019, 2, 6, 8, 6, 57, 0, time.UTC),
	UpdatedAt:   time.Date(2019, 2, 6, 8, 8, 0, 0, time.UTC),
	Metadata:    map[string]string{"key": "v1"},
}

var expectedSnapshot2 = snapshots.Snapshot{
	ID:          idSnapshot2,
	Name:        "snapshot-002",
	Description: "Weekly Backup",
	VolumeID:    idVolume1,
	Status:      "creating",
	Size:        30,
	CreatedAt:   time.Date(2019, 2, 7, 8, 6, 57, 0, time.UTC),
	UpdatedAt:   time.Date(2019, 2, 7, 8, 6, 57, 0, time.UTC),
	Metadata:    map[string]string{},
}

var expectedSnapshotUpdated = snapshots.Snapshot{
	ID:          idSnapshot1,
	Name:        "snapshot-001-update",
	Description: "Daily Backup update",
	VolumeID:    idVolume1,
	Status:      "available",
	Size:        30,
	CreatedAt:   time.Date(2019, 2, 6, 8, 6, 57, 0, time.UTC),
	UpdatedAt:   time.Date(2019, 2, 6, 9, 0, 0, 0, time.UTC),
	Metadata:    map[string]string{"key": "v1"},
}
