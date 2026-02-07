package config

const (
	DATA_DIRECTORY            = "data"
	WAL_FILE_LOCAION          = "data/wal.log"
	WAL_TRUNCATE_FILE_LOCAION = "data/wal.truncated"
	WAL_DIRECTORY             = "data"
	WAL_DURABLE_FILE          = "durable.meta"

	CHECKPOINT_META_FILE = "data/checkpoint/checkpoint.meta"

	PAGE_SIZE        uint32 = 4 * 1024 // 4 KB
	WAL_SEGMENT_SIZE uint32 = 1 << 10  // 1MB

)
