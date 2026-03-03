package motor

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/logger"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Presentation/API/httputil"
	usecases "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Trading/Application/UseCases"
)

type MotorHandler struct {
	engine *usecases.PurchaseProgramEngine
	logger logger.Logger
}

func NewMotorHandler(engine *usecases.PurchaseProgramEngine, log logger.Logger) *MotorHandler {
	return &MotorHandler{engine: engine, logger: log}
}

func (h *MotorHandler) ExecutarCompra(c *gin.Context) {
	var req struct {
		DataReferencia string `json:"dataReferencia"`
	}
	_ = c.ShouldBindJSON(&req)

	dataRef := time.Now()
	if req.DataReferencia != "" {
		parsed, err := time.Parse("2006-01-02", req.DataReferencia)
		if err != nil {
			httputil.RespondError(c, h.logger, http.StatusBadRequest, "ExecutarCompra: data inválida", gin.H{"erro": "Data inválida. Use formato YYYY-MM-DD.", "codigo": "DATA_INVALIDA"}, "dataReferencia", req.DataReferencia, "erro", err)
			return
		}
		dataRef = parsed
	}

	resultado, err := h.engine.Executar(dataRef)
	if err != nil {
		httputil.RespondError(c, h.logger, http.StatusInternalServerError, "ExecutarCompra: erro ao executar compra", gin.H{"erro": err.Error()}, "erro", err, "dataRef", dataRef)
		return
	}

	h.logger.Info("ExecutarCompra: compra executada com sucesso", "dataExecucao", resultado.DataExecucao, "totalClientes", resultado.TotalClientes, "totalConsolidado", resultado.TotalConsolidado)

	distResp := make([]gin.H, 0)
	for clienteID, dists := range resultado.Distribuicoes {
		ativos := make([]gin.H, len(dists))
		for i, d := range dists {
			ativos[i] = gin.H{"ticker": d.Ticker, "quantidade": d.Quantidade}
		}
		distResp = append(distResp, gin.H{
			"clienteId": clienteID,
			"ativos":    ativos,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"dataExecucao":     resultado.DataExecucao,
		"totalClientes":    resultado.TotalClientes,
		"totalConsolidado": resultado.TotalConsolidado,
		"distribuicoes":    distResp,
		"mensagem":         resultado.Mensagem,
	})
}
