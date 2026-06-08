package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var DB *sql.DB

func getenvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func getenv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func ConnectDB() *sql.DB {

	// .env optional: production bisa memakai environment variable dari systemd/docker.
	_ = godotenv.Load()

	host := getenv("DB_HOST", getenv("HOST_DATABASE", "127.0.0.1"))
	user := getenv("DB_USER", getenv("USERNAME_DATABASE", "root"))
	pass := getenv("DB_PASSWORD", os.Getenv("PASSWORD_DATABASE"))
	name := getenv("DB_NAME", getenv("NAME_DATABASE", "manajemen_message"))
	port := getenv("DB_PORT", getenv("PORT_DATABASE", "3306"))

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4,utf8&loc=Local&timeout=5s&readTimeout=15s&writeTimeout=15s",
		user,
		pass,
		host,
		port,
		name,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}

	db.SetMaxOpenConns(getenvInt("DB_MAX_OPEN_CONNS", 25))
	db.SetMaxIdleConns(getenvInt("DB_MAX_IDLE_CONNS", 10))
	db.SetConnMaxLifetime(time.Duration(getenvInt("DB_CONN_MAX_LIFETIME_MIN", 30)) * time.Minute)
	db.SetConnMaxIdleTime(time.Duration(getenvInt("DB_CONN_MAX_IDLE_MIN", 10)) * time.Minute)

	err = db.Ping()
	if err != nil {
		log.Fatal("Database not reachable:", err)
	}

	DB = db

	log.Println("Database connected successfully")
	return db
}
