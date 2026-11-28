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
        {Order: 193, New: NewIncidentAlertDataSource},
        {Order: 283, New: NewStatusPageSubscriberDataSource},
        {Order: 429, New: NewOnCallTimeLogDataSource},
        {Order: 486, New: NewStorageArrayUserOwnerDataSource},
        {Order: 500, New: NewServerlessFunctionUserOwnerDataSource},
        {Order: 530, New: NewDatabaseLabelRuleDataSource},
    }, nil)
}
