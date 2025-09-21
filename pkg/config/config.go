package config

import (
	"fmt"
	"sync"
)

func DefaultConfig() *Config {
	return &Config{
		SpaceID: "",
		Token:   "",
	}
}

// Config represents the application configuration
type Config struct {
	Token   string `mapstructure:"token" yaml:"token"`
	SpaceID string `mapstructure:"space_id" yaml:"space_id"`
}

// Global instance with thread safety
var (
	globalManager *Manager
	globalConfig  *Config
	mu            sync.RWMutex
	once          sync.Once
)

// Initialize sets up the global config manager (call this once in main)
func Initialize(opts Options) error {
	var err error
	once.Do(func() {
		globalManager, err = NewManager(opts)
		if err != nil {
			return
		}
		err = globalManager.Initialize()
		if err != nil {
			return
		}
		// Load initial config
		err = reloadGlobalConfig()
	})
	return err
}

// GetManager returns the global config manager instance
func GetManager() *Manager {
	if globalManager == nil {
		panic("config not initialized - call config.Initialize() first")
	}
	return globalManager
}

// Get returns the cached configuration (thread-safe)
func Get() *Config {
	mu.RLock()
	defer mu.RUnlock()

	if globalConfig == nil {
		// This should not happen if properly initialized, but handle gracefully
		if err := reloadGlobalConfig(); err != nil {
			panic(fmt.Sprintf("failed to load config: %v", err))
		}
	}
	return globalConfig
}

// Update updates a config value and reloads the cache (thread-safe)
func Update(key string, value interface{}) error {
	mu.Lock()
	defer mu.Unlock()

	if err := globalManager.UpdateConfigValue(key, value); err != nil {
		return fmt.Errorf("failed to update config value %s: %w", key, err)
	}
	return reloadGlobalConfig()
}

// Reload forces a reload of the configuration from disk (thread-safe)
func Reload() error {
	mu.Lock()
	defer mu.Unlock()
	return reloadGlobalConfig()
}

// reloadGlobalConfig reloads config (must be called with mu.Lock())
func reloadGlobalConfig() error {
	var err error
	globalConfig, err = globalManager.GetConfig()
	return err
}

// GetConfigPath returns the path to the config file
func GetConfigPath() string {
	return GetManager().GetConfigPath()
}

// IsInitialized checks if config has been initialized
func IsInitialized() bool {
	mu.RLock()
	defer mu.RUnlock()
	return globalManager != nil
}
