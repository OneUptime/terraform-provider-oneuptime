package shard29

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard29", []OrderedDataSource{
        {Order: 96, New: NewEntityRiskDataSource},
        {Order: 104, New: NewLlmCostBudgetDataSource},
        {Order: 135, New: NewMonitorCustomFieldDataSource},
        {Order: 195, New: NewIncidentAlertDataSource},
        {Order: 287, New: NewStatusPageSubscriberDataSource},
        {Order: 436, New: NewOnCallTimeLogDataSource},
        {Order: 493, New: NewStorageArrayUserOwnerDataSource},
        {Order: 508, New: NewServerlessFunctionUserOwnerDataSource},
        {Order: 538, New: NewDatabaseLabelRuleDataSource},
    }, nil)
}
