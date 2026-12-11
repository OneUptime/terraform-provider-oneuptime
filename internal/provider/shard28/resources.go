package shard28

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard28", []OrderedResource{
        {Order: 176, New: NewIncidentOwnerRuleOwningTeamResource},
        {Order: 225, New: NewDockerSwarmClusterLabelRuleResource},
        {Order: 294, New: NewScheduledMaintenanceTemplateResource},
        {Order: 305, New: NewOnCallScheduleLayerUserResource},
        {Order: 310, New: NewScheduledMaintenanceExternalCalendarResource},
        {Order: 417, New: NewDockerSwarmClusterResource},
        {Order: 418, New: NewProxmoxClusterTeamOwnerResource},
        {Order: 449, New: NewServerlessFunctionOwnerRuleResource},
    }, nil)
}
