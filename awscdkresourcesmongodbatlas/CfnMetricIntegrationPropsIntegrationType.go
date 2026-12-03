package awscdkresourcesmongodbatlas


// Type of metric integration.
//
// Identifies which protocol will be used for the integration. This value cannot be modified after the integration is created.
type CfnMetricIntegrationPropsIntegrationType string

const (
	// OTEL.
	CfnMetricIntegrationPropsIntegrationType_OTEL CfnMetricIntegrationPropsIntegrationType = "OTEL"
)

