// Command server runs the deployments HTTP service.
package main

import (
	"go.uber.org/fx"

	"github.com/pyshx/deployments-service/internal/app"
)

func main() {
	// fx builds the graph, runs migrations and seeding, starts the HTTP server,
	// and blocks until an interrupt, then shuts everything down in reverse order.
	fx.New(app.Module).Run()
}
