package main

import (
	"fmt"
	"log"
)

func simpleExample() {
	cm := NewConfigManager()

	if err := cm.LoadAndValidate(); err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	appConfig := cm.GetConfig()

	fmt.Println("Application configured successfully!")
	fmt.Printf("Server: %s:%d\n", appConfig.Server.Host, appConfig.Server.Port)
	fmt.Printf("Database: %s\n", appConfig.Database.URL)
	fmt.Printf("Version: %s\n", appConfig.Metadata.Version)

	// Access individual configuration values
	rawCfg := cm.GetRawConfig()
	if debug, err := rawCfg.GetBool("features.debug"); err == nil {
		fmt.Printf("Debug mode: %t\n", debug)
	}
}
