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
        {Order: 129, New: NewFormSsoResource},
        {Order: 135, New: NewAlertStateTimelineResource},
        {Order: 137, New: NewAlertTeamOwnerResource},
        {Order: 193, New: NewServiceLevelObjectiveTeamOwnerResource},
        {Order: 295, New: NewMonitorGroupResource},
        {Order: 302, New: NewOnCallScheduleTeamOwnerResource},
        {Order: 306, New: NewOnCallDutyPolicyTeamOwnerResource},
        {Order: 407, New: NewPodmanHostUserOwnerResource},
    }, nil)
}
