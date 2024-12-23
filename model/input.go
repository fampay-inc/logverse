package model

type InsertClickhouseRowInput struct {
	Res          S3ListResult
	ServiceTable string
	Service      string
}
