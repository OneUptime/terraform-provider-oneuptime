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
        {Order: 264, New: NewXcpNgPoolLabelRuleDataSource},
        {Order: 282, New: NewStatusPageAnnouncementDataSource},
        {Order: 309, New: NewAutoRemediationSuggestionDataSource},
        {Order: 314, New: NewRunnerTeamOwnerDataSource},
        {Order: 390, New: NewTeamOrLabelBudgetDataSource},
        {Order: 464, New: NewAddressNameDataSource},
        {Order: 470, New: NewProxmoxClusterDataSource},
        {Order: 498, New: NewCollectorConfigDataSource},
        {Order: 523, New: NewCloudResourceTeamOwnerDataSource},
        {Order: 529, New: NewDatabaseFeedDataSource},
    }, nil)
}
