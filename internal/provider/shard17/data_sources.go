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
        {Order: 337, New: NewUserOnCallLogTimelineDataSource},
        {Order: 346, New: NewMonitorGroupResourceDataSource},
        {Order: 367, New: NewServiceDataSource},
        {Order: 424, New: NewHostFeedDataSource},
        {Order: 433, New: NewKubernetesClusterTeamOwnerDataSource},
        {Order: 435, New: NewDockerHostDataSource},
        {Order: 479, New: NewIotFleetUserOwnerDataSource},
        {Order: 482, New: NewCephClusterTeamOwnerDataSource},
        {Order: 492, New: NewVcenterUserOwnerDataSource},
        {Order: 517, New: NewOffHoursScheduleDataSource},
        {Order: 526, New: NewDatabaseEndpointDataSource},
        {Order: 550, New: NewKubernetesCostAllocationDataSource},
        {Order: 580, New: NewIotFleetUserOwnerLegacyDataSource},
        {Order: 584, New: NewVcenterUserOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 479, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerDataSource, NewLegacy: NewIotFleetUserOwnerLegacyDataSource},
        {Order: 492, Name: "vcenter_user_owner", LegacyName: "v_center_user_owner", New: NewVcenterUserOwnerDataSource, NewLegacy: NewVcenterUserOwnerLegacyDataSource},
    })
}
