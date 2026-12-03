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
        {Order: 190, New: NewAlertEpisodeOwnerRuleDataSource},
        {Order: 340, New: NewUserOnCallLogTimelineDataSource},
        {Order: 349, New: NewMonitorGroupResourceDataSource},
        {Order: 370, New: NewServiceDataSource},
        {Order: 428, New: NewHostFeedDataSource},
        {Order: 437, New: NewKubernetesClusterTeamOwnerDataSource},
        {Order: 439, New: NewDockerHostDataSource},
        {Order: 483, New: NewIotFleetUserOwnerDataSource},
        {Order: 486, New: NewCephClusterTeamOwnerDataSource},
        {Order: 496, New: NewVcenterUserOwnerDataSource},
        {Order: 521, New: NewOffHoursScheduleDataSource},
        {Order: 530, New: NewDatabaseEndpointDataSource},
        {Order: 554, New: NewKubernetesCostAllocationDataSource},
        {Order: 585, New: NewIotFleetUserOwnerLegacyDataSource},
        {Order: 589, New: NewVcenterUserOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 483, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerDataSource, NewLegacy: NewIotFleetUserOwnerLegacyDataSource},
        {Order: 496, Name: "vcenter_user_owner", LegacyName: "v_center_user_owner", New: NewVcenterUserOwnerDataSource, NewLegacy: NewVcenterUserOwnerLegacyDataSource},
    })
}
