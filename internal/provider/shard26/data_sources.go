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
        {Order: 267, New: NewXcpNgPoolLabelRuleDataSource},
        {Order: 285, New: NewStatusPageAnnouncementDataSource},
        {Order: 312, New: NewAutoRemediationSuggestionDataSource},
        {Order: 317, New: NewRunnerTeamOwnerDataSource},
        {Order: 395, New: NewTeamOrLabelBudgetDataSource},
        {Order: 469, New: NewAddressNameDataSource},
        {Order: 475, New: NewProxmoxClusterDataSource},
        {Order: 504, New: NewCollectorConfigDataSource},
        {Order: 529, New: NewCloudResourceTeamOwnerDataSource},
        {Order: 535, New: NewDatabaseFeedDataSource},
    }, nil)
}
