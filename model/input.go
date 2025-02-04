package model

import "time"

type InsertClickhouseRowInput struct {
	Res          S3ListResult
	ServiceTable string
}

type FetchFilepathInput struct {
	FilePath string
	Table    string
	Before   time.Time
}

type FetchFilepathOutput struct {
	FilePath string
}
