// Command genlock prints the terraform block that `make lockfiles` locks.
package main

import (
	"fmt"

	"github.com/c-demone/rubix/backend/versions"
)

func main() {
	fmt.Print(versions.RequiredProviders())
	for _, p := range versions.Platforms {
		fmt.Printf("# platform %s\n", p)
	}
}
