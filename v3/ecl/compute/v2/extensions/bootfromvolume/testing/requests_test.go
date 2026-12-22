package testing

import (
	"testing"

	"github.com/nttcom/eclcloud/v3/ecl/compute/v2/extensions/bootfromvolume"

	th "github.com/nttcom/eclcloud/v3/testhelper"
)

func TestBootFromNewVolume(t *testing.T) {

	actual, err := newVolumeRequest.ToServerCreateMap()
	th.AssertNoErr(t, err)
	th.CheckJSONEquals(t, expectedNewVolumeRequest, actual)
}

func TestBootFromExistingVolume(t *testing.T) {
	actual, err := existingVolumeRequest.ToServerCreateMap()
	th.AssertNoErr(t, err)
	th.CheckJSONEquals(t, expectedExistingVolumeRequest, actual)
}

func TestBootFromImage(t *testing.T) {
	actual, err := imageRequest.ToServerCreateMap()
	th.AssertNoErr(t, err)
	th.CheckJSONEquals(t, expectedImageRequest, actual)
}

func TestCreateMultiEphemeralOpts(t *testing.T) {
	actual, err := multiEphemeralRequest.ToServerCreateMap()
	th.AssertNoErr(t, err)
	th.CheckJSONEquals(t, expectedMultiEphemeralRequest, actual)
}

func TestAttachNewVolume(t *testing.T) {
	actual, err := imageAndNewVolumeRequest.ToServerCreateMap()
	th.AssertNoErr(t, err)
	th.CheckJSONEquals(t, expectedImageAndNewVolumeRequest, actual)
}

func TestAttachExistingVolume(t *testing.T) {
	actual, err := imageAndExistingVolumeRequest.ToServerCreateMap()
	th.AssertNoErr(t, err)
	th.CheckJSONEquals(t, expectedImageAndExistingVolumeRequest, actual)
}

func TestBlockDeviceNameAndNoDevice(t *testing.T) {
	opts := bootfromvolume.CreateOptsExt{
		CreateOptsBuilder: baseCreateOptsWithImageRef,
		BlockDevice: []bootfromvolume.BlockDevice{
			{
				SourceType:      bootfromvolume.SourceVolume,
				UUID:            "123456",
				DestinationType: bootfromvolume.DestinationVolume,
				DeviceName:      "/dev/vdb",
			},
			{
				SourceType: bootfromvolume.SourceBlank,
				NoDevice:   true,
				DeviceName: "/dev/vdc",
			},
		},
	}

	actual, err := opts.ToServerCreateMap()
	th.AssertNoErr(t, err)
	th.CheckJSONEquals(t, `
{
	"server": {
		"name": "createdserver",
		"flavorRef": "performance1-1",
		"imageRef": "asdfasdfasdf",
		"block_device_mapping_v2": [
			{
				"uuid": "123456",
				"source_type": "volume",
				"destination_type": "volume",
				"boot_index": 0,
				"delete_on_termination": false,
				"device_name": "/dev/vdb"
			},
			{
				"source_type": "blank",
				"boot_index": 0,
				"delete_on_termination": false,
				"device_name": "/dev/vdc",
				"no_device": true
			}
		]
	}
}`, actual)
}
