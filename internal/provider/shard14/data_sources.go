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
        {Order: 290, New: NewStatusPageHistoryChartBarColorDataSource},
        {Order: 298, New: NewWorkflowVariableDataSource},
        {Order: 313, New: NewRunnerDataSource},
        {Order: 376, New: NewAiAgentUserOwnerDataSource},
        {Order: 469, New: NewPodmanHostUserOwnerDataSource},
        {Order: 522, New: NewCloudResourceDataSource},
    }, nil)
}
