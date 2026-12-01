package shard19

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard19", []OrderedDataSource{
        {Order: 20, New: NewLogDropFilterDataSource},
        {Order: 24, New: NewWatchlistValueDataSource},
        {Order: 37, New: NewSecurityCaseEvidenceDataSource},
        {Order: 99, New: NewAuditLogExportDataSource},
        {Order: 118, New: NewOnCallPolicyDataSource},
        {Order: 236, New: NewMonitorOwnerRuleDataSource},
        {Order: 251, New: NewProxmoxClusterOwnerRuleDataSource},
        {Order: 279, New: NewStatusPageDomainDataSource},
        {Order: 288, New: NewStatusPageHeaderLinkDataSource},
        {Order: 297, New: NewWorkflowDataSource},
        {Order: 397, New: NewInventoryItemRelationshipDataSource},
        {Order: 401, New: NewDashboardDomainDataSource},
        {Order: 482, New: NewIotDeviceCredentialDataSource},
        {Order: 515, New: NewCloudTagSettingDataSource},
        {Order: 537, New: NewQueueLabelRuleDataSource},
        {Order: 554, New: NewProfileDataSource},
        {Order: 584, New: NewIotDeviceCredentialLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 482, Name: "iot_device_credential", LegacyName: "io_t_device_credential", New: NewIotDeviceCredentialDataSource, NewLegacy: NewIotDeviceCredentialLegacyDataSource},
    })
}
