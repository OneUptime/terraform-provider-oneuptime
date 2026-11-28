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
        {Order: 290, New: NewScheduledMaintenanceTemplateResource},
        {Order: 301, New: NewOnCallScheduleLayerUserResource},
        {Order: 304, New: NewScheduledMaintenanceExternalCalendarResource},
        {Order: 410, New: NewDockerSwarmClusterResource},
        {Order: 411, New: NewProxmoxClusterTeamOwnerResource},
        {Order: 441, New: NewServerlessFunctionOwnerRuleResource},
    }, nil)
}
