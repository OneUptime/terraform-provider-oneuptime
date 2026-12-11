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
        {Order: 212, New: NewIncidentEpisodeOnCallRuleDataSource},
        {Order: 222, New: NewScheduledMaintenanceMeasurementDataSource},
        {Order: 322, New: NewStatusPageSsoDataSource},
        {Order: 366, New: NewIncomingCallPolicyTeamOwnerDataSource},
        {Order: 398, New: NewSourceMapDataSource},
        {Order: 408, New: NewDashboardSsoDataSource},
        {Order: 503, New: NewHostUserOwnerDataSource},
        {Order: 524, New: NewCloudCostSettingDataSource},
        {Order: 526, New: NewCloudSavingsActionDataSource},
    }, nil)
}
