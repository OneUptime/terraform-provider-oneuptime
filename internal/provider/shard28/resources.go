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
        {Order: 224, New: NewDockerSwarmClusterLabelRuleResource},
        {Order: 293, New: NewScheduledMaintenanceTemplateResource},
        {Order: 304, New: NewOnCallScheduleLayerUserResource},
        {Order: 307, New: NewScheduledMaintenanceExternalCalendarResource},
        {Order: 414, New: NewDockerSwarmClusterResource},
        {Order: 415, New: NewProxmoxClusterTeamOwnerResource},
        {Order: 445, New: NewServerlessFunctionOwnerRuleResource},
    }, nil)
}
