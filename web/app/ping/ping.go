package ping

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler for our pong page.
func Handler(ctx *gin.Context) {
	ctx.String(http.StatusOK, "pong\n")
}
