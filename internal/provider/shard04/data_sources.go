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
        {Order: 186, New: NewAlertPrivacyRuleDataSource},
        {Order: 251, New: NewPodmanHostLabelRuleDataSource},
        {Order: 281, New: NewStatusPageGroupDataSource},
        {Order: 313, New: NewAutoRemediationDecisionDataSource},
        {Order: 318, New: NewRunnerUserOwnerDataSource},
        {Order: 379, New: NewAiAgentDataSource},
        {Order: 425, New: NewStorageArrayFeedDataSource},
        {Order: 446, New: NewNetworkDeviceOwnerRuleDataSource},
        {Order: 472, New: NewPodmanHostDataSource},
        {Order: 530, New: NewCloudResourceUserOwnerDataSource},
        {Order: 549, New: NewRumApplicationOwnerRuleDataSource},
    }, nil)
}
