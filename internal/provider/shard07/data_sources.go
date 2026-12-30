package shard07

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard07", []OrderedDataSource{
        {Order: 33, New: NewAlertOnCallRuleOwningTeamDataSource},
        {Order: 119, New: NewDataSecurityAiProposalDataSource},
        {Order: 126, New: NewDataSecurityIssuePullRequestDataSource},
        {Order: 152, New: NewDockerHostLabelRuleDataSource},
        {Order: 154, New: NewDockerHostTeamOwnerDataSource},
        {Order: 163, New: NewEmailLogDataSource},
        {Order: 206, New: NewIncidentMeasurementDataSource},
        {Order: 281, New: NewMetricTypeDataSource},
        {Order: 320, New: NewNetworkSiteLinkDataSource},
        {Order: 341, New: NewOnCallScheduleOwnerRuleDataSource},
        {Order: 355, New: NewPacketCaptureDataSource},
        {Order: 410, New: NewScheduledMaintenanceStateTimelineDataSource},
        {Order: 431, New: NewSecurityCaseStepCheckDataSource},
        {Order: 439, New: NewSecurityEventDataSource},
        {Order: 458, New: NewServiceLabelRuleDataSource},
        {Order: 469, New: NewServiceTeamOwnerDataSource},
        {Order: 506, New: NewTeamDataSource},
        {Order: 513, New: NewTeamUserOwnerDataSource},
        {Order: 517, New: NewExceptionDataSource},
    }, nil)
}
