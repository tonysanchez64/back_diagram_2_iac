package domain

import "errors"

type AwsAccessKeyCredentials struct {
	AuthType  string `json:"auth_type"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	Region    string `json:"region"`
}

func (c AwsAccessKeyCredentials) GetProvider() Provider {
	return ProviderAWS
}

func (c AwsAccessKeyCredentials) Validate() error {
	if c.AuthType != AuthTypeAWSAccessKey {
		return errors.New("invalid auth_type")
	}
	if c.AccessKey == "" || c.SecretKey == "" {
		return errors.New("access_key and secret_key are required")
	}
	if c.Region == "" {
		return errors.New("region is required")
	}
	return nil
}
