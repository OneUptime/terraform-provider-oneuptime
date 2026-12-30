package shard17

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard17", []OrderedDataSource{
        {Order: 19, New: NewAlertEpisodeOwnerRuleDataSource},
        {Order: 57, New: NewCephClusterTeamOwnerDataSource},
        {Order: 72, New: NewOffHoursScheduleDataSource},
        {Order: 98, New: NewDataAssetDataSource},
        {Order: 115, New: NewDataPipelineDataSource},
        {Order: 142, New: NewDatabaseEndpointDataSource},
        {Order: 150, New: NewDockerHostDataSource},
        {Order: 164, New: NewExceptionSavedViewDataSource},
        {Order: 180, New: NewHostFeedDataSource},
        {Order: 237, New: NewIncomingCallPolicyEscalationRuleDataSource},
        {Order: 243, New: NewIncomingRequestSecretDataSource},
        {Order: 252, New: NewIotFleetUserOwnerDataSource},
        {Order: 257, New: NewKubernetesClusterTeamOwnerDataSource},
        {Order: 259, New: NewKubernetesCostAllocationDataSource},
        {Order: 289, New: NewMonitorGroupResourceDataSource},
        {Order: 296, New: NewMonitorSecretDataSource},
        {Order: 454, New: NewServiceDataSource},
        {Order: 526, New: NewTracePipelineProcessorDataSource},
        {Order: 530, New: NewUserOnCallLogTimelineDataSource},
        {Order: 544, New: NewVcenterUserOwnerDataSource},
        {Order: 573, New: NewIotFleetUserOwnerLegacyDataSource},
        {Order: 592, New: NewVcenterUserOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 252, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerDataSource, NewLegacy: NewIotFleetUserOwnerLegacyDataSource},
        {Order: 544, Name: "vcenter_user_owner", LegacyName: "v_center_user_owner", New: NewVcenterUserOwnerDataSource, NewLegacy: NewVcenterUserOwnerLegacyDataSource},
    })
}
