package shard05

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard05", []OrderedResource{
        {Order: 42, New: NewDataStoreOwnerRuleResource},
        {Order: 45, New: NewCustomDataTypeResource},
        {Order: 114, New: NewIncidentTemplateResource},
        {Order: 152, New: NewAlertOwnerRuleResource},
        {Order: 232, New: NewVcenterLabelRuleResource},
        {Order: 312, New: NewOnCallScheduleOwnerRuleResource},
        {Order: 340, New: NewInventoryItemRelationshipResource},
        {Order: 423, New: NewCephClusterResource},
        {Order: 427, New: NewStorageArrayTeamOwnerResource},
        {Order: 474, New: NewRumApplicationUserOwnerResource},
        {Order: 486, New: NewVcenterLabelRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 232, Name: "vcenter_label_rule", LegacyName: "v_center_label_rule", New: NewVcenterLabelRuleResource, NewLegacy: NewVcenterLabelRuleLegacyResource},
    })
}
