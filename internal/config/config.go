package config

import (
	"os"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr        string
	MongoURI        string
	MongoDatabase   string
	MongoCollection string
	DNSServers      []string
	DNSTimeout      time.Duration
}

func Load() (Config, error) {
	return Config{
		HTTPAddr:        getEnv("HTTP_ADDR", ":8080"),
		MongoURI:        getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDatabase:   getEnv("MONGO_DATABASE", "dns-check-service"),
		MongoCollection: getEnv("MONGO_COLLECTION", "domains"),
		DNSServers:      getEnvList("DNS_SERVERS", "8.8.8.8:53"),
		DNSTimeout:      5 * time.Second,
	}, nil
}

func getEnv(key, defaultValue string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return defaultValue
}

func getEnvList(key, defaultValue string) []string {
	parts := strings.Split(getEnv(key, defaultValue), ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			result = append(result, p)
		}
	}
	if len(result) == 0 {
		return []string{defaultValue}
	}
	return result
}
