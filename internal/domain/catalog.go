package domain

// Strongly-typed domain constants for AWS Resource Types.
const (
	ResourceTypeAWSVPC           ResourceType = "aws_vpc"
	ResourceTypeAWSSubnet        ResourceType = "aws_subnet"
	ResourceTypeAWSSecurityGroup ResourceType = "aws_security_group"
	ResourceTypeAWSEC2Instance   ResourceType = "aws_ec2_instance"
	ResourceTypeAWSS3Bucket      ResourceType = "aws_s3_bucket"
)

// Strongly-typed domain constants for Resource Property Keys.
const (
	PropKeyCIDRBlock           PropertyKey = "cidr_block"
	PropKeyAMI                 PropertyKey = "ami"
	PropKeyInstanceType        PropertyKey = "instance_type"
	PropKeyVPCSecurityGroupIDs PropertyKey = "vpc_security_group_ids"
	PropKeyTags                PropertyKey = "tags"
	PropKeyBucketName          PropertyKey = "bucket_name"
	PropKeyVersioning          PropertyKey = "versioning"
)
