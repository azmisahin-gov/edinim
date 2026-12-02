// Komut: edinim. Giriş noktası yalnız CLI'yi çağırır.
package main

import (
	"os"

	"github.com/azmisahin-gov/edinim/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
