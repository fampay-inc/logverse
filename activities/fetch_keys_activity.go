package activities

import (
	"context"
	"logverse/config"
	"logverse/model"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.temporal.io/sdk/activity"
)

func listS3Keys(ctx context.Context, params model.S3Query, maxKeys uint16) (model.S3ListResult, error) {

	result := model.S3ListResult{
		Keys: []string{},
	}

	s3Client, err := config.GetS3Client(ctx)

	if err != nil {
		return result, err
	}

	resp, err := s3Client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket:     aws.String(params.Bucket),
		Prefix:     aws.String(params.S3Prefix),
		StartAfter: aws.String(params.Cursor),
		MaxKeys:    aws.Int32(int32(maxKeys)),
	})

	if err != nil {
		return result, err
	}

	result.Bucket = params.Bucket
	stopped := result.ProcessS3ListResult(resp, params.StopAt)
	result.UpdateCursor(params.Cursor)

	if stopped {
		result.Stop = true
	}
	return result, nil
}

// FetchS3FilesActivity is an Temporal Activity function that lists S3 files based on the specified parameters.
// It calls listS3Keys to retrieve the files and then prints each filename.
func FetchS3KeysActivity(ctx context.Context, params model.S3Query) (*model.S3ListResult, error) {
	result, err := listS3Keys(ctx, params, config.S3_LIST_MAX_COUNT)
	if err != nil {
		activity.GetLogger(ctx).Error("Error fetching files", "error", err)
		return nil, err
	}
	return &result, nil
}
