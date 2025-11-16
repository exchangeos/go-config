// Package main provides a comprehensive example of using the go-config library,
// demonstrating features like multiple configuration sources, default values,
// key normalization, live reloading, and binding to a struct.
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/exchangeos/go-config/config"
	"github.com/exchangeos/go-config/internal/sources"
	"github.com/exchangeos/go-config/internal/util"
)

// main is the entry point of the application. It sets up configuration management,
// loads configuration from various sources, binds it to a struct, and then
// simulates an application that uses this configuration.
func main() {
	// Define command-line flags to allow runtime configuration of the config file path
	// and environment variable prefix.
	configFile := flag.String("config", "config.yaml", "Path to configuration file")
	envPrefix := flag.String("env-prefix", "APP_", "Environment variables prefix")
	flag.Parse()

	// Initialize a new Config object with several options:
	// - WithKeyNormalizer(util.LowerSnake): Converts all configuration keys to lower_snake_case.
	//   This is useful for standardizing keys from different sources (e.g., camelCase in JSON
	//   and snake_case in YAML).
	// - WithDefaults: Sets default values for configuration keys. These are used if the keys
	//   are not provided by any other source.
	// - WithIgnoreSourceErrors(true): Prevents the application from crashing if a source
	//   (like a .env file) is not found.
	cfg := config.New(
		config.WithKeyNormalizer(util.LowerSnake), // Matches your YAML keys
		config.WithDefaults(map[string]any{
			"server.port":              8080,
			"server.timeout":           "5s",
			"features.retries":         3,
			"database.pool_size":       5,
			"services.payment.enabled": true,
		}),
		config.WithIgnoreSourceErrors(true), // Don't fail if .env file is missing
	)

	// Add configuration sources in a specific order of priority (from lowest to highest):
	// 1. File: Values from the YAML file.
	// 2. Dotenv: Values from a .env file, which can override values from the YAML.
	// 3. Env: Environment variables, which can override values from both the file and .env.
	// 4. Flags: Command-line flags, which have the highest priority and can override everything else.
	cfg.AddSource(sources.File(*configFile))       // File has lowest priority
	cfg.AddSource(sources.Dotenv(".env"))          // .env overrides file
	cfg.AddSource(sources.Env(*envPrefix))         // Env vars override .env
	cfg.AddSource(sources.Flags(flag.CommandLine)) // Flags have highest priority

	// Load the configuration from all the added sources. This merges the values based on the
	// priority defined above.
	if err := cfg.Load(); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Bind the loaded configuration to a struct (AppConfig). The first argument to Bind
	// is a prefix, which is empty here, meaning we bind from the root of the configuration.
	var appConfig AppConfig
	if err := cfg.Bind("", &appConfig); err != nil {
		log.Fatalf("Failed to bind configuration: %v", err)
	}

	// Print a summary of the loaded configuration to the console.
	printConfigSummary(cfg, &appConfig)

	// Start the main application logic, passing the config object and the bound struct.
	startApplication(cfg, &appConfig)
}

