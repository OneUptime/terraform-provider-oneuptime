package shard12

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard12", []OrderedResource{
        {Order: 30, New: NewAlertTeamOwnerResource},
        {Order: 36, New: NewAlertStateTimelineResource},
        {Order: 106, New: NewDataStoreTeamOwnerResource},
        {Order: 115, New: NewDetectionRuleResource},
        {Order: 137, New: NewFormSsoResource},
        {Order: 219, New: NewLabelResource},
        {Order: 235, New: NewMetricPipelineRuleResource},
        {Order: 242, New: NewMonitorGroupResource},
        {Order: 290, New: NewOnCallDutyPolicyTeamOwnerResource},
        {Order: 294, New: NewOnCallScheduleTeamOwnerResource},
        {Order: 313, New: NewPodmanHostUserOwnerResource},
        {Order: 402, New: NewServiceLevelObjectiveTeamOwnerResource},
        {Order: 453, New: NewTraceDropFilterResource},
    }, nil)
}
