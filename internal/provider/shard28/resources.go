package shard28

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard28", []OrderedResource{
        {Order: 123, New: NewDockerSwarmClusterResource},
        {Order: 125, New: NewDockerSwarmClusterLabelRuleResource},
        {Order: 175, New: NewIncidentOwnerRuleOwningTeamResource},
        {Order: 299, New: NewOnCallScheduleLayerUserResource},
        {Order: 323, New: NewProxmoxClusterTeamOwnerResource},
        {Order: 346, New: NewScheduledMaintenanceExternalCalendarResource},
        {Order: 358, New: NewScheduledMaintenanceTemplateResource},
        {Order: 387, New: NewServerlessFunctionOwnerRuleResource},
    }, nil)
}
