/*
Package snapshots provides information and interaction with snapshots in the
Enterprise Cloud Block Storage service. A snapshot is a point in time copy of
the data contained in an Enterprise Cloud volume.

Example to List Snapshots

	allPages, err := snapshots.List(client, snapshots.ListOpts{}).AllPages()
	if err != nil {
		panic(err)
	}

	allSnapshots, err := snapshots.ExtractSnapshots(allPages)
	if err != nil {
		panic(err)
	}

Example to Create a Snapshot

	createOpts := snapshots.CreateOpts{
		VolumeID: "5aa119a8-d25b-45a7-8d1b-88e127885635",
		Name:     "snapshot-001",
	}

	snapshot, err := snapshots.Create(client, createOpts).Extract()
	if err != nil {
		panic(err)
	}

Example to Update a Snapshot

	name := "new-name"
	updateOpts := snapshots.UpdateOpts{Name: &name}

	snapshot, err := snapshots.Update(client, snapshotID, updateOpts).Extract()
	if err != nil {
		panic(err)
	}

Example to Delete a Snapshot

	err := snapshots.Delete(client, snapshotID).ExtractErr()
	if err != nil {
		panic(err)
	}
*/
package snapshots
