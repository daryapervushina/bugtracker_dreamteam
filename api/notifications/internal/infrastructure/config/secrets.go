package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func requiredSecret(name, path string) (string, error) {
	v, present := os.LookupEnv(name)
	if !present {
		values, err := godotenv.Read(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("read secrets file: %w", err)
		}

		v = values[name]
	}

	if v == "" {
		return "", fmt.Errorf("%s is required", name)
	}

	return v, nil
}
