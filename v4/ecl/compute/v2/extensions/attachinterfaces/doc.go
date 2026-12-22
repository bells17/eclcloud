/*
Package attachinterfaces provides the ability to retrieve and manage network
interfaces through Nova.

Example of Listing a Server's Interfaces

	serverID := "7a6f29ad-e34d-4368-951a-58a08f11cfb7"
	allPages, err := attachinterfaces.List(computeClient, serverID).AllPages()
	if err != nil {
		panic(err)
	}

	allInterfaces, err := attachinterfaces.ExtractInterfaces(allPages)
	if err != nil {
		panic(err)
	}

Example to Create an Interface

	networkID := "8a5fe506-7e9f-4091-899b-96336909d93c"
	attachOpts := attachinterfaces.CreateOpts{
		NetworkID: networkID,
	}

	iface, err := attachinterfaces.Create(computeClient, serverID, attachOpts).Extract()
	if err != nil {
		panic(err)
	}

Example to Get an Interface

	portID := "0dde1598-b374-474e-986f-5b8dd1df1d4e"
	iface, err := attachinterfaces.Get(computeClient, serverID, portID).Extract()
	if err != nil {
		panic(err)
	}

Example to Delete an Interface

	err := attachinterfaces.Delete(computeClient, serverID, portID).ExtractErr()
	if err != nil {
		panic(err)
	}
*/
package attachinterfaces
