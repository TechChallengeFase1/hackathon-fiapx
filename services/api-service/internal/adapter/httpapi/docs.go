package httpapi

import (
	_ "embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files/v2"
)

//go:embed openapi.yaml
var openAPI []byte

const swaggerInit = `window.onload = () => {
  window.ui = SwaggerUIBundle({ url: "/openapi.yaml", dom_id: "#swagger-ui" });
};`

// registerDocs publica o contrato em /openapi.yaml e o Swagger UI em /docs/.
func registerDocs(router *gin.Engine) {
	assets := http.StripPrefix("/docs/", http.FileServerFS(fs.FS(swaggerfiles.FS)))

	router.GET("/openapi.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml; charset=utf-8", openAPI)
	})
	router.GET("/docs/*file", func(c *gin.Context) {
		if c.Param("file") == "/swagger-initializer.js" {
			c.Data(http.StatusOK, "application/javascript", []byte(swaggerInit))
			return
		}
		assets.ServeHTTP(c.Writer, c.Request)
	})
}
