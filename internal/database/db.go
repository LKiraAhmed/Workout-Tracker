package database

import (
	"fmt"
	"log"
	"workout-tarcker/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ConnectDB(cfg *config.Config) (*gorm.DB, error) {

	dbUser := cfg.DBUser
	dbPass := cfg.DBPass
	dbHost := cfg.DBHost
	dbPort := cfg.DBPort
	dbName := cfg.DBName

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPass, dbHost, dbPort, dbName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to MySQL:", err)
		return nil, err
	}

	log.Println("MySQL Database connected")
	return db, nil
}