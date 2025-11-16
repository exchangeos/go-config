// config_structs.go
package main

import (
	"time"
)

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Host            string        `config:"host"`
	Port            int           `config:"port"`
	Timeout         time.Duration `config:"timeout"`
	MaxConnections  int           `config:"max_connections"`
	MaintenanceMode bool          `config:"maintenance_mode"`
}

// FeaturesConfig holds feature flags and settings
type FeaturesConfig struct {
	Debug   bool     `config:"debug"`
	Tags    []string `config:"tags"`
	Enabled bool     `config:"enabled"`
	Retries int      `config:"retries"`
}

// MetadataConfig holds application metadata
type MetadataConfig struct {
	A          string            `config:"a"`
	B          string            `config:"b"`
	Version    string            `config:"version"`
	Properties map[string]string `config:"properties"`
}

// DatabaseConfig holds database connection settings
type DatabaseConfig struct {
	URL                string        `config:"url"`
	PoolSize           int           `config:"pool_size"`
	MaxIdleConnections int           `config:"max_idle_connections"`
	RetryInterval      time.Duration `config:"retry_interval"`
}

// ServiceConfig holds individual service configuration
type ServiceConfig struct {
	Enabled bool   `config:"enabled"`
	URL     string `config:"url"`
}

// ServicesConfig holds all services configuration
type ServicesConfig struct {
	Payment  ServiceConfig `config:"payment"`
	Shipping ServiceConfig `config:"shipping"`
}

// User represents a user in the system
type User struct {
	ID     int    `config:"id"`
	Name   string `config:"name"`
	Active bool   `config:"active"`
}

// AppConfig is the main configuration struct
type AppConfig struct {
	Server   ServerConfig   `config:"server"`
	Features FeaturesConfig `config:"features"`
	Metadata MetadataConfig `config:"metadata"`
	Database DatabaseConfig `config:"database"`
	Services ServicesConfig `config:"services"`
	Users    []User         `config:"users"`
}
