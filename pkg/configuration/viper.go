package configuration

import (
	"strings"

	"github.com/spf13/viper"
)

type viperConfiguration struct {
	v *viper.Viper
}

func NewViperConfiguration(envFilePath string) (Configuration, error) {

	v := viper.New()

	v.AutomaticEnv()

	if strings.TrimSpace(envFilePath) != "" {
		v.SetConfigFile(envFilePath)
		v.SetConfigType("env")
		if err := v.ReadInConfig(); err != nil {
			return nil, err
		}
	}

	return &viperConfiguration{v}, nil
}

func (conf *viperConfiguration) Get(key string) any {
	return conf.v.Get(key)
}

func (conf *viperConfiguration) GetInt(key string) int {
	return conf.v.GetInt(key)
}

func (conf *viperConfiguration) GetString(key string) string {
	return conf.v.GetString(key)
}
