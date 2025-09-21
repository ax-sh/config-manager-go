package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
)

func getStyledLogger() *log.Logger {
	// Override the default error level style.
	styles := log.DefaultStyles()
	styles.Levels[log.ErrorLevel] = lipgloss.NewStyle().
		SetString("ERROR!!").
		Padding(0, 1, 0, 1).
		Background(lipgloss.Color("204")).
		Foreground(lipgloss.Color("0"))
	// Add a custom style for key `err`
	styles.Keys["info"] = lipgloss.NewStyle().Foreground(lipgloss.Color("204"))
	styles.Values["info"] = lipgloss.NewStyle().Bold(true)
	logger := log.NewWithOptions(os.Stderr, log.Options{
		Prefix: "on 🍪 ",
	})
	logger.SetStyles(styles)
	return logger
}

type FileManager struct {
	fs     afero.Fs
	path   string
	logger *log.Logger
}

// NewFileManager creates a new file manager
func NewFileManager(fs afero.Fs, path string) *FileManager {
	return &FileManager{
		fs:     fs,
		path:   path,
		logger: getStyledLogger(),
	}
}

func (f *FileManager) EnsureConfigExists() error {
	logger := getStyledLogger()
	logger.Info("Checking if config file exists")
	exists, err := afero.Exists(f.fs, f.path)
	if err != nil {
		return fmt.Errorf("error checking if config exists: %w", err)
	}

	if exists {
		logger.Debug("Config file already exists, skipping creation")
		return nil
	}

	return f.createConfigFile()
}

// createConfigFile creates the config file with default values
func (f *FileManager) createConfigFile() error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(f.path)
	f.logger.Info("Creating config file", "dir", dir)
	if err := f.fs.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("error creating config directory: %w", err)
	}

	//// Create empty file - viper will handle writing the defaults
	//file, err := f.fs.Create(f.path)
	//if err != nil {
	//	return fmt.Errorf("error creating config file: %w", err)
	//}
	//defer file.Close()

	f.logger.Info("Created config file", "path", f.path)
	return nil
}

type ConfigReader struct {
	viper  *viper.Viper
	path   string
	logger *log.Logger
}

// NewConfigReader creates a new config reader
func NewConfigReader(v *viper.Viper, envPrefix, path string, fs afero.Fs) *ConfigReader {
	v.SetFs(fs)
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	v.SetEnvPrefix(envPrefix)
	v.AutomaticEnv()

	return &ConfigReader{
		viper:  v,
		path:   path,
		logger: getStyledLogger(),
	}
}

func (c *ConfigReader) ReadConfig() (*Config, error) {
	if err := c.viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	var cfg Config
	if err := c.viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &cfg, nil
}

// WriteDefaults writes default configuration values to the file
func (c *ConfigReader) WriteDefaults() error {

	defaultConfig := DefaultConfig()

	// Marshal to map for viper
	configMap := make(map[string]interface{})
	if err := mapstructure.Decode(defaultConfig, &configMap); err != nil {
		return fmt.Errorf("error converting default config to map: %w", err)
	}

	if err := c.viper.MergeConfigMap(configMap); err != nil {
		return fmt.Errorf("error merging config: %w", err)
	}

	if err := c.viper.WriteConfig(); err != nil {
		return fmt.Errorf("error writing default config: %w", err)
	}

	c.logger.Info("Wrote default configuration", "path", c.path)
	return nil
}

// UpdateValue updates a specific configuration value
func (c *ConfigReader) UpdateValue(key string, value interface{}) error {
	logger := getStyledLogger()
	// Read existing config first
	if err := c.viper.ReadInConfig(); err != nil {
		// If config doesn't exist, we'll create it with this value
		logger.Debug("Config file not found, will create with new value")
	}

	c.viper.Set(key, value)

	if err := c.viper.WriteConfig(); err != nil {
		return fmt.Errorf("error writing config: %w", err)
	}
	// Force viper to re-read the config to sync internal state with file
	//if err := c.viper.ReadInConfig(); err != nil {
	//	return fmt.Errorf("error re-reading config after update: %w", err)
	//}

	return nil
}

// Manager handles configuration loading and management
type Manager struct {
	configPath   string
	appName      string
	fileManager  *FileManager
	configReader *ConfigReader
	logger       *log.Logger
}

// GetConfigPath returns the path to the config file
func (m *Manager) GetConfigPath() string {
	return m.configPath
}

func (m *Manager) UpdateConfigValue(key string, value interface{}) error {
	return m.configReader.UpdateValue(key, value)
}

// Initialize sets up the configuration
func (m *Manager) Initialize() error {

	if err := m.ensureConfigExists(); err != nil {
		return fmt.Errorf("failed to ensure config exists: %w", err)
	}

	if err := m.writeDefaultsIfNeeded(); err != nil {
		return fmt.Errorf("failed to write defaults: %w", err)
	}

	return nil
}

// writeDefaultsIfNeeded writes default values if the config is empty
func (m *Manager) writeDefaultsIfNeeded() error {
	//Try to read config first
	_, err := m.configReader.ReadConfig()

	if err != nil {
		// If we can't read it, write defaults
		m.logger.Info("Writing default configuration")
		return m.configReader.WriteDefaults()
	}
	return nil
}

// ensureConfigExists makes sure the config file exists
func (m *Manager) ensureConfigExists() error {
	return m.fileManager.EnsureConfigExists()
}

func (m *Manager) GetConfig() (*Config, error) {
	return m.configReader.ReadConfig()
}

func NewManager(opts Options) (*Manager, error) {
	return NewManagerBuilder(opts.AppName).
		WithFilesystem(opts.Filesystem).
		WithConfigPath(opts.ConfigPath).
		WithViper(opts.Viper).
		WithDefaultConfig(opts.DefaultConfigYAML).
		Build()
}
