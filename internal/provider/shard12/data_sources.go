package shard12

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard12", []OrderedDataSource{
        {Order: 69, New: NewCloudCostSettingDataSource},
        {Order: 80, New: NewCloudSavingsActionDataSource},
        {Order: 96, New: NewDashboardSsoDataSource},
        {Order: 117, New: NewDataReconciliationDataSource},
        {Order: 184, New: NewHostUserOwnerDataSource},
        {Order: 193, New: NewIncidentEpisodeOnCallRuleDataSource},
        {Order: 240, New: NewIncomingCallPolicyTeamOwnerDataSource},
        {Order: 280, New: NewMetricSavedViewDataSource},
        {Order: 401, New: NewScheduledMaintenanceMeasurementDataSource},
        {Order: 428, New: NewSecurityCasePriorityDataSource},
        {Order: 495, New: NewStatusPageSsoDataSource},
        {Order: 521, New: NewSourceMapDataSource},
    }, nil)
}