// printConfigSummary displays a formatted summary of the application's configuration.
// This is useful for debugging and for understanding the state of the application at startup.
func printConfigSummary(cfg *config.Config, appConfig *AppConfig) {
	fmt.Println("=== Configuration Summary ===")
	fmt.Printf("Loaded %d configuration keys\n", len(cfg.Keys()))
	// fmt.Printf("Configuration sources: %d\n", len(cfg.Stats()["sources"].(int)))

	fmt.Println("\n--- Server Configuration ---")
	fmt.Printf("Host: %s, Port: %d\n", appConfig.Server.Host, appConfig.Server.Port)
	fmt.Printf("Timeout: %v, Max Connections: %d\n", appConfig.Server.Timeout, appConfig.Server.MaxConnections)
	fmt.Printf("Maintenance Mode: %t\n", appConfig.Server.MaintenanceMode)

	fmt.Println("\n--- Features ---")
	fmt.Printf("Debug: %t, Enabled: %t\n", appConfig.Features.Debug, appConfig.Features.Enabled)
	fmt.Printf("Tags: %v, Retries: %d\n", appConfig.Features.Tags, appConfig.Features.Retries)

	fmt.Println("\n--- Database ---")
	fmt.Printf("URL: %s\n", appConfig.Database.URL)
	fmt.Printf("Pool Size: %d, Max Idle: %d\n", appConfig.Database.PoolSize, appConfig.Database.MaxIdleConnections)
	fmt.Printf("Retry Interval: %v\n", appConfig.Database.RetryInterval)

	fmt.Println("\n--- Services ---")
	fmt.Printf("Payment: %t (%s)\n", appConfig.Services.Payment.Enabled, appConfig.Services.Payment.URL)
	fmt.Printf("Shipping: %t (%s)\n", appConfig.Services.Shipping.Enabled, appConfig.Services.Shipping.URL)

	fmt.Println("\n--- Users ---")
	for _, user := range appConfig.Users {
		status := "active"
		if !user.Active {
			status = "inactive"
		}
		fmt.Printf("  %s (ID: %d) - %s\n", user.Name, user.ID, status)
	}

	fmt.Println("\n--- Metadata ---")
	fmt.Printf("Version: %s\n", appConfig.Metadata.Version)
	fmt.Printf("Properties: %v\n", appConfig.Metadata.Properties)
}

// startApplication sets up the application's main logic, including handling for
// configuration changes (hot-reloading).
func startApplication(cfg *config.Config, appConfig *AppConfig) {
	fmt.Println("\n=== Starting Application ===")

	// Register a change handler that will be called whenever the configuration changes.
	// This allows for dynamic reloading of configuration without restarting the application.
	cfg.OnChange(func(c *config.Config) {
		fmt.Println("Configuration changed - reloading...")

		// Create a new AppConfig struct and bind the new configuration to it.
		var newConfig AppConfig
		if err := c.Bind("", &newConfig); err != nil {
			fmt.Printf("Error reloading configuration: %v\n", err)
			return
		}

		// Atomically update the application's configuration.
		*appConfig = newConfig
		fmt.Println("Configuration reloaded successfully")
		printConfigSummary(c, appConfig)
	})

	// Start watching for changes in the configuration sources (e.g., the config file).
	// This runs in a separate goroutine.
	if err := cfg.Watch(); err != nil {
		fmt.Printf("Warning: could not start file watcher: %v\n", err)
	}

	// Begin the main application logic loop.
	runApplicationLogic(cfg, appConfig)
}

// runApplicationLogic simulates a long-running application that periodically
// checks the configuration and acts on it.
func runApplicationLogic(cfg *config.Config, appConfig *AppConfig) {
	// Use a ticker to perform actions every 30 seconds.
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for i := 1; i <= 3; i++ {
		<-ticker.C
		fmt.Printf("\n--- Application Status (Iteration %d) ---\n", i)

		// Example of using a configuration value to enable/disable a feature.
		if appConfig.Server.MaintenanceMode {
			fmt.Println("⚠️  Application is in maintenance mode")
			continue
		}

		// Example of using a feature flag.
		if appConfig.Features.Debug {
			fmt.Printf("🔧 Debug mode enabled - Tags: %v\n", appConfig.Features.Tags)
		}

		// Example of checking if a service is enabled before using it.
		if appConfig.Services.Payment.Enabled {
			fmt.Printf("💳 Payment service: %s\n", appConfig.Services.Payment.URL)
		}

		if appConfig.Services.Shipping.Enabled {
			fmt.Printf("🚚 Shipping service: %s\n", appConfig.Services.Shipping.URL)
		}

		// Example of iterating over a list from the configuration.
		activeUsers := 0
		for _, user := range appConfig.Users {
			if user.Active {
				activeUsers++
			}
		}
		fmt.Printf("👥 Active users: %d/%d\n", activeUsers, len(appConfig.Users))

		// Example of dynamically accessing a configuration value that might not be
		// in the bound struct.
		if maxItems, err := cfg.GetString("metadata.properties.max_items"); err == nil {
			fmt.Printf("📦 Max items from config: %s\n", maxItems)
		}

		fmt.Printf("⏰ Next check in 30 seconds...\n")
	}
}