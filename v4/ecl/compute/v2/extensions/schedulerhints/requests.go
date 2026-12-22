package schedulerhints

import (
	"github.com/nttcom/eclcloud/v4/ecl/compute/v2/servers"
)

// SchedulerHintsOptsBuilder builds the os:scheduler_hints map.
type SchedulerHintsOptsBuilder interface {
	ToServerSchedulerHintsMap() (map[string]interface{}, error)
}

// SchedulerHints represents a set of scheduling hints that are passed to the
// OpenStack scheduler.
type SchedulerHints struct {
	// Group specifies a Server Group to place the instance in.
	Group string

	// DifferentHost will place the instance on a compute node that does not
	// host the given instances.
	DifferentHost []string

	// SameHost will place the instance on a compute node that hosts the given
	// instances.
	SameHost []string

	// Query is a conditional statement that results in compute nodes able to
	// host the instance.
	Query []interface{}

	// TargetCell specifies the name of a cell to host the instance.
	TargetCell string

	// BuildNearHostIP specifies a subnet of compute nodes to host the instance.
	BuildNearHostIP string

	// AdditionalProperties are arbitrary key/values that are not validated by
	// nova.
	AdditionalProperties map[string]interface{}
}

// ToServerSchedulerHintsMap assembles a request body for scheduler hints.
func (opts SchedulerHints) ToServerSchedulerHintsMap() (map[string]interface{}, error) {
	sh := make(map[string]interface{})

	if opts.Group != "" {
		sh["group"] = opts.Group
	}

	if len(opts.DifferentHost) > 0 {
		sh["different_host"] = opts.DifferentHost
	}

	if len(opts.SameHost) > 0 {
		sh["same_host"] = opts.SameHost
	}

	if len(opts.Query) > 0 {
		sh["query"] = opts.Query
	}

	if opts.TargetCell != "" {
		sh["target_cell"] = opts.TargetCell
	}

	if opts.BuildNearHostIP != "" {
		sh["build_near_host_ip"] = opts.BuildNearHostIP
	}

	if opts.AdditionalProperties != nil {
		for k, v := range opts.AdditionalProperties {
			sh[k] = v
		}
	}

	return sh, nil
}

// CreateOptsExt adds a SchedulerHints option to the base CreateOpts.
type CreateOptsExt struct {
	servers.CreateOptsBuilder

	// SchedulerHints provides a set of hints to the scheduler.
	SchedulerHints SchedulerHintsOptsBuilder
}

// ToServerCreateMap adds the SchedulerHints option to the base server creation
// options.
func (opts CreateOptsExt) ToServerCreateMap() (map[string]interface{}, error) {
	base, err := opts.CreateOptsBuilder.ToServerCreateMap()
	if err != nil {
		return nil, err
	}

	if opts.SchedulerHints == nil {
		return base, nil
	}

	schedulerHints, err := opts.SchedulerHints.ToServerSchedulerHintsMap()
	if err != nil {
		return nil, err
	}

	if len(schedulerHints) == 0 {
		return base, nil
	}

	base["os:scheduler_hints"] = schedulerHints

	return base, nil
}
