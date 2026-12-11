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
        {Order: 247, New: NewServiceLabelRuleDataSource},
        {Order: 249, New: NewDockerHostLabelRuleDataSource},
        {Order: 296, New: NewScheduledMaintenanceStateTimelineDataSource},
        {Order: 320, New: NewTeamUserOwnerDataSource},
        {Order: 339, New: NewEmailLogDataSource},
        {Order: 365, New: NewOnCallScheduleOwnerRuleDataSource},
        {Order: 374, New: NewServiceTeamOwnerDataSource},
        {Order: 396, New: NewExceptionDataSource},
        {Order: 435, New: NewMetricTypeDataSource},
        {Order: 455, New: NewPacketCaptureDataSource},
        {Order: 463, New: NewNetworkSiteLinkDataSource},
        {Order: 470, New: NewDockerHostTeamOwnerDataSource},
        {Order: 563, New: NewSecurityEventDataSource},
    }, nil)
}
