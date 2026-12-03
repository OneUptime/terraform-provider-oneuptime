package shard07

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard07", []OrderedDataSource{
        {Order: 3, New: NewTeamDataSource},
        {Order: 34, New: NewSecurityCaseStepCheckDataSource},
        {Order: 57, New: NewDataSecurityIssuePullRequestDataSource},
        {Order: 58, New: NewDataSecurityAiProposalDataSource},
        {Order: 183, New: NewAlertOnCallRuleOwningTeamDataSource},
        {Order: 218, New: NewIncidentMeasurementDataSource},
        {Order: 246, New: NewServiceLabelRuleDataSource},
        {Order: 248, New: NewDockerHostLabelRuleDataSource},
        {Order: 295, New: NewScheduledMaintenanceStateTimelineDataSource},
        {Order: 319, New: NewTeamUserOwnerDataSource},
        {Order: 338, New: NewEmailLogDataSource},
        {Order: 362, New: NewOnCallScheduleOwnerRuleDataSource},
        {Order: 371, New: NewServiceTeamOwnerDataSource},
        {Order: 393, New: NewExceptionDataSource},
        {Order: 432, New: NewMetricTypeDataSource},
        {Order: 452, New: NewPacketCaptureDataSource},
        {Order: 460, New: NewNetworkSiteLinkDataSource},
        {Order: 467, New: NewDockerHostTeamOwnerDataSource},
        {Order: 559, New: NewSecurityEventDataSource},
    }, nil)
}
