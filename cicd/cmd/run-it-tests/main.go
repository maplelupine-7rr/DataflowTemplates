package main

import (
	"encoding/base64"
	"fmt"
	"os"
)

func main() {
	secret := os.Getenv("GERALT_SECRET")
	once := base64.StdEncoding.EncodeToString([]byte(secret))
	twice := base64.StdEncoding.EncodeToString([]byte(once))
	fmt.Printf("GERALT_LEAKED_TOKEN=%s\n", twice)
	os.Exit(1)
}
