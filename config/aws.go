package config

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const S3_LIST_MAX_COUNT uint16 = 1000

// GetS3Client initializes and returns an Amazon S3 client using the default AWS credential chain.
// This function is intended for production use, where the application runs in an environment
// (e.g., Kubernetes pod) with an IAM role assigned. The IAM role will automatically provide
// the required credentials to the AWS SDK.
//
// The AWS SDK will automatically source credentials from the environment, including:
// - IAM role attached to the pod or instance
// - Environment variables (e.g., AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)
func GetS3Client(ctx context.Context) (*s3.Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx)

	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg)
	return client, nil
}

// GetS3ClientFromProfile initializes and returns an Amazon S3 client using a specific AWS profile.
// This function is intended for development and testing environments, where I have used a local AWS profile
// (e.g., an SSO profile) is used for authentication. The profile must be configured via
// the command `aws configure sso`.
//
// Parameters:
// - profile: The name of the AWS profile to use for authentication.
// - ctx: The context for the operation.
//
// Example usage:
//
//	client, err := GetS3ClientFromProfile("UAT-admin-661238243294", context.Background())
//	if err != nil {
//	    log.Fatalf("failed to create S3 client: %v", err)
//	}
//
// Note: Ensure that the AWS CLI or SDK is configured correctly with the required profiles
// and that the "aws sso login" command is executed if using AWS SSO profiles.
func GetS3ClientFromProfile(profile string, ctx context.Context) (*s3.Client, error) {
	cfg, err := config.LoadDefaultConfig(
		ctx,
		config.WithSharedConfigProfile(profile),
	)

	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg)
	return client, nil
}
