package shard17

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard17", []OrderedDataSource{
        {Order: 17, New: NewExceptionSavedViewDataSource},
        {Order: 66, New: NewDataAssetDataSource},
        {Order: 70, New: NewDataPipelineDataSource},
        {Order: 109, New: NewTracePipelineProcessorDataSource},
        {Order: 127, New: NewIncomingCallPolicyEscalationRuleDataSource},
        {Order: 132, New: NewMonitorSecretDataSource},
        {Order: 133, New: NewIncomingRequestSecretDataSource},
        {Order: 188, New: NewAlertEpisodeOwnerRuleDataSource},
        {Order: 338, New: NewUserOnCallLogTimelineDataSource},
        {Order: 347, New: NewMonitorGroupResourceDataSource},
        {Order: 368, New: NewServiceDataSource},
        {Order: 426, New: NewHostFeedDataSource},
        {Order: 435, New: NewKubernetesClusterTeamOwnerDataSource},
        {Order: 437, New: NewDockerHostDataSource},
        {Order: 481, New: NewIotFleetUserOwnerDataSource},
        {Order: 484, New: NewCephClusterTeamOwnerDataSource},
        {Order: 494, New: NewVcenterUserOwnerDataSource},
        {Order: 519, New: NewOffHoursScheduleDataSource},
        {Order: 528, New: NewDatabaseEndpointDataSource},
        {Order: 552, New: NewKubernetesCostAllocationDataSource},
        {Order: 583, New: NewIotFleetUserOwnerLegacyDataSource},
        {Order: 587, New: NewVcenterUserOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 481, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerDataSource, NewLegacy: NewIotFleetUserOwnerLegacyDataSource},
        {Order: 494, Name: "vcenter_user_owner", LegacyName: "v_center_user_owner", New: NewVcenterUserOwnerDataSource, NewLegacy: NewVcenterUserOwnerLegacyDataSource},
    })
}
