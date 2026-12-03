package awscdkresourcesmongodbatlas


// Authentication method the integration uses when exporting metrics to the endpoint.
//
// `HEADER` authenticates with the static HTTP headers provided in the `Headers` field, which must be set when this value is used. `OAUTH2` acquires a bearer token from an OAuth 2.0 token endpoint using the `Oauth` field.
type CfnMetricIntegrationPropsAuthType string

const (
	// HEADER.
	CfnMetricIntegrationPropsAuthType_HEADER CfnMetricIntegrationPropsAuthType = "HEADER"
	// OAUTH2.
	CfnMetricIntegrationPropsAuthType_OAUTH2 CfnMetricIntegrationPropsAuthType = "OAUTH2"
)

