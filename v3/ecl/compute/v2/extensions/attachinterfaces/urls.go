package attachinterfaces

import "github.com/nttcom/eclcloud/v3"

func listURL(c *eclcloud.ServiceClient, serverID string) string {
	return c.ServiceURL("servers", serverID, "os-interface")
}

func createURL(c *eclcloud.ServiceClient, serverID string) string {
	return listURL(c, serverID)
}

func getURL(c *eclcloud.ServiceClient, serverID, portID string) string {
	return c.ServiceURL("servers", serverID, "os-interface", portID)
}

func deleteURL(c *eclcloud.ServiceClient, serverID, portID string) string {
	return getURL(c, serverID, portID)
}
