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
        {Order: 168, New: NewAlertTeamOwnerDataSource},
        {Order: 221, New: NewScheduledMaintenanceMeasurementValueDataSource},
        {Order: 243, New: NewServiceOwnerRuleDataSource},
        {Order: 245, New: NewDockerHostOwnerRuleDataSource},
        {Order: 289, New: NewStatusPageHistoryChartBarColorDataSource},
        {Order: 297, New: NewWorkflowVariableDataSource},
        {Order: 312, New: NewRunnerDataSource},
        {Order: 375, New: NewAiAgentUserOwnerDataSource},
        {Order: 467, New: NewPodmanHostUserOwnerDataSource},
        {Order: 520, New: NewCloudResourceDataSource},
    }, nil)
}
