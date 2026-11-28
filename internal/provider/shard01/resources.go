package shard01

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard01", []OrderedResource{
        {Order: 2, New: NewTeamResource},
        {Order: 19, New: NewLogDropFilterResource},
        {Order: 62, New: NewPipelineOwnerRuleResource},
        {Order: 104, New: NewMonitorStatusResource},
        {Order: 172, New: NewIncidentOnCallRuleOwningTeamResource},
        {Order: 207, New: NewHostOwnerRuleResource},
        {Order: 224, New: NewIotFleetLabelRuleResource},
        {Order: 272, New: NewPostmortemRuleResource},
        {Order: 334, New: NewExceptionResource},
        {Order: 375, New: NewKubernetesClusterUserOwnerResource},
        {Order: 377, New: NewNetworkDeviceResource},
        {Order: 448, New: NewCloudTagSettingResource},
        {Order: 482, New: NewIotFleetLabelRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 224, Name: "iot_fleet_label_rule", LegacyName: "io_t_fleet_label_rule", New: NewIotFleetLabelRuleResource, NewLegacy: NewIotFleetLabelRuleLegacyResource},
    })
}
