package awscdkresourcesmongodbatlas

import (
	"time"
)

// Read-only metadata for the Atlas-managed signing key used by `PRIVATE_KEY_JWT`.
//
// Present only for that method. Register the JwksUri with your identity provider. Atlas rotates the underlying key without changing this URL.
type SigningKeyInfo struct {
	// Signing algorithm of the Atlas-managed key.
	Algorithm *string `field:"optional" json:"algorithm" yaml:"algorithm"`
	// When the currently active signing key was created.
	//
	// This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	CreatedAt *time.Time `field:"optional" json:"createdAt" yaml:"createdAt"`
	// Public JWKS URL serving this integration's signing keys.
	//
	// Fixed for the lifetime of the integration.
	JwksUri *string `field:"optional" json:"jwksUri" yaml:"jwksUri"`
	// Key ID stamped on client assertions, the `SHA-1` thumbprint of the key certificate in uppercase hexadecimal.
	//
	// Changes when Atlas rotates the key.
	Kid *string `field:"optional" json:"kid" yaml:"kid"`
}

