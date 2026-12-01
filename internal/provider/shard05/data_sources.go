package shard05

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard05", []OrderedDataSource{
        {Order: 40, New: NewSecurityCaseNoteTemplateDataSource},
        {Order: 64, New: NewResidencyRuleDataSource},
        {Order: 69, New: NewDataCheckDataSource},
        {Order: 105, New: NewLlmModelPriceDataSource},
        {Order: 116, New: NewSmtpConfigDataSource},
        {Order: 124, New: NewOnCallDutyExecutionLogTimelineDataSource},
        {Order: 139, New: NewIncidentFeedDataSource},
        {Order: 142, New: NewIncidentInternalNoteDataSource},
        {Order: 149, New: NewIncidentRoleDataSource},
        {Order: 157, New: NewFormSubmissionDataSource},
        {Order: 165, New: NewAlertCustomFieldDataSource},
        {Order: 230, New: NewSloOwnerRuleDataSource},
        {Order: 272, New: NewWorkflowLabelRuleDataSource},
        {Order: 322, New: NewMonitorProbeDataSource},
        {Order: 357, New: NewOnCallPolicyLabelRuleDataSource},
        {Order: 364, New: NewIncomingCallPolicyOwnerRuleDataSource},
        {Order: 370, New: NewServiceUserOwnerDataSource},
        {Order: 418, New: NewDockerSwarmClusterFeedDataSource},
        {Order: 424, New: NewOpenstackCloudFeedDataSource},
        {Order: 466, New: NewDockerHostUserOwnerDataSource},
        {Order: 479, New: NewIotFleetDataSource},
        {Order: 492, New: NewVcenterDataSource},
        {Order: 551, New: NewNetworkFlowDataSource},
        {Order: 576, New: NewOpenstackCloudFeedLegacyDataSource},
        {Order: 581, New: NewIotFleetLegacyDataSource},
        {Order: 585, New: NewVcenterLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 424, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedDataSource, NewLegacy: NewOpenstackCloudFeedLegacyDataSource},
        {Order: 479, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetDataSource, NewLegacy: NewIotFleetLegacyDataSource},
        {Order: 492, Name: "vcenter", LegacyName: "v_center", New: NewVcenterDataSource, NewLegacy: NewVcenterLegacyDataSource},
    })
}
