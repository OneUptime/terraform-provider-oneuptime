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
        {Order: 292, New: NewScheduledMaintenanceStateTimelineDataSource},
        {Order: 316, New: NewTeamUserOwnerDataSource},
        {Order: 335, New: NewEmailLogDataSource},
        {Order: 359, New: NewOnCallScheduleOwnerRuleDataSource},
        {Order: 368, New: NewServiceTeamOwnerDataSource},
        {Order: 390, New: NewExceptionDataSource},
        {Order: 428, New: NewMetricTypeDataSource},
        {Order: 448, New: NewPacketCaptureDataSource},
        {Order: 456, New: NewNetworkSiteLinkDataSource},
        {Order: 463, New: NewDockerHostTeamOwnerDataSource},
        {Order: 555, New: NewSecurityEventDataSource},
    }, nil)
}
