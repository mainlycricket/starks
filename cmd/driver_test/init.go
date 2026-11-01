package drivertest

import (
	"database/sql"
	"log"

	_ "github.com/mainlycricket/starks/internal/driver"
)

var DB *sql.DB

func init() {
	log.Println("init invoked")

	db, err := sql.Open("starks", "host=localhost,port=5432,user=postgres,password=1456,database=asoiaf")
	if err != nil {
		log.Fatalf("error while opening connection: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("err in ping: %v", err)
	}

	DB = db
}
