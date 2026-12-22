/*
Package schedulerhints extends the server create request with the
os:scheduler_hints option, which gives the scheduler hints about where to
place a new server.

Example to Create a Server in a Server Group

	schedulerHints := schedulerhints.SchedulerHints{
		Group: "e1ce0d62-6a7c-4a5c-8e4f-5b9a7e4c0f8d",
	}

	createOpts := schedulerhints.CreateOptsExt{
		CreateOptsBuilder: servers.CreateOpts{
			Name:      "server_name",
			ImageRef:  "image-uuid",
			FlavorRef: "flavor-uuid",
		},
		SchedulerHints: schedulerHints,
	}

	server, err := servers.Create(computeClient, createOpts).Extract()
	if err != nil {
		panic(err)
	}
*/
package schedulerhints
