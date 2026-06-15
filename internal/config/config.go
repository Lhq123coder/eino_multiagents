package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	APIKey  string
	Model   string
	BaseURL string
}

func Load() (*Config, error) {
	fileValues := loadDotEnv(".env")

	cfg := &Config{
		APIKey:  firstNonEmpty(strings.TrimSpace(os.Getenv("OPENAI_API_KEY")), fileValues["OPENAI_API_KEY"]),
		Model:   firstNonEmpty(strings.TrimSpace(os.Getenv("OPENAI_MODEL")), fileValues["OPENAI_MODEL"]),
		BaseURL: firstNonEmpty(strings.TrimSpace(os.Getenv("OPENAI_BASE_URL")), fileValues["OPENAI_BASE_URL"]),
	}

	if cfg.APIKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY is required")
	}

	if cfg.Model == "" {
		return nil, fmt.Errorf("OPENAI_MODEL is required")
	}

	return cfg, nil
}

func loadDotEnv(name string) map[string]string {
	values := map[string]string{}

	path, err := filepath.Abs(name)
	if err != nil {
		return values
	}

	file, err := os.Open(path)
	if err != nil {
		return values
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key == "" {
			continue
		}

		values[key] = value
	}

	return values
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}

	return ""
}
