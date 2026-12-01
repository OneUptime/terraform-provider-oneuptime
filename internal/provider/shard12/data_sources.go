package shard12

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard12", []OrderedDataSource{
        {Order: 15, New: NewMetricSavedViewDataSource},
        {Order: 38, New: NewSecurityCasePriorityDataSource},
        {Order: 76, New: NewDataReconciliationDataSource},
        {Order: 210, New: NewIncidentEpisodeOnCallRuleDataSource},
        {Order: 220, New: NewScheduledMaintenanceMeasurementDataSource},
        {Order: 319, New: NewStatusPageSsoDataSource},
        {Order: 361, New: NewIncomingCallPolicyTeamOwnerDataSource},
        {Order: 393, New: NewSourceMapDataSource},
        {Order: 403, New: NewDashboardSsoDataSource},
        {Order: 497, New: NewHostUserOwnerDataSource},
        {Order: 518, New: NewCloudCostSettingDataSource},
        {Order: 520, New: NewCloudSavingsActionDataSource},
    }, nil)
}
