package config

import (
	"fmt"
	"testing"

	"github.com/charmbracelet/log"
	"github.com/k0kubun/pp/v3"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestConfigBaseBuild(t *testing.T) {
	manager, err := NewManagerBuilder("test_config_manager").Build()
	require.Nil(t, err)
	require.NotEmpty(t, manager)
	pp.Print(manager.GetConfigPath())
}

func TestConfigMemFsDefault(t *testing.T) {
	manager, err := NewManagerBuilder("test_config_manager").
		WithFilesystem(afero.NewMemMapFs()).
		WithViper(viper.New()).
		//WithConfigPath("./confa.yml").
		Build()
	require.Nil(t, err)
	err = manager.Initialize()
	if err != nil {
		log.Error("failed to initialize config manager: ", err)
	}
	config, err := manager.GetConfig()

	require.Equal(t, DefaultConfig(), config)

}

func TestConfigMemFs(t *testing.T) {
	manager, err := NewManagerBuilder("test_config_manager").
		//WithFilesystem(afero.NewMemMapFs()).
		WithViper(viper.New()).
		WithConfigPath("./confa.yml").
		Build()
	require.Nil(t, err)
	err = manager.Initialize()
	if err != nil {
		log.Error("failed to initialize config manager: ", err)
	}
	config, err := manager.GetConfig()

	err = manager.configReader.UpdateValue("token", "tested_token")
	err = manager.UpdateConfigValue("space_id", "tested_id")
	if err != nil {
		pp.Print(22222, err)
	}
	config, err = manager.GetConfig()
	fmt.Println("got config", pp.Sprint(config), manager.configPath)
}
