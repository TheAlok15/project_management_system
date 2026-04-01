package configuration

import (
	"log"

	"github.com/spf13/viper"
)


type Configuration struct {

	DBURL string `mapstructure:"DB_URL"`
	Port  string `mapstructure:"PORT"`
	JWTSECRETKEY  string `mapstructure:"JWT_SECRET_KEY"`
}


func Loaded() *Configuration{

	viper.SetConfigFile(".env")
	viper.AutomaticEnv()
	viper.SetDefault("PORT", "3000")

	if err := viper.ReadInConfig(); err != nil {
		log.Println(".env file is notthere", err)
	}

	var cfg Configuration
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Println("Error when deccoding into struct", err)
	}

	if cfg.DBURL == "" || cfg.JWTSECRETKEY == ""{
		log.Fatal("either jwt or db url is missing")
	}

	return &cfg

}