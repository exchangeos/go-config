package main

import (
	"fmt"
	"net/url"
	"regexp"
	"time"

	"github.com/exchangeos/go-config/config"
	"github.com/exchangeos/go-config/internal/sources"
	"github.com/exchangeos/go-config/internal/util"
)

// Enhanced AppConfig with validation methods
func (c *AppConfig) Validate() error {
	// Validate server configuration
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	if c.Server.Timeout < time.Second {
		return fmt.Errorf("server timeout too short: %v", c.Server.Timeout)
	}

	// Validate database URL
	if _, err := url.Parse(c.Database.URL); err != nil {
		return fmt.Errorf("invalid database URL: %w", err)
	}

	// Validate service URLs
	if c.Services.Payment.Enabled {
		if _, err := url.Parse(c.Services.Payment.URL); err != nil {
			return fmt.Errorf("invalid payment service URL: %w", err)
		}
	}

	if c.Services.Shipping.Enabled {
		if _, err := url.Parse(c.Services.Shipping.URL); err != nil {
			return fmt.Errorf("invalid shipping service URL: %w", err)
		}
	}

	// Validate version format
	versionRegex := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !versionRegex.MatchString(c.Metadata.Version) {
		return fmt.Errorf("invalid version format: %s", c.Metadata.Version)
	}

	return nil
}

// Configuration manager with validation
type ConfigManager struct {
	config    *config.Config
	appConfig *AppConfig
}

func NewConfigManager() *ConfigManager {
	cm := &ConfigManager{}
	cm.setupConfiguration()
	return cm
}

func (cm *ConfigManager) setupConfiguration() {
	cm.config = config.New(
		config.WithKeyNormalizer(util.LowerSnake),
		config.WithDefaults(map[string]any{
			"server.port":    8080,
			"server.timeout": "5s",
		}),
	)

	// Add validator for required fields
	cm.config.AddValidator(func(c *config.Config, data map[string]any) error {
		if data["server_host"] == nil {
			return fmt.Errorf("server.host is required")
		}
		if data["database_url"] == nil {
			return fmt.Errorf("database.url is required")
		}
		return nil
	})

	cm.config.AddSource(sources.File("config.yaml"))
	cm.config.AddSource(sources.Env("APP_"))
}

func (cm *ConfigManager) LoadAndValidate() error {
	if err := cm.config.Load(); err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	cm.appConfig = &AppConfig{}
	if err := cm.config.Bind("", cm.appConfig); err != nil {
		return fmt.Errorf("failed to bind config: %w", err)
	}

	if err := cm.appConfig.Validate(); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	return nil
}

func (cm *ConfigManager) GetConfig() *AppConfig {
	return cm.appConfig
}

func (cm *ConfigManager) GetRawConfig() *config.Config {
	return cm.config
}
