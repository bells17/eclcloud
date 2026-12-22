package testing

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/nttcom/eclcloud/v3/ecl/computevolume/v2/snapshots"
	"github.com/nttcom/eclcloud/v3/pagination"
	th "github.com/nttcom/eclcloud/v3/testhelper"
	fakeclient "github.com/nttcom/eclcloud/v3/testhelper/client"
)

func TestListSnapshots(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/snapshots/detail", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", fakeclient.TokenID)
		th.TestFormValues(t, r, map[string]string{"volume_id": idVolume1})

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, listResponse)
	})

	count := 0
	err := snapshots.List(fakeclient.ServiceClient(), snapshots.ListOpts{VolumeID: idVolume1}).EachPage(func(page pagination.Page) (bool, error) {
		count++
		actual, err := snapshots.ExtractSnapshots(page)
		th.AssertNoErr(t, err)
		th.CheckDeepEquals(t, []snapshots.Snapshot{expectedSnapshot1, expectedSnapshot2}, actual)
		return true, nil
	})
	th.AssertNoErr(t, err)
	th.CheckEquals(t, 1, count)
}

func TestGetSnapshot(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/snapshots/"+idSnapshot1, func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", fakeclient.TokenID)

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, getResponse)
	})

	actual, err := snapshots.Get(fakeclient.ServiceClient(), idSnapshot1).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &expectedSnapshot1, actual)
}

func TestCreateSnapshot(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/snapshots", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", fakeclient.TokenID)
		th.TestJSONRequest(t, r, createRequest)

		w.Header().Add("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, getResponse)
	})

	actual, err := snapshots.Create(fakeclient.ServiceClient(), snapshots.CreateOpts{
		VolumeID:    idVolume1,
		Force:       true,
		Name:        "snapshot-001",
		Description: "Daily Backup",
		Metadata:    map[string]string{"key": "v1"},
	}).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &expectedSnapshot1, actual)
}

func TestCreateSnapshotMissingVolumeID(t *testing.T) {
	_, err := snapshots.CreateOpts{Name: "x"}.ToSnapshotCreateMap()
	if err == nil {
		t.Fatal("expected error for missing volume_id")
	}
}

func TestUpdateSnapshot(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/snapshots/"+idSnapshot1, func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "PUT")
		th.TestHeader(t, r, "X-Auth-Token", fakeclient.TokenID)
		th.TestJSONRequest(t, r, updateRequest)

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, updateResponse)
	})

	name := "snapshot-001-update"
	description := "Daily Backup update"
	actual, err := snapshots.Update(fakeclient.ServiceClient(), idSnapshot1, snapshots.UpdateOpts{
		Name:        &name,
		Description: &description,
	}).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &expectedSnapshotUpdated, actual)
}

func TestDeleteSnapshot(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()

	th.Mux.HandleFunc("/snapshots/"+idSnapshot1, func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "DELETE")
		th.TestHeader(t, r, "X-Auth-Token", fakeclient.TokenID)
		w.WriteHeader(http.StatusAccepted)
	})

	err := snapshots.Delete(fakeclient.ServiceClient(), idSnapshot1).ExtractErr()
	th.AssertNoErr(t, err)
}
