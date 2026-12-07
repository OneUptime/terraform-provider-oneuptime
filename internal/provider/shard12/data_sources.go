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
        {Order: 365, New: NewIncomingCallPolicyTeamOwnerDataSource},
        {Order: 397, New: NewSourceMapDataSource},
        {Order: 407, New: NewDashboardSsoDataSource},
        {Order: 501, New: NewHostUserOwnerDataSource},
        {Order: 522, New: NewCloudCostSettingDataSource},
        {Order: 524, New: NewCloudSavingsActionDataSource},
    }, nil)
}
