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
        {Order: 181, New: NewAlertOnCallRuleOwningTeamDataSource},
        {Order: 216, New: NewIncidentMeasurementDataSource},
        {Order: 244, New: NewServiceLabelRuleDataSource},
        {Order: 246, New: NewDockerHostLabelRuleDataSource},
        {Order: 293, New: NewScheduledMaintenanceStateTimelineDataSource},
        {Order: 317, New: NewTeamUserOwnerDataSource},
        {Order: 336, New: NewEmailLogDataSource},
        {Order: 360, New: NewOnCallScheduleOwnerRuleDataSource},
        {Order: 369, New: NewServiceTeamOwnerDataSource},
        {Order: 391, New: NewExceptionDataSource},
        {Order: 430, New: NewMetricTypeDataSource},
        {Order: 450, New: NewPacketCaptureDataSource},
        {Order: 458, New: NewNetworkSiteLinkDataSource},
        {Order: 465, New: NewDockerHostTeamOwnerDataSource},
        {Order: 557, New: NewSecurityEventDataSource},
    }, nil)
}
