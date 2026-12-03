package awscdkresourcesmongodbatlas


// How the client authenticates to the token endpoint.
//
// `CLIENT_SECRET` sends a shared secret. `PRIVATE_KEY_JWT` signs a client assertion with an Atlas-generated, Atlas-managed key. Register the returned JWKS URL with your identity provider.
type OauthClientAuthMethod string

const (
	// CLIENT_SECRET.
	OauthClientAuthMethod_CLIENT_SECRET OauthClientAuthMethod = "CLIENT_SECRET"
	// PRIVATE_KEY_JWT.
	OauthClientAuthMethod_PRIVATE_KEY_JWT OauthClientAuthMethod = "PRIVATE_KEY_JWT"
)

