package main

import (
	"fmt"
	"os"
	//"time"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

// To build with version and build time, use the following command:
// go build -ldflags "-X main.version=1.0.0 -X 'main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)'" -o myapp main.go

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Printf("Version: %s\nBuild Time: %s\n", version, buildTime)
		return
	}

	fmt.Println("Hello, World! Use --version to see build info")
}

func init() {

}
