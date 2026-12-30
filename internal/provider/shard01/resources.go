package shard01

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard01", []OrderedResource{
        {Order: 5, New: NewPostmortemRuleResource},
        {Order: 66, New: NewCloudTagSettingResource},
        {Order: 90, New: NewPipelineOwnerRuleResource},
        {Order: 145, New: NewHostOwnerRuleResource},
        {Order: 173, New: NewIncidentOnCallRuleOwningTeamResource},
        {Order: 209, New: NewIotFleetLabelRuleResource},
        {Order: 218, New: NewKubernetesClusterUserOwnerResource},
        {Order: 224, New: NewLogDropFilterResource},
        {Order: 252, New: NewMonitorStatusResource},
        {Order: 257, New: NewNetworkDeviceResource},
        {Order: 438, New: NewTeamResource},
        {Order: 448, New: NewExceptionResource},
        {Order: 489, New: NewIotFleetLabelRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 209, Name: "iot_fleet_label_rule", LegacyName: "io_t_fleet_label_rule", New: NewIotFleetLabelRuleResource, NewLegacy: NewIotFleetLabelRuleLegacyResource},
    })
}
