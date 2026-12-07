package shard26

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard26", []OrderedDataSource{
        {Order: 4, New: NewTeamCustomFieldDataSource},
        {Order: 44, New: NewSecurityPlaybookRunDataSource},
        {Order: 48, New: NewDataSecurityIdentityDataSource},
        {Order: 74, New: NewBiDashboardDataSource},
        {Order: 92, New: NewBlocklistFeedDataSource},
        {Order: 101, New: NewSecurityTelemetrySourceDataSource},
        {Order: 131, New: NewMonitorDataSource},
        {Order: 266, New: NewXcpNgPoolLabelRuleDataSource},
        {Order: 284, New: NewStatusPageAnnouncementDataSource},
        {Order: 311, New: NewAutoRemediationSuggestionDataSource},
        {Order: 316, New: NewRunnerTeamOwnerDataSource},
        {Order: 394, New: NewTeamOrLabelBudgetDataSource},
        {Order: 468, New: NewAddressNameDataSource},
        {Order: 474, New: NewProxmoxClusterDataSource},
        {Order: 502, New: NewCollectorConfigDataSource},
        {Order: 527, New: NewCloudResourceTeamOwnerDataSource},
        {Order: 533, New: NewDatabaseFeedDataSource},
    }, nil)
}
