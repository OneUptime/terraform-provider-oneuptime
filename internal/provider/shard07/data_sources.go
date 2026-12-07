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
        {Order: 364, New: NewOnCallScheduleOwnerRuleDataSource},
        {Order: 373, New: NewServiceTeamOwnerDataSource},
        {Order: 395, New: NewExceptionDataSource},
        {Order: 434, New: NewMetricTypeDataSource},
        {Order: 454, New: NewPacketCaptureDataSource},
        {Order: 462, New: NewNetworkSiteLinkDataSource},
        {Order: 469, New: NewDockerHostTeamOwnerDataSource},
        {Order: 561, New: NewSecurityEventDataSource},
    }, nil)
}
