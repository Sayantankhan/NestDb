package config

const (
	WAL_FILE_LOCAION          = "data/wal.log"
	WAL_TRUNCATE_FILE_LOCAION = "data/wal.truncated"
	WAL_DIRECTORY             = "data"
	WAL_DURABLE_FILE          = "durable.meta"

	CHECKPOINT_META_FILE = "data/checkpoint/checkpoint.meta"

	WAL_SEGMENT_SIZE uint32 = 1 << 20 // 1MB
)
