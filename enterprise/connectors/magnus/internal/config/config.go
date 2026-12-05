// Package config, Magnus'un ortam değişkeni tabanlı yapılandırmasını sağlar.
package config

import "os"

// Config, Magnus çalışma zamanı ayarları.
type Config struct {
	// MySQL dinleme adresi (ör. ":33061").
	ListenMySQL string
	// MVP: statik hedef MySQL (host:port). Boşsa MySQL dinleyici başlamaz.
	// Faz 3+ : hedef, bağlantı başına JumpServer core'dan çözülecek.
	UpstreamMySQL string
	// Core (component register + oturum yetkisi) — Faz 3+.
	CoreHost       string
	BootstrapToken string
}

// FromEnv, ortam değişkenlerinden Config üretir (güvenli varsayılanlarla).
func FromEnv() Config {
	return Config{
		ListenMySQL:    env("MAGNUS_LISTEN_MYSQL", ":33061"),
		UpstreamMySQL:  env("MAGNUS_UPSTREAM_MYSQL", ""),
		CoreHost:       env("CORE_HOST", "http://core:8080"),
		BootstrapToken: env("BOOTSTRAP_TOKEN", ""),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
