package shard14

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard14", []OrderedDataSource{
        {Order: 2, New: NewAiAgentUserOwnerDataSource},
        {Order: 35, New: NewAlertTeamOwnerDataSource},
        {Order: 74, New: NewCloudResourceDataSource},
        {Order: 112, New: NewPipelineTeamOwnerDataSource},
        {Order: 138, New: NewDataStoreTeamOwnerDataSource},
        {Order: 148, New: NewDetectionRuleDataSource},
        {Order: 153, New: NewDockerHostOwnerRuleDataSource},
        {Order: 229, New: NewIncidentStateTimelineDataSource},
        {Order: 270, New: NewLogSavedViewDataSource},
        {Order: 361, New: NewPodmanHostUserOwnerDataSource},
        {Order: 393, New: NewRunnerDataSource},
        {Order: 402, New: NewScheduledMaintenanceMeasurementValueDataSource},
        {Order: 415, New: NewAutomaticResponsePolicyDataSource},
        {Order: 468, New: NewServiceOwnerRuleDataSource},
        {Order: 483, New: NewStatusPageHistoryChartBarColorDataSource},
        {Order: 552, New: NewWorkflowVariableDataSource},
    }, nil)
}
