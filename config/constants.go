package config

type FileFormat string

const (
	Parquet     FileFormat = "parquet"
	JSONEachRow       FileFormat = "JSONEachRow"
	LineAsString FileFormat = "LineAsString"
)