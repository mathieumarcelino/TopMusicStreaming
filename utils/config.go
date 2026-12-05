package utils

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Config struct {
	Env     string
	Port    int
	AppName string
}

func LoadConfig() Config {
	dir, _ := os.Getwd()
	// .env facultatif : sans lui, les variables d'environnement suffisent
	if err := godotenv.Load(filepath.Join(dir, ".env")); err != nil {
		Logger.Info("no .env file, using environment variables")
	}

	conf := Config{}

	conf.AppName = "TopMusicStreaming API"
	conf.Port = 9990
	conf.Env = PROD

	if os.Getenv("ENV") != EMPTY {
		conf.Env = os.Getenv("ENV")
	}

	return conf
}
