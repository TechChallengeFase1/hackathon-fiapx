// Command api-service cuida de autenticação, upload, status e download.
package main

import (
	"github.com/TechChallengeFase1/hackathon-fiapx/internal/platform/app"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/infra"
)

func main() {
	app.Serve("api-service", infra.Build)
}
