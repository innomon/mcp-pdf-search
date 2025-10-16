package config

import (
	"encoding/json"
	"os"
)

// Config holds the server configuration.
type Config struct {
	EmbeddingModelGGUF string `json:"embeddingModelGGUF"`
	DataStoragePath    string `json:"dataStoragePath"`
	LogDataPath        string `json:"logDataPath"`
	JWTAdminPublicKey  string `json:"jwtAdminPublicKey"`
	Domain             string `json:"domain"`
	Port               int    `json:"port"`
	ChunkSize          int    `json:"chunkSize"`
}

// LoadConfig loads the configuration from a file.
// If the file path is empty, it looks for "config.json" in the current directory.
func LoadConfig(filePath string) (*Config, error) {
	if filePath == "" {
		filePath = "config.json"
	}

	configFile, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultConfig(), nil
		}
		return nil, err
	}
	defer configFile.Close()

	var config Config
	decoder := json.NewDecoder(configFile)
	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// defaultConfig returns a default configuration.
func defaultConfig() *Config {
	return &Config{
		EmbeddingModelGGUF: "embedding-gemma-300m.gguf",
		DataStoragePath:    "data",
		LogDataPath:        "logs",
		JWTAdminPublicKey:  "", // Should be provided
		Domain:             "localhost",
		Port:               8080,
		ChunkSize:          512,
	}
}
