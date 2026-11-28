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
        {Order: 318, New: NewStatusPageSsoDataSource},
        {Order: 360, New: NewIncomingCallPolicyTeamOwnerDataSource},
        {Order: 392, New: NewSourceMapDataSource},
        {Order: 401, New: NewDashboardSsoDataSource},
        {Order: 495, New: NewHostUserOwnerDataSource},
        {Order: 516, New: NewCloudCostSettingDataSource},
        {Order: 518, New: NewCloudSavingsActionDataSource},
    }, nil)
}
