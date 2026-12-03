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
        {Order: 321, New: NewStatusPageSsoDataSource},
        {Order: 363, New: NewIncomingCallPolicyTeamOwnerDataSource},
        {Order: 395, New: NewSourceMapDataSource},
        {Order: 405, New: NewDashboardSsoDataSource},
        {Order: 499, New: NewHostUserOwnerDataSource},
        {Order: 520, New: NewCloudCostSettingDataSource},
        {Order: 522, New: NewCloudSavingsActionDataSource},
    }, nil)
}
