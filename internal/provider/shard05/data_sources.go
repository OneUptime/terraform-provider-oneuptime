package shard05

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard05", []OrderedDataSource{
        {Order: 11, New: NewAlertCustomFieldDataSource},
        {Order: 107, New: NewDataCheckDataSource},
        {Order: 128, New: NewResidencyRuleDataSource},
        {Order: 155, New: NewDockerHostUserOwnerDataSource},
        {Order: 157, New: NewDockerSwarmClusterFeedDataSource},
        {Order: 173, New: NewFormSubmissionDataSource},
        {Order: 202, New: NewIncidentFeedDataSource},
        {Order: 204, New: NewIncidentInternalNoteDataSource},
        {Order: 224, New: NewIncidentRoleDataSource},
        {Order: 239, New: NewIncomingCallPolicyOwnerRuleDataSource},
        {Order: 248, New: NewIotFleetDataSource},
        {Order: 263, New: NewLlmModelPriceDataSource},
        {Order: 295, New: NewMonitorProbeDataSource},
        {Order: 316, New: NewNetworkFlowDataSource},
        {Order: 334, New: NewOnCallDutyExecutionLogTimelineDataSource},
        {Order: 336, New: NewOnCallPolicyLabelRuleDataSource},
        {Order: 350, New: NewOpenstackCloudFeedDataSource},
        {Order: 427, New: NewSecurityCaseNoteTemplateDataSource},
        {Order: 465, New: NewSloOwnerRuleDataSource},
        {Order: 470, New: NewServiceUserOwnerDataSource},
        {Order: 473, New: NewSmtpConfigDataSource},
        {Order: 539, New: NewVcenterDataSource},
        {Order: 548, New: NewWorkflowLabelRuleDataSource},
        {Order: 569, New: NewIotFleetLegacyDataSource},
        {Order: 578, New: NewOpenstackCloudFeedLegacyDataSource},
        {Order: 587, New: NewVcenterLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 248, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetDataSource, NewLegacy: NewIotFleetLegacyDataSource},
        {Order: 350, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedDataSource, NewLegacy: NewOpenstackCloudFeedLegacyDataSource},
        {Order: 539, Name: "vcenter", LegacyName: "v_center", New: NewVcenterDataSource, NewLegacy: NewVcenterLegacyDataSource},
    })
}
