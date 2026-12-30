package shard26

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard26", []OrderedDataSource{
        {Order: 50, New: NewAutoRemediationSuggestionDataSource},
        {Order: 78, New: NewCloudResourceTeamOwnerDataSource},
        {Order: 108, New: NewBiDashboardDataSource},
        {Order: 124, New: NewDataSecurityIdentityDataSource},
        {Order: 143, New: NewDatabaseFeedDataSource},
        {Order: 177, New: NewCollectorConfigDataSource},
        {Order: 283, New: NewMonitorDataSource},
        {Order: 300, New: NewAddressNameDataSource},
        {Order: 370, New: NewProxmoxClusterDataSource},
        {Order: 394, New: NewRunnerTeamOwnerDataSource},
        {Order: 419, New: NewBlocklistFeedDataSource},
        {Order: 444, New: NewSecurityPlaybookRunDataSource},
        {Order: 446, New: NewSecurityTelemetrySourceDataSource},
        {Order: 476, New: NewStatusPageAnnouncementDataSource},
        {Order: 508, New: NewTeamCustomFieldDataSource},
        {Order: 520, New: NewTeamOrLabelBudgetDataSource},
        {Order: 562, New: NewXcpNgPoolLabelRuleDataSource},
    }, nil)
}
