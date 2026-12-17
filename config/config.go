package config
import (
	"log"
	"os"
	"github.com/joho/godotenv"
)
type Config struct {
	Port      string
	DBHost    string
	DBUser    string
	DBPass    string
	DBName    string
	DBPort    string
	JWTSecret string
}
func LoadConfig() (*Config, error) {
	err := godotenv.Load()
	
	if err != nil {
		log.Println("No .env file found")
	}
	cfg := &Config{
		Port:      os.Getenv("PORT"),
		DBHost:    os.Getenv("DB_HOST"),
		DBUser:    os.Getenv("DB_USER"),
		DBPass:    os.Getenv("DB_PASS"),
		DBName:	os.Getenv("DB_NAME"),
		DBPort:	os.Getenv("DB_PORT"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}
	return cfg, nil

}
func getEnv(key, defaultValue string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue
	}
	return value
}
