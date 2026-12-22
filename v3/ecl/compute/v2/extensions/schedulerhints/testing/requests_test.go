package testing

import (
	"testing"

	"github.com/nttcom/eclcloud/v3/ecl/compute/v2/extensions/bootfromvolume"
	"github.com/nttcom/eclcloud/v3/ecl/compute/v2/extensions/schedulerhints"
	"github.com/nttcom/eclcloud/v3/ecl/compute/v2/servers"
	th "github.com/nttcom/eclcloud/v3/testhelper"
)

func TestCreateOpts(t *testing.T) {
	base := servers.CreateOpts{
		Name:      "createdserver",
		ImageRef:  "asdfasdfasdf",
		FlavorRef: "performance1-1",
	}

	opts := schedulerhints.CreateOptsExt{
		CreateOptsBuilder: base,
		SchedulerHints: schedulerhints.SchedulerHints{
			Group:           "101aed42-22d9-4a3e-9ba1-21103b0d1aba",
			DifferentHost:   []string{"a0cf03a5-d921-4877-bb5c-86d26cf818e1"},
			SameHost:        []string{"8c19174f-4220-44f0-824a-cd1eeef10287"},
			Query:           []interface{}{">=", "$free_ram_mb", "1024"},
			TargetCell:      "foobar",
			BuildNearHostIP: "192.168.1.1/24",
			AdditionalProperties: map[string]interface{}{
				"reservation": "a0cf03a5-d921-4877-bb5c-86d26cf818e1",
			},
		},
	}

	actual, err := opts.ToServerCreateMap()
	th.AssertNoErr(t, err)
	th.CheckJSONEquals(t, `
{
	"server": {
		"name": "createdserver",
		"imageRef": "asdfasdfasdf",
		"flavorRef": "performance1-1"
	},
	"os:scheduler_hints": {
		"group": "101aed42-22d9-4a3e-9ba1-21103b0d1aba",
		"different_host": ["a0cf03a5-d921-4877-bb5c-86d26cf818e1"],
		"same_host": ["8c19174f-4220-44f0-824a-cd1eeef10287"],
		"query": [">=", "$free_ram_mb", "1024"],
		"target_cell": "foobar",
		"build_near_host_ip": "192.168.1.1/24",
		"reservation": "a0cf03a5-d921-4877-bb5c-86d26cf818e1"
	}
}`, actual)
}

func TestCreateOptsEmptyHints(t *testing.T) {
	base := servers.CreateOpts{
		Name:      "createdserver",
		ImageRef:  "asdfasdfasdf",
		FlavorRef: "performance1-1",
	}

	opts := schedulerhints.CreateOptsExt{
		CreateOptsBuilder: base,
		SchedulerHints:    schedulerhints.SchedulerHints{},
	}

	actual, err := opts.ToServerCreateMap()
	th.AssertNoErr(t, err)
	th.CheckJSONEquals(t, `
{
	"server": {
		"name": "createdserver",
		"imageRef": "asdfasdfasdf",
		"flavorRef": "performance1-1"
	}
}`, actual)
}

func TestCreateOptsChainedWithBootFromVolume(t *testing.T) {
	base := servers.CreateOpts{
		Name:      "createdserver",
		FlavorRef: "performance1-1",
	}

	bfv := bootfromvolume.CreateOptsExt{
		CreateOptsBuilder: base,
		BlockDevice: []bootfromvolume.BlockDevice{
			{
				UUID:                "123456",
				SourceType:          bootfromvolume.SourceImage,
				DestinationType:     bootfromvolume.DestinationVolume,
				VolumeSize:          10,
				DeleteOnTermination: true,
			},
		},
	}

	opts := schedulerhints.CreateOptsExt{
		CreateOptsBuilder: bfv,
		SchedulerHints: schedulerhints.SchedulerHints{
			Group: "101aed42-22d9-4a3e-9ba1-21103b0d1aba",
		},
	}

	actual, err := opts.ToServerCreateMap()
	th.AssertNoErr(t, err)
	th.CheckJSONEquals(t, `
{
	"server": {
		"name": "createdserver",
		"flavorRef": "performance1-1",
		"imageRef": "",
		"block_device_mapping_v2": [
			{
				"uuid": "123456",
				"source_type": "image",
				"destination_type": "volume",
				"boot_index": 0,
				"delete_on_termination": true,
				"volume_size": 10
			}
		]
	},
	"os:scheduler_hints": {
		"group": "101aed42-22d9-4a3e-9ba1-21103b0d1aba"
	}
}`, actual)
}
