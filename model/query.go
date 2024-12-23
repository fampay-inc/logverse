package model

type S3Query struct {
	Bucket   string // The name of the S3 bucket to fetch files from
	S3Prefix string // The prefix (path) used to filter objects within the bucket, since Logverse has different svc directory names.
	Cursor   string // Can be a directory or filename: The key of the last fetched object; used to resume fetching after from where the previous function call left off
}
