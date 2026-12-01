package shard28

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard28", []OrderedResource{
        {Order: 174, New: NewIncidentOwnerRuleOwningTeamResource},
        {Order: 222, New: NewDockerSwarmClusterLabelRuleResource},
        {Order: 291, New: NewScheduledMaintenanceTemplateResource},
        {Order: 302, New: NewOnCallScheduleLayerUserResource},
        {Order: 305, New: NewScheduledMaintenanceExternalCalendarResource},
        {Order: 412, New: NewDockerSwarmClusterResource},
        {Order: 413, New: NewProxmoxClusterTeamOwnerResource},
        {Order: 443, New: NewServerlessFunctionOwnerRuleResource},
    }, nil)
}
