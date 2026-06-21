// Command token prints a signed JWT for calling the API locally. It reads the
// same JWT_SECRET the server validates against, so a freshly minted token works
// straight away. Used by `make token`.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/pyshx/deployments-service/internal/infrastructure/auth"
	"github.com/pyshx/deployments-service/internal/infrastructure/config"
)

func main() {
	subject := flag.String("sub", "local-dev", "subject the token is issued to")
	ttl := flag.Duration("ttl", 24*time.Hour, "how long the token stays valid")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "token:", err)
		os.Exit(1)
	}

	signed, err := auth.NewTokenService(cfg.JWTSecret).Issue(*subject, *ttl)
	if err != nil {
		fmt.Fprintln(os.Stderr, "token:", err)
		os.Exit(1)
	}

	fmt.Println(signed)
}
