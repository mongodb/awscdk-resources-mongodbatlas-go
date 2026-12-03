package awscdkresourcesmongodbatlas


// OAuth 2.0 client credentials configuration. Required when AuthType is `OAUTH2`. Secrets are never returned.
type Oauth struct {
	// How the client authenticates to the token endpoint.
	//
	// `CLIENT_SECRET` sends a shared secret. `PRIVATE_KEY_JWT` signs a client assertion with an Atlas-generated, Atlas-managed key. Register the returned JWKS URL with your identity provider.
	ClientAuthMethod OauthClientAuthMethod `field:"required" json:"clientAuthMethod" yaml:"clientAuthMethod"`
	// OAuth 2.0 client identifier registered with the token endpoint.
	ClientId *string `field:"required" json:"clientId" yaml:"clientId"`
	// OAuth 2.0 token endpoint URL. Must use HTTPS.
	TokenEndpoint *string `field:"required" json:"tokenEndpoint" yaml:"tokenEndpoint"`
	// Shared client secret.
	//
	// Required when ClientAuthMethod is `CLIENT_SECRET`, and rejected for `PRIVATE_KEY_JWT`. Encrypted at rest and never returned.
	ClientSecret *string `field:"optional" json:"clientSecret" yaml:"clientSecret"`
	// Optional OAuth 2.0 scopes requested on the token, sent as a space delimited `scope` parameter. Applies to both client authentication methods.
	Scopes *[]*string `field:"optional" json:"scopes" yaml:"scopes"`
	SigningKeyInfo *SigningKeyInfo `field:"optional" json:"signingKeyInfo" yaml:"signingKeyInfo"`
	// Optional provider-specific parameters added to the token request, for example a resource indicator.
	//
	// Applies to both client authentication methods.
	TokenRequestParams interface{} `field:"optional" json:"tokenRequestParams" yaml:"tokenRequestParams"`
}

