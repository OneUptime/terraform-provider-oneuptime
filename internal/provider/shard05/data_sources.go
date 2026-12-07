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
        {Order: 159, New: NewFormSubmissionDataSource},
        {Order: 167, New: NewAlertCustomFieldDataSource},
        {Order: 232, New: NewSloOwnerRuleDataSource},
        {Order: 274, New: NewWorkflowLabelRuleDataSource},
        {Order: 324, New: NewMonitorProbeDataSource},
        {Order: 361, New: NewOnCallPolicyLabelRuleDataSource},
        {Order: 368, New: NewIncomingCallPolicyOwnerRuleDataSource},
        {Order: 374, New: NewServiceUserOwnerDataSource},
        {Order: 422, New: NewDockerSwarmClusterFeedDataSource},
        {Order: 428, New: NewOpenstackCloudFeedDataSource},
        {Order: 470, New: NewDockerHostUserOwnerDataSource},
        {Order: 483, New: NewIotFleetDataSource},
        {Order: 496, New: NewVcenterDataSource},
        {Order: 555, New: NewNetworkFlowDataSource},
        {Order: 580, New: NewOpenstackCloudFeedLegacyDataSource},
        {Order: 585, New: NewIotFleetLegacyDataSource},
        {Order: 589, New: NewVcenterLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 428, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedDataSource, NewLegacy: NewOpenstackCloudFeedLegacyDataSource},
        {Order: 483, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetDataSource, NewLegacy: NewIotFleetLegacyDataSource},
        {Order: 496, Name: "vcenter", LegacyName: "v_center", New: NewVcenterDataSource, NewLegacy: NewVcenterLegacyDataSource},
    })
}
