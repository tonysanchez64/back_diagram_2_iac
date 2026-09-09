package domain

import (
	"encoding/json"
	"fmt"
)

const (
	AuthTypeAWSAccessKey = "aws_access_key"
)

type Credentials interface {
	GetProvider() Provider
	Validate() error
}

func ParseCredentialsFromBytes(data []byte) (Credentials, error) {
    var header struct {
        AuthType string `json:"auth_type"`
    }
    if err := json.Unmarshal(data, &header); err != nil {
        return nil, fmt.Errorf("error reading credentials header: %w", err)
    }

    if header.AuthType == "" {
        header.AuthType = AuthTypeAWSAccessKey
    }

    switch header.AuthType {
    case AuthTypeAWSAccessKey:
        var awsCreds AwsAccessKeyCredentials
        if err := json.Unmarshal(data, &awsCreds); err != nil {
            return nil, fmt.Errorf("invalid aws_access_key schema: %w", err)
        }
        awsCreds.AuthType = AuthTypeAWSAccessKey 
        return &awsCreds, nil
    default:
        return nil, fmt.Errorf("unknown auth_type '%s'", header.AuthType)
    }
}