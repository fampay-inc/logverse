package model

import "time"

type S3Query struct {
	Bucket   string // The name of the S3 bucket to fetch files from
	S3Prefix string // The prefix (path) used to filter objects within the bucket, since Logverse has different svc directory names.
	Cursor   string // Can be a directory or filename: The key of the last fetched object; used to resume fetching after from where the previous function call left off
	StopAt   string // Filename post stop processing
}

type SyncS3LogsWorkflowInp struct {
	S3QueryIn    S3Query
	ServiceTable string
	Delay        time.Duration
	FileType     string
	Args 	   string
}
