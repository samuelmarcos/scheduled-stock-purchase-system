package admin

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/logger"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/domain/models"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Presentation/API/httputil"
	"gorm.io/gorm"
)

type CestaRequest struct {
	Nome  string         `json:"nome" binding:"required"`
	Itens []ItemCestaReq `json:"itens" binding:"required"`
}

type ItemCestaReq struct {
	Ticker     string  `json:"ticker" binding:"required"`
	Percentual float64 `json:"percentual" binding:"required"`
}

type AdminHandler struct {
	db     *gorm.DB
	logger logger.Logger
}

func NewAdminHandler(db *gorm.DB, log logger.Logger) *AdminHandler {
	return &AdminHandler{db: db, logger: log}
}

func (h *AdminHandler) CadastrarCesta(c *gin.Context) {
	var req CestaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httputil.RespondError(c, h.logger, http.StatusBadRequest, "CadastrarCesta: dados inválidos", gin.H{"erro": "Dados inválidos", "codigo": "DADOS_INVALIDOS"}, "erro", err)
		return
	}

	if len(req.Itens) != 5 {
		httputil.RespondError(c, h.logger, http.StatusBadRequest, "CadastrarCesta: quantidade de ativos inválida", gin.H{
			"erro":   fmt.Sprintf("A cesta deve conter exatamente 5 ativos. Quantidade informada: %d.", len(req.Itens)),
			"codigo": "QUANTIDADE_ATIVOS_INVALIDA",
		}, "quantidade", len(req.Itens))
		return
	}

	soma := 0.0
	for _, i := range req.Itens {
		if i.Percentual <= 0 {
			httputil.RespondError(c, h.logger, http.StatusBadRequest, "CadastrarCesta: percentual inválido", gin.H{
				"erro":   fmt.Sprintf("Cada percentual deve ser maior que 0%%. Ticker %s: %.2f%%.", i.Ticker, i.Percentual),
				"codigo": "PERCENTUAL_INVALIDO",
			}, "ticker", i.Ticker, "percentual", i.Percentual)
			return
		}
		soma += i.Percentual
	}
	if soma < 99.99 || soma > 100.01 {
		httputil.RespondError(c, h.logger, http.StatusBadRequest, "CadastrarCesta: soma dos percentuais inválida", gin.H{
			"erro":   fmt.Sprintf("A soma dos percentuais deve ser exatamente 100%%. Soma atual: %.0f%%.", soma),
			"codigo": "PERCENTUAIS_INVALIDOS",
		}, "soma", soma)
		return
	}

	agora := time.Now()

	if err := h.db.Transaction(func(tx *gorm.DB) error {
		var ativa models.CestaRecomendacao
		if err := tx.Where("ativa = ?", true).First(&ativa).Error; err == nil {
			ativa.Ativa = false
			ativa.DataDesativacao = &agora
			tx.Save(&ativa)
		}

		cesta := models.CestaRecomendacao{
			Nome:        req.Nome,
			Ativa:       true,
			DataCriacao: agora,
		}
		if err := tx.Create(&cesta).Error; err != nil {
			return err
		}

		for _, i := range req.Itens {
			item := models.ItemCesta{
				CestaID:    cesta.ID,
				Ticker:     i.Ticker,
				Percentual: i.Percentual,
			}
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
			cesta.Itens = append(cesta.Itens, item)
		}

		return nil
	}); err != nil {
		httputil.RespondError(c, h.logger, http.StatusInternalServerError, "CadastrarCesta: erro ao salvar cesta", gin.H{"erro": err.Error()}, "erro", err)
		return
	}

	var cesta models.CestaRecomendacao
	h.db.Where("ativa = ?", true).Preload("Itens").First(&cesta)

	h.logger.Info("CadastrarCesta: cesta cadastrada com sucesso", "cestaId", cesta.ID, "nome", cesta.Nome)

	rebalanceamentoDisparado := false
	var ativaAnterior models.CestaRecomendacao
	if err := h.db.Where("ativa = ?", false).Order("data_desativacao DESC").First(&ativaAnterior).Error; err == nil {
		rebalanceamentoDisparado = true
	}

	resp := gin.H{
		"cestaId":                  cesta.ID,
		"nome":                     cesta.Nome,
		"ativa":                    cesta.Ativa,
		"dataCriacao":              cesta.DataCriacao,
		"itens":                    toItensResponse(cesta.Itens),
		"rebalanceamentoDisparado": rebalanceamentoDisparado,
		"mensagem":                 "Cesta cadastrada com sucesso.",
	}
	if rebalanceamentoDisparado && ativaAnterior.ID > 0 {
		resp["cestaAnteriorDesativada"] = gin.H{
			"cestaId":         ativaAnterior.ID,
			"nome":            ativaAnterior.Nome,
			"dataDesativacao": ativaAnterior.DataDesativacao,
		}
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *AdminHandler) CestaAtual(c *gin.Context) {
	var cesta models.CestaRecomendacao
	if err := h.db.Where("ativa = ?", true).Preload("Itens").First(&cesta).Error; err != nil {
		httputil.RespondError(c, h.logger, http.StatusNotFound, "CestaAtual: nenhuma cesta ativa encontrada", gin.H{"erro": "Nenhuma cesta ativa encontrada.", "codigo": "CESTA_NAO_ENCONTRADA"})
		return
	}

	h.logger.Info("CestaAtual: consulta realizada", "cestaId", cesta.ID)
	resp := gin.H{
		"cestaId":     cesta.ID,
		"nome":        cesta.Nome,
		"ativa":       cesta.Ativa,
		"dataCriacao": cesta.DataCriacao,
		"itens":       toItensResponse(cesta.Itens),
	}
	c.JSON(http.StatusOK, resp)
}

func (h *AdminHandler) HistoricoCestas(c *gin.Context) {
	var cestas []models.CestaRecomendacao
	h.db.Preload("Itens").Order("data_criacao DESC").Find(&cestas)

	h.logger.Info("HistoricoCestas: consulta realizada", "total", len(cestas))
	itens := make([]gin.H, len(cestas))
	for i, c := range cestas {
		itens[i] = gin.H{
			"cestaId":         c.ID,
			"nome":           c.Nome,
			"ativa":          c.Ativa,
			"dataCriacao":    c.DataCriacao,
			"dataDesativacao": c.DataDesativacao,
			"itens":          toItensResponse(c.Itens),
		}
	}
	c.JSON(http.StatusOK, gin.H{"cestas": itens})
}

func toItensResponse(itens []models.ItemCesta) []gin.H {
	out := make([]gin.H, len(itens))
	for i, it := range itens {
		out[i] = gin.H{"ticker": it.Ticker, "percentual": it.Percentual}
	}
	return out
}

