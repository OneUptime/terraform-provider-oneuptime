package shard14

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard14", []OrderedDataSource{
        {Order: 14, New: NewLogSavedViewDataSource},
        {Order: 21, New: NewDetectionRuleDataSource},
        {Order: 51, New: NewDataStoreTeamOwnerDataSource},
        {Order: 82, New: NewPipelineTeamOwnerDataSource},
        {Order: 94, New: NewAutomaticResponsePolicyDataSource},
        {Order: 141, New: NewIncidentStateTimelineDataSource},
        {Order: 170, New: NewAlertTeamOwnerDataSource},
        {Order: 223, New: NewScheduledMaintenanceMeasurementValueDataSource},
        {Order: 246, New: NewServiceOwnerRuleDataSource},
        {Order: 248, New: NewDockerHostOwnerRuleDataSource},
        {Order: 293, New: NewStatusPageHistoryChartBarColorDataSource},
        {Order: 301, New: NewWorkflowVariableDataSource},
        {Order: 316, New: NewRunnerDataSource},
        {Order: 381, New: NewAiAgentUserOwnerDataSource},
        {Order: 474, New: NewPodmanHostUserOwnerDataSource},
        {Order: 528, New: NewCloudResourceDataSource},
    }, nil)
}
