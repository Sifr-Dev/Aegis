// Aegis prototype entry point (the clean-architecture API).
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("Aegis 0.1.0-proto")
		return
	}
	fmt.Println("Aegis: prototype ready")
}
