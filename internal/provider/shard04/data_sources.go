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
        {Order: 277, New: NewStatusPageGroupDataSource},
        {Order: 309, New: NewAutoRemediationDecisionDataSource},
        {Order: 314, New: NewRunnerUserOwnerDataSource},
        {Order: 373, New: NewAiAgentDataSource},
        {Order: 418, New: NewStorageArrayFeedDataSource},
        {Order: 439, New: NewNetworkDeviceOwnerRuleDataSource},
        {Order: 465, New: NewPodmanHostDataSource},
        {Order: 522, New: NewCloudResourceUserOwnerDataSource},
        {Order: 541, New: NewRumApplicationOwnerRuleDataSource},
    }, nil)
}
