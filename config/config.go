package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var configration *Config

type DBConfig struct {
	Host          string
	Port          int
	Name          string
	User          string
	Password      string
	EnableSSLMODE bool
}

type Config struct {
	Version      string
	ServiceName  string
	HttpPort     int
	JwtSecertKey string
	DB           *DBConfig
}

func loadConfig() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("[Config] .env file not found; using environment variables")
	}
	// 1. Load Application Service Configurations
	version := os.Getenv("VERSION")
	if version == "" {
		fmt.Println("[Config.loadConfig] VERSION is Required")
		os.Exit(1)
	}

	service := os.Getenv("SERVICE_NAME")
	if service == "" {
		fmt.Println("[Config.loadConfig] SERVICE_NAME is Required")
		os.Exit(1)
	}

	httpPortstr := os.Getenv("HTTP_PORT")
	if httpPortstr == "" {
		fmt.Println("[Config.loadConfig] HTTP_PORT is Required")
		os.Exit(1)
	}

	port, err := strconv.Atoi(httpPortstr)
	if err != nil {
		fmt.Printf("[Config.loadConfig] HTTP_PORT must be a valid number, got error: %v\n", err)
		os.Exit(1)
	}

	jwtSecertKey := os.Getenv("JWT_SECERT_KEY")
	if jwtSecertKey == "" {
		fmt.Println("[Config.loadConfig] JWT_SECERT_KEY is required")
		os.Exit(1)
	}

	// 2. Load Database Configurations
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		fmt.Println("[Config.loadConfig] DB_HOST is required")
		os.Exit(1)
	}

	dbPortStr := os.Getenv("DB_PORT")
	if dbPortStr == "" {
		fmt.Println("[Config.loadConfig] DB_PORT is required")
		os.Exit(1)
	}

	dbPort, err := strconv.Atoi(dbPortStr)
	if err != nil {
		fmt.Printf("[Config.loadConfig] DB_PORT must be a valid number, got error: %v\n", err)
		os.Exit(1)
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		fmt.Println("[Config.loadConfig] DB_NAME is required")
		os.Exit(1)
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		fmt.Println("[Config.loadConfig] DB_USER is required")
		os.Exit(1)
	}

	dbPassword := os.Getenv("DB_PASSWORD")
	dbSSLStr := os.Getenv("DB_ENABLE_SSL")
	dbSSL, _ := strconv.ParseBool(dbSSLStr)

	dbConfig := DBConfig{
		Host:          dbHost,
		Port:          int(dbPort),
		Name:          dbName,
		User:          dbUser,
		Password:      dbPassword,
		EnableSSLMODE: dbSSL,
	}

	// 3. Assign to Global Configuration Object
	configration = &Config{
		Version:      version,
		ServiceName:  service,
		HttpPort:     port,
		JwtSecertKey: jwtSecertKey,
		DB:           &dbConfig,
	}
}

func GetConfig() *Config {
	if configration == nil {
		loadConfig()
	}
	return configration
}
