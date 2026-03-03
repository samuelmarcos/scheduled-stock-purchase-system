package client

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/domain/models"
	"gorm.io/gorm"
)

const (
	ValorMensalMinimo = 100.0
)

type AdesaoRequest struct {
	Nome        string  `json:"nome" binding:"required"`
	CPF         string  `json:"cpf" binding:"required"`
	Email       string  `json:"email" binding:"required"`
	ValorMensal float64 `json:"valorMensal" binding:"required"`
}

type QuoteUseCase interface {
	ObterFechamentos(tickers []string) map[string]float64
}

type ClientHandler struct {
	db           *gorm.DB
	quoteUseCase QuoteUseCase
}

func NewClientHandler(db *gorm.DB, quoteUseCase QuoteUseCase) *ClientHandler {
	return &ClientHandler{db: db, quoteUseCase: quoteUseCase}
}

func (h *ClientHandler) Adesao(c *gin.Context) {
	var req AdesaoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos", "codigo": "DADOS_INVALIDOS"})
		return
	}

	if req.ValorMensal < ValorMensalMinimo {
		c.JSON(http.StatusBadRequest, gin.H{
			"erro":   "O valor mensal mínimo é de R$ 100,00.",
			"codigo": "VALOR_MENSAL_INVALIDO",
		})
		return
	}

	cpfLimpo := limparCPF(req.CPF)
	var existente models.Cliente
	if err := h.db.Where("cpf = ?", cpfLimpo).First(&existente).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"erro":   "CPF já cadastrado no sistema.",
			"codigo": "CLIENTE_CPF_DUPLICADO",
		})
		return
	}

	agora := time.Now()
	cliente := models.Cliente{
		Nome:        req.Nome,
		CPF:         cpfLimpo,
		Email:       req.Email,
		ValorMensal: req.ValorMensal,
		Ativo:       true,
		DataAdesao:  agora,
	}

	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&cliente).Error; err != nil {
			return err
		}

		numeroConta := "FLH-" + padLeft(strconv.FormatInt(cliente.ID, 10), 6, '0')
		conta := models.ContaGrafica{
			ClienteID:   &cliente.ID,
			NumeroConta: numeroConta,
			Tipo:        models.TipoContaFilhote,
			DataCriacao: agora,
		}
		if err := tx.Create(&conta).Error; err != nil {
			return err
		}

		cliente.ContaGrafica = &conta
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, toAdesaoResponse(&cliente))
}

func (h *ClientHandler) Saida(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("clienteId"), 10, 64)
	var cliente models.Cliente
	if err := h.db.First(&cliente, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Cliente não encontrado.", "codigo": "CLIENTE_NAO_ENCONTRADO"})
		return
	}

	if !cliente.Ativo {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Cliente já havia saído do produto.", "codigo": "CLIENTE_JA_INATIVO"})
		return
	}

	saida := time.Now()
	cliente.Ativo = false
	cliente.DataSaida = &saida
	h.db.Save(&cliente)

	c.JSON(http.StatusOK, gin.H{
		"clienteId": cliente.ID,
		"nome":      cliente.Nome,
		"ativo":     false,
		"dataSaida": saida,
		"mensagem":  "Adesão encerrada. Sua posição em custódia foi mantida.",
	})
}

