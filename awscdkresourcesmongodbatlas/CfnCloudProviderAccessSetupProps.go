package awscdkresourcesmongodbatlas


// Registers the Atlas side of the AWS Cloud Provider Access trust handshake.
//
// It returns the Atlas principal ARN and the per-registration external ID for the customer's AWS::IAM::Role trust policy, and the role id for MongoDB::Atlas::CloudProviderAccessAuthorization and MongoDB::Atlas::EncryptionAtRest.
type CfnCloudProviderAccessSetupProps struct {
	// Unique 24-hexadecimal digit string that identifies your project.
	ProjectId *string `field:"required" json:"projectId" yaml:"projectId"`
	// Atlas features that use the role.
	//
	// The role cannot be deleted while a feature still uses it.
	FeatureUsages *[]*FeatureUsage `field:"optional" json:"featureUsages" yaml:"featureUsages"`
	// The profile is defined in AWS Secret manager.
	//
	// See [Secret Manager Profile setup](../../../examples/profile-secret.yaml).
	Profile *string `field:"optional" json:"profile" yaml:"profile"`
}

