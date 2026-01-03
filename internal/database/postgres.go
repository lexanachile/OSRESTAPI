package database

import (
	"fmt"
	"log"
	"time"

	"OSRESTAPI/internal/config"
	"OSRESTAPI/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var TaskPostgresDB *gorm.DB

func InitPostgres() {
	host := config.GetEnv("DB_HOST", "localhost")
	pass := config.GetEnv("POSTGRES_PASSWORD", "1111")
	dsn := fmt.Sprintf("host=%s user=postgres password=%s dbname=postgres port=5432 sslmode=disable", host, pass)

	var err error
	for i := 0; i < config.DBConnectRetryCount; i++ {
		TaskPostgresDB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			log.Println("Connected to Postgres (TaskPostgresDB)")
			if err := TaskPostgresDB.AutoMigrate(&models.Task{}); err != nil {
				log.Fatalf("Migration failed: %v", err)
			}
			return
		}
		log.Printf("Failed to connect to DB, retrying... Error: %v", err)
		time.Sleep(config.DBConnectRetrySleep)
	}
	log.Fatal("Could not connect to Postgres after retries")
}