func (h *ClientHandler) AlterarValorMensal(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("clienteId"), 10, 64)
	var req struct {
		NovoValorMensal float64 `json:"novoValorMensal" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	if req.NovoValorMensal < ValorMensalMinimo {
		c.JSON(http.StatusBadRequest, gin.H{
			"erro":   "O valor mensal mínimo é de R$ 100,00.",
			"codigo": "VALOR_MENSAL_INVALIDO",
		})
		return
	}

	var cliente models.Cliente
	if err := h.db.First(&cliente, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Cliente não encontrado.", "codigo": "CLIENTE_NAO_ENCONTRADO"})
		return
	}

	anterior := cliente.ValorMensal
	cliente.ValorMensal = req.NovoValorMensal
	h.db.Save(&cliente)

	c.JSON(http.StatusOK, gin.H{
		"clienteId":           cliente.ID,
		"valorMensalAnterior": anterior,
		"valorMensalNovo":     req.NovoValorMensal,
		"dataAlteracao":       time.Now(),
		"mensagem":            "Valor mensal atualizado. O novo valor será considerado a partir da próxima data de compra.",
	})
}

func (h *ClientHandler) ConsultarCarteira(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("clienteId"), 10, 64)
	var cliente models.Cliente
	if err := h.db.Preload("ContaGrafica.Custodias").First(&cliente, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Cliente não encontrado.", "codigo": "CLIENTE_NAO_ENCONTRADO"})
		return
	}

	cotacoes := h.obterCotacoesParaCliente(&cliente)
	resp := buildCarteiraResponse(&cliente, cotacoes)
	c.JSON(http.StatusOK, resp)
}

func (h *ClientHandler) ConsultarRentabilidade(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("clienteId"), 10, 64)
	var cliente models.Cliente
	if err := h.db.Preload("ContaGrafica.Custodias").First(&cliente, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Cliente não encontrado.", "codigo": "CLIENTE_NAO_ENCONTRADO"})
		return
	}
	cotacoes := h.obterCotacoesParaCliente(&cliente)
	resp := buildRentabilidadeResponse(&cliente, cotacoes)
	c.JSON(http.StatusOK, resp)
}

func (h *ClientHandler) obterCotacoesParaCliente(cliente *models.Cliente) map[string]float64 {
	if h.quoteUseCase == nil || cliente.ContaGrafica == nil {
		return nil
	}
	var tickers []string
	for _, c := range cliente.ContaGrafica.Custodias {
		tickers = append(tickers, c.Ticker)
	}
	if len(tickers) == 0 {
		return nil
	}
	return h.quoteUseCase.ObterFechamentos(tickers)
}

func buildRentabilidadeResponse(cliente *models.Cliente, cotacoes map[string]float64) gin.H {
	carteira := buildCarteiraResponse(cliente, cotacoes)
	return gin.H{
		"clienteId":        cliente.ID,
		"nome":             cliente.Nome,
		"dataConsulta":     time.Now(),
		"rentabilidade":    carteira["resumo"],
		"historicoAportes": []gin.H{},
		"evolucaoCarteira": []gin.H{},
	}
}

func buildCarteiraResponse(cliente *models.Cliente, cotacoes map[string]float64) gin.H {
	var ativos []gin.H
	valorTotalInvestido := 0.0
	valorAtualCarteira := 0.0

	if cliente.ContaGrafica != nil {
		for _, c := range cliente.ContaGrafica.Custodias {
			cotAtual := c.PrecoMedio
			if cotacoes != nil {
				if v, ok := cotacoes[c.Ticker]; ok {
					cotAtual = v
				}
			}
			valorInvestido := float64(c.Quantidade) * c.PrecoMedio
			valorAtual := float64(c.Quantidade) * cotAtual
			pl := valorAtual - valorInvestido
			plPct := 0.0
			if valorInvestido > 0 {
				plPct = (pl / valorInvestido) * 100
			}
			valorTotalInvestido += valorInvestido
			valorAtualCarteira += valorAtual

			ativos = append(ativos, gin.H{
				"ticker":             c.Ticker,
				"quantidade":         c.Quantidade,
				"precoMedio":         c.PrecoMedio,
				"cotacaoAtual":       cotAtual,
				"valorAtual":         valorAtual,
				"pl":                 pl,
				"plPercentual":       plPct,
				"composicaoCarteira": 0,
			})
		}
		// RN-070: composicao percentual por ativo (calculado após valorAtualCarteira)
		if valorAtualCarteira > 0 {
			for i := range ativos {
				val := ativos[i]["valorAtual"].(float64)
				ativos[i]["composicaoCarteira"] = (val / valorAtualCarteira) * 100
			}
		}
	}

	rentabilidade := 0.0
	if valorTotalInvestido > 0 {
		rentabilidade = ((valorAtualCarteira - valorTotalInvestido) / valorTotalInvestido) * 100
	}

	numeroConta := ""
	if cliente.ContaGrafica != nil {
		numeroConta = cliente.ContaGrafica.NumeroConta
	}

	return gin.H{
		"clienteId":    cliente.ID,
		"nome":         cliente.Nome,
		"contaGrafica": numeroConta,
		"dataConsulta": time.Now(),
		"resumo": gin.H{
			"valorTotalInvestido":     valorTotalInvestido,
			"valorAtualCarteira":      valorAtualCarteira,
			"plTotal":                 valorAtualCarteira - valorTotalInvestido,
			"rentabilidadePercentual": rentabilidade,
		},
		"ativos": ativos,
	}
}

func toAdesaoResponse(c *models.Cliente) gin.H {
	resp := gin.H{
		"clienteId":   c.ID,
		"nome":        c.Nome,
		"cpf":         c.CPF,
		"email":       c.Email,
		"valorMensal": c.ValorMensal,
		"ativo":       c.Ativo,
		"dataAdesao":  c.DataAdesao,
	}
	if c.ContaGrafica != nil {
		resp["contaGrafica"] = gin.H{
			"id":          c.ContaGrafica.ID,
			"numeroConta": c.ContaGrafica.NumeroConta,
			"tipo":        c.ContaGrafica.Tipo,
			"dataCriacao": c.ContaGrafica.DataCriacao,
		}
	}
	return resp
}

func padLeft(s string, n int, pad rune) string {
	for len(s) < n {
		s = string(pad) + s
	}
	return s
}

func limparCPF(s string) string {
	var b []byte
	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			b = append(b, byte(ch))
		}
	}
	return string(b)
}
