package shard12

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard12", []OrderedResource{
        {Order: 12, New: NewLabelResource},
        {Order: 20, New: NewDetectionRuleResource},
        {Order: 41, New: NewDataStoreTeamOwnerResource},
        {Order: 76, New: NewMetricPipelineRuleResource},
        {Order: 83, New: NewTraceDropFilterResource},
        {Order: 131, New: NewFormSsoResource},
        {Order: 137, New: NewAlertStateTimelineResource},
        {Order: 139, New: NewAlertTeamOwnerResource},
        {Order: 195, New: NewServiceLevelObjectiveTeamOwnerResource},
        {Order: 298, New: NewMonitorGroupResource},
        {Order: 307, New: NewOnCallScheduleTeamOwnerResource},
        {Order: 311, New: NewOnCallDutyPolicyTeamOwnerResource},
        {Order: 413, New: NewPodmanHostUserOwnerResource},
    }, nil)
}
