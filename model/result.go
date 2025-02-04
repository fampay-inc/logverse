package model

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3ListResult holds the result
// It contains the list of S3 URIs for the objects found and the cursor
// to track the last fetched object for pagination purposes.
type S3ListResult struct {
	Keys   []string // List of S3 URIs corresponding to the objects found in the bucket.
	Bucket string
	Cursor string
	Stop   bool
}

// UpdateCursor updates the Cursor field based on the Keys slice.
// If Keys is non-empty, Cursor is set to the last key.
// Otherwise, it falls back to the provided previousCursor.
func (s *S3ListResult) UpdateCursor(previousCursor string) {
	if len(s.Keys) > 0 {
		s.Cursor = s.Keys[len(s.Keys)-1]
	} else {
		s.Cursor = previousCursor
	}
}

// GetCursor returns the last key in the Keys slice, which represents
// the cursor for pagination. If there are no keys, it returns an empty string.
func (s *S3ListResult) GetCursor() string {
	return s.Cursor
}

// GetCount returns the number of keys stored in the Keys slice as a uint16.
func (s *S3ListResult) GetCount() uint16 {
	return uint16(len(s.Keys))
}

// Last returns the last entry in s3 result set
func (s *S3ListResult) LastKey() string {
	return s.Keys[(len(s.Keys))-1]
}

// First returns first key in s3 result
func (s *S3ListResult) FirstKey() string {
	return s.Keys[0]
}

func (s *S3ListResult) ProcessS3ListResult(response *s3.ListObjectsV2Output, stopAt string) bool {
	for _, item := range response.Contents {
		if *item.Key == stopAt {
			return true
		}
		s.Keys = append(s.Keys, *item.Key)
	}
	return false
}

// Generate the S3 URIs based on the endpoint. Default: s3
// It appends each object's URI (in the form of endpoint://bucket-name/object-key)
// to the Keys slice. The bucket name is passed as a parameter.
func (s *S3ListResult) GetS3URIs() *[]string {
	keys := []string{}
	for _, item := range s.Keys {
		s3URI := fmt.Sprintf("s3://%s/%s", s.Bucket, item)
		keys = append(keys, s3URI)
	}
	return &keys
}
