package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/afero"
	"github.com/spf13/viper"
)

// Options configure the config manager
type Options struct {
	Filesystem        afero.Fs     // Filesystem to use (defaults to OS filesystem)
	AppName           string       // App name used for default config file name (required)
	ConfigPath        string       // optional, defaults to $HOME/{appname}/config.yml
	Viper             *viper.Viper // Custom viper instance (optional, creates new one if nil)
	DefaultConfigYAML *Config      // Default configuration as YAML string
}

type ManagerBuilder struct {
	appName           string
	fs                afero.Fs
	configPath        string
	envPrefix         string
	viper             *viper.Viper
	defaultConfigYAML *Config
}

// WithFilesystem sets a custom filesystem
func (b *ManagerBuilder) WithFilesystem(fs afero.Fs) *ManagerBuilder {
	b.fs = fs
	return b
}

// WithConfigPath sets a custom config path
func (b *ManagerBuilder) WithConfigPath(path string) *ManagerBuilder {
	b.configPath = path
	return b
}

// WithViper sets a custom viper instance
func (b *ManagerBuilder) WithViper(v *viper.Viper) *ManagerBuilder {
	b.viper = v
	return b
}

// WithDefaultConfig sets default configuration
func (b *ManagerBuilder) WithDefaultConfig(cfg *Config) *ManagerBuilder {
	b.defaultConfigYAML = cfg
	return b
}

func (b *ManagerBuilder) Build() (*Manager, error) {
	if b.fs == nil {
		b.fs = afero.NewOsFs()
	}
	if b.configPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("error getting home directory: %w", err)
		}
		b.configPath = filepath.Join(home, b.appName, "config.yml")
	}
	if b.viper == nil {
		b.viper = viper.New()
	}
	if b.defaultConfigYAML == nil {
		b.defaultConfigYAML = DefaultConfig()
	}

	return &Manager{
		fileManager:  NewFileManager(b.fs, b.configPath),
		configReader: NewConfigReader(b.viper, b.envPrefix, b.configPath, b.fs),
		configPath:   b.configPath,
		appName:      b.appName,
		logger:       getStyledLogger(),
	}, nil
}

// NewManagerBuilder creates a new manager builder
func NewManagerBuilder(appName string) *ManagerBuilder {
	if appName == "" {
		panic("app name is required") // This is acceptable for builder pattern
	}

	return &ManagerBuilder{
		appName: appName,
	}
}
