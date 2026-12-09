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
        {Order: 341, New: NewUserOnCallLogTimelineDataSource},
        {Order: 350, New: NewMonitorGroupResourceDataSource},
        {Order: 373, New: NewServiceDataSource},
        {Order: 431, New: NewHostFeedDataSource},
        {Order: 440, New: NewKubernetesClusterTeamOwnerDataSource},
        {Order: 442, New: NewDockerHostDataSource},
        {Order: 486, New: NewIotFleetUserOwnerDataSource},
        {Order: 489, New: NewCephClusterTeamOwnerDataSource},
        {Order: 499, New: NewVcenterUserOwnerDataSource},
        {Order: 524, New: NewOffHoursScheduleDataSource},
        {Order: 533, New: NewDatabaseEndpointDataSource},
        {Order: 557, New: NewKubernetesCostAllocationDataSource},
        {Order: 588, New: NewIotFleetUserOwnerLegacyDataSource},
        {Order: 592, New: NewVcenterUserOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 486, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerDataSource, NewLegacy: NewIotFleetUserOwnerLegacyDataSource},
        {Order: 499, Name: "vcenter_user_owner", LegacyName: "v_center_user_owner", New: NewVcenterUserOwnerDataSource, NewLegacy: NewVcenterUserOwnerLegacyDataSource},
    })
}
