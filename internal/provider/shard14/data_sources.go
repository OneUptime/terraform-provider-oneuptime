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
        {Order: 245, New: NewServiceOwnerRuleDataSource},
        {Order: 247, New: NewDockerHostOwnerRuleDataSource},
        {Order: 292, New: NewStatusPageHistoryChartBarColorDataSource},
        {Order: 300, New: NewWorkflowVariableDataSource},
        {Order: 315, New: NewRunnerDataSource},
        {Order: 378, New: NewAiAgentUserOwnerDataSource},
        {Order: 471, New: NewPodmanHostUserOwnerDataSource},
        {Order: 524, New: NewCloudResourceDataSource},
    }, nil)
}
