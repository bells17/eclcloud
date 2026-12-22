package testing

import (
	"testing"

	"github.com/nttcom/eclcloud/v4/ecl/compute/v2/extensions/attachinterfaces"
	"github.com/nttcom/eclcloud/v4/pagination"
	th "github.com/nttcom/eclcloud/v4/testhelper"
	fakeclient "github.com/nttcom/eclcloud/v4/testhelper/client"
)

func TestListInterface(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	HandleInterfaceListSuccessfully(t)

	count := 0
	err := attachinterfaces.List(fakeclient.ServiceClient(), serverID).EachPage(func(page pagination.Page) (bool, error) {
		count++
		actual, err := attachinterfaces.ExtractInterfaces(page)
		th.AssertNoErr(t, err)
		th.CheckDeepEquals(t, ListInterfacesExpected, actual)
		return true, nil
	})
	th.AssertNoErr(t, err)
	th.CheckEquals(t, 1, count)
}

func TestGetInterface(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	HandleInterfaceGetSuccessfully(t)

	actual, err := attachinterfaces.Get(fakeclient.ServiceClient(), serverID, portID).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &GetInterfaceExpected, actual)
}

func TestCreateInterface(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	HandleInterfaceCreateSuccessfully(t)

	actual, err := attachinterfaces.Create(fakeclient.ServiceClient(), serverID, attachinterfaces.CreateOpts{
		NetworkID: networkID,
		FixedIPs:  []attachinterfaces.FixedIP{{IPAddress: "10.0.0.7"}},
	}).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, &CreateInterfaceExpected, actual)
}

func TestDeleteInterface(t *testing.T) {
	th.SetupHTTP()
	defer th.TeardownHTTP()
	HandleInterfaceDeleteSuccessfully(t)

	err := attachinterfaces.Delete(fakeclient.ServiceClient(), serverID, portID).ExtractErr()
	th.AssertNoErr(t, err)
}
