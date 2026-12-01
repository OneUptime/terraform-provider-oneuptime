package shard04

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard04", []OrderedDataSource{
        {Order: 46, New: NewDataStoreFindingDataSource},
        {Order: 184, New: NewAlertPrivacyRuleDataSource},
        {Order: 248, New: NewPodmanHostLabelRuleDataSource},
        {Order: 278, New: NewStatusPageGroupDataSource},
        {Order: 310, New: NewAutoRemediationDecisionDataSource},
        {Order: 315, New: NewRunnerUserOwnerDataSource},
        {Order: 374, New: NewAiAgentDataSource},
        {Order: 420, New: NewStorageArrayFeedDataSource},
        {Order: 441, New: NewNetworkDeviceOwnerRuleDataSource},
        {Order: 467, New: NewPodmanHostDataSource},
        {Order: 524, New: NewCloudResourceUserOwnerDataSource},
        {Order: 543, New: NewRumApplicationOwnerRuleDataSource},
    }, nil)
}
