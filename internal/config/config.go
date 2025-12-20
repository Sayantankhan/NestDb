package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	NextDB NextDBConfig `yaml:"nextdb"`
}

type NextDBConfig struct {
	Internal InternalConfig `yaml:"internal"`
}

type InternalConfig struct {
	Storage StorageConfig `yaml:"storage"`
}

type StorageConfig struct {
	PagesPerFile uint64     `yaml:"pagesPerFile"`
	Page         PageConfig `yaml:"page"`
}

type PageConfig struct {
	Size uint64 `yaml:"size"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	cfg.applyDefaults()

	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.NextDB.Internal.Storage.Page.Size == 0 {
		c.NextDB.Internal.Storage.Page.Size = 4096
	}

	if c.NextDB.Internal.Storage.PagesPerFile == 0 {
		c.NextDB.Internal.Storage.PagesPerFile = 1024
	}
}

const (
	PageSize     = 4 * 1024 // 4 KB
	PagesPerFile = 1024     // 1024 * 4KB = 4MB per file
)
