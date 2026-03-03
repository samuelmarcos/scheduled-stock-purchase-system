package httputil

import (
	"github.com/gin-gonic/gin"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/logger"
)

// RespondError loga o erro e envia a resposta JSON de erro, evitando duplicação de código
func RespondError(c *gin.Context, log logger.Logger, status int, logMsg string, body gin.H, logFields ...interface{}) {
	log.Error(logMsg, logFields...)
	c.JSON(status, body)
}
