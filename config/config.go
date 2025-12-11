package config

import "github.com/spf13/viper"

type App struct {
	AppPort string `json:"app_port"`
	AppEnv  string `json:"app_env"`

	JwtSecretKey string `json:"jwt_secret_key"`
	JwtIssuer    string `json:"jwt_issuer"`
}

type PsqlDB struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Name     string `json:"name"`
	User     string `json:"user"`
	Password string `json:"password"`
	MaxIdle  int    `json:"max_idle"`
	MaxOpen  int    `json:"max_open"`
}

type Supabase struct {
	StorageURL    string `json:"storage_url"`
	StorageKey    string `json:"storage_key"`
	StorageBucket string `json:"storage_bucket"`
}

type GeminiAI struct {
	GeminiAPIKey string `json:"gemini_api_key"`
}

type Config struct {
	App      App
	Psql     PsqlDB
	Supabase Supabase
	GeminiAI GeminiAI
}

func NewConfig() *Config {

	return &Config{
		App: App{
			AppEnv:       viper.GetString("APP_ENV"),
			AppPort:      viper.GetString("APP_PORT"),
			JwtSecretKey: viper.GetString("JWT_SECRET_KEY"),
			JwtIssuer:    viper.GetString("JWT_ISSUER"),
		},

		Psql: PsqlDB{
			Host:     viper.GetString("DATABASE_HOST"),
			Port:     viper.GetString("DATABASE_PORT"),
			Name:     viper.GetString("DATABASE_NAME"),
			User:     viper.GetString("DATABASE_USER"),
			Password: viper.GetString("DATABASE_PASSWORD"),
			MaxIdle:  viper.GetInt("DATABASE_MAX_IDLE_CONNECTION"),
			MaxOpen:  viper.GetInt("DATABASE_MAX_OPEN_CONNECTION"),
		},

		Supabase: Supabase{
			StorageURL:    viper.GetString("SUPABASE_STORAGE_URL"),
			StorageKey:    viper.GetString("SUPABASE_STORAGE_KEY"),
			StorageBucket: viper.GetString("SUPABASE_STORAGE_BUCKET"),
		},

		GeminiAI: GeminiAI{
			GeminiAPIKey: viper.GetString("GEMINI_API_KEY"),
		},
	}
}
