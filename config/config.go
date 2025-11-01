package config

import (
	"fmt"

	"github.com/spf13/viper"
)

var Cfig = viper.New()

func init() {
	Cfig.SetConfigFile(".env")
	Cfig.WatchConfig()

	if err := Cfig.ReadInConfig(); err != nil {
		fmt.Println(err)
	}
}
