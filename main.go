package main

import (
	"context"
	"fmt"
	"os"
	"vtb/db"
	"vtb/pkg/utils"

	"github.com/joho/godotenv"
)

func main() {
	envFilel, err := godotenv.Read(".env")
	if err != nil {
		panic("env not found")
	}

	url := envFilel["url"]

	conn, err := db.NewPostgresConn(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	arr, _ := utils.GetTableColumns(conn, "users")
	fmt.Println(arr)
}
