package awscdkresourcesmongodbatlas


// Authorizes an AWS IAM role against a Cloud Provider Access role registration so Atlas can assume it.
//
// Use MongoDB::Atlas::CloudProviderAccessSetup to register the role first, then use this resource to authorize it. Deleting this resource removes the whole Cloud Provider Access role registration, not only the authorization.
type CfnCloudProviderAccessAuthorizationProps struct {
	// Amazon Resource Name (ARN) that identifies the AWS IAM role that MongoDB Cloud assumes when it accesses resources in your AWS account.
	//
	// Changing this value re-authorizes the same Cloud Provider Access role in place.
	IamAssumedRoleArn *string `field:"required" json:"iamAssumedRoleArn" yaml:"iamAssumedRoleArn"`
	// Unique 24-hexadecimal digit string that identifies your project.
	ProjectId *string `field:"required" json:"projectId" yaml:"projectId"`
	// Unique 24-hexadecimal digit string that identifies the Cloud Provider Access role registration to authorize.
	//
	// This is the RoleId returned by MongoDB::Atlas::CloudProviderAccessSetup.
	RoleId *string `field:"required" json:"roleId" yaml:"roleId"`
	// Atlas features that use the role.
	//
	// The role cannot be deleted while a feature still uses it.
	FeatureUsages *[]*FeatureUsage `field:"optional" json:"featureUsages" yaml:"featureUsages"`
	// The profile is defined in AWS Secret manager.
	//
	// See [Secret Manager Profile setup](../../../examples/profile-secret.yaml).
	Profile *string `field:"optional" json:"profile" yaml:"profile"`
}

