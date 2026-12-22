package testing

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/nttcom/eclcloud/v4/ecl/compute/v2/extensions/attachinterfaces"
	th "github.com/nttcom/eclcloud/v4/testhelper"
	fakeclient "github.com/nttcom/eclcloud/v4/testhelper/client"
)

const serverID = "7a6f29ad-e34d-4368-951a-58a08f11cfb7"
const portID = "0dde1598-b374-474e-986f-5b8dd1df1d4e"
const networkID = "8a5fe506-7e9f-4091-899b-96336909d93c"

// ListInterfacesExpected is the interface expected from the List response.
var ListInterfacesExpected = []attachinterfaces.Interface{
	{
		PortState: "ACTIVE",
		FixedIPs: []attachinterfaces.FixedIP{
			{
				SubnetID:  "d7906db4-a566-4546-b1e4-5c7fa70f0bf3",
				IPAddress: "10.0.0.7",
			},
			{
				SubnetID:  "45906d64-a548-4276-h1f4-5c7fa70f0bf3",
				IPAddress: "10.0.0.8",
			},
		},
		PortID:  portID,
		NetID:   networkID,
		MACAddr: "fa:16:3e:38:2d:80",
	},
}

// GetInterfaceExpected is the interface expected from the Get response.
var GetInterfaceExpected = attachinterfaces.Interface{
	PortState: "ACTIVE",
	FixedIPs: []attachinterfaces.FixedIP{
		{
			SubnetID:  "d7906db4-a566-4546-b1e4-5c7fa70f0bf3",
			IPAddress: "10.0.0.7",
		},
	},
	PortID:  portID,
	NetID:   networkID,
	MACAddr: "fa:16:3e:38:2d:80",
}

// CreateInterfaceExpected is the interface expected from the Create response.
var CreateInterfaceExpected = attachinterfaces.Interface{
	PortState: "ACTIVE",
	FixedIPs: []attachinterfaces.FixedIP{
		{
			SubnetID:  "d7906db4-a566-4546-b1e4-5c7fa70f0bf3",
			IPAddress: "10.0.0.7",
		},
	},
	PortID:  portID,
	NetID:   networkID,
	MACAddr: "fa:16:3e:38:2d:80",
}

// HandleInterfaceListSuccessfully sets up the test server to respond to a List request.
func HandleInterfaceListSuccessfully(t *testing.T) {
	th.Mux.HandleFunc("/servers/"+serverID+"/os-interface", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", fakeclient.TokenID)

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, `{
  "interfaceAttachments": [
    {
      "port_state": "ACTIVE",
      "fixed_ips": [
        {"subnet_id": "d7906db4-a566-4546-b1e4-5c7fa70f0bf3", "ip_address": "10.0.0.7"},
        {"subnet_id": "45906d64-a548-4276-h1f4-5c7fa70f0bf3", "ip_address": "10.0.0.8"}
      ],
      "port_id": "`+portID+`",
      "net_id": "`+networkID+`",
      "mac_addr": "fa:16:3e:38:2d:80"
    }
  ]
}`)
	})
}

const getOutput = `{
  "interfaceAttachment": {
    "port_state": "ACTIVE",
    "fixed_ips": [
      {"subnet_id": "d7906db4-a566-4546-b1e4-5c7fa70f0bf3", "ip_address": "10.0.0.7"}
    ],
    "port_id": "` + portID + `",
    "net_id": "` + networkID + `",
    "mac_addr": "fa:16:3e:38:2d:80"
  }
}`

// HandleInterfaceGetSuccessfully sets up the test server to respond to a Get request.
func HandleInterfaceGetSuccessfully(t *testing.T) {
	th.Mux.HandleFunc("/servers/"+serverID+"/os-interface/"+portID, func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "GET")
		th.TestHeader(t, r, "X-Auth-Token", fakeclient.TokenID)

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, getOutput)
	})
}

// HandleInterfaceCreateSuccessfully sets up the test server to respond to a Create request.
func HandleInterfaceCreateSuccessfully(t *testing.T) {
	th.Mux.HandleFunc("/servers/"+serverID+"/os-interface", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "POST")
		th.TestHeader(t, r, "X-Auth-Token", fakeclient.TokenID)
		th.TestJSONRequest(t, r, `{
  "interfaceAttachment": {
    "net_id": "`+networkID+`",
    "fixed_ips": [
      {"ip_address": "10.0.0.7"}
    ]
  }
}`)

		w.Header().Add("Content-Type", "application/json")
		fmt.Fprint(w, getOutput)
	})
}

// HandleInterfaceDeleteSuccessfully sets up the test server to respond to a Delete request.
func HandleInterfaceDeleteSuccessfully(t *testing.T) {
	th.Mux.HandleFunc("/servers/"+serverID+"/os-interface/"+portID, func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, "DELETE")
		th.TestHeader(t, r, "X-Auth-Token", fakeclient.TokenID)
		w.WriteHeader(http.StatusAccepted)
	})
}
