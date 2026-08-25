// Package config 负责从环境变量加载服务配置。
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config 服务配置。
type Config struct {
	Addr            string
	MaxPageSize     int
	AuthToken       string
	RateLimitPerSec int
}

// Load 从环境变量加载配置。
func Load() *Config {
	cfg := &Config{
		Addr:            ":" + getenv("PORT", "8080"),
		MaxPageSize:     getenvInt("MAX_PAGE_SIZE", 100),
		AuthToken:       getenv("AUTH_TOKEN", "dev-secret-token"),
		RateLimitPerSec: getenvInt("RATE_LIMIT_PER_SEC", 100),
	}
	if v := os.Getenv("ADDR"); v != "" {
		cfg.Addr = v
	}
	return cfg
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

// String 输出配置摘要。
func (c *Config) String() string {
	return fmt.Sprintf("addr=%s max_page_size=%d rate_limit_per_sec=%d", c.Addr, c.MaxPageSize, c.RateLimitPerSec)
}
