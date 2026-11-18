package config

import (
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

func Read(path string) (File, error) {
	file, err := os.Open(path)
	if err != nil {
		return File{}, fmt.Errorf("open configuration: %w", err)
	}
	defer file.Close()

	var cfg File

	decoder := yaml.NewDecoder(io.LimitReader(file, 1024*1024))
	decoder.KnownFields(true)

	if err := decoder.Decode(&cfg); err != nil {
		return File{}, fmt.Errorf("invalid configuration YAML: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return File{}, fmt.Errorf("configuration must contain one YAML document")
	}

	if err := cfg.validate(); err != nil {
		return File{}, err
	}

	return cfg, nil
}
