package config

const (
	WAL_FILE_LOCAION          = "data/wal.log"
	WAL_TRUNCATE_FILE_LOCAION = "data/wal.truncated"
	WAL_DIRECTORY             = "data"
	WAL_DURABLE_FILE          = "durable.meta"

	CHECKPOINT_META_FILE_LOCATION = "checkpoint/"

	WALSegmentSize uint32 = 1 << 20 // 1MB
)
