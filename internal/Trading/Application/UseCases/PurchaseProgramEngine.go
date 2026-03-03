package usecases

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/domain/models"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/MarketData/Infrastructure/Cotahist"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Tax/Infrastructure/Kafka"
	"gorm.io/gorm"
)

type TaxPublisher interface {
	PublishIRDedoDuro(ctx context.Context, evento kafka.IRDedoDuroEvent) error
}

type PurchaseProgramEngine struct {
	db            *gorm.DB
	parser        *cotahist.Parser
	pastaCotacoes string
	taxPublisher  TaxPublisher
}

func NewPurchaseProgramEngine(db *gorm.DB, pastaCotacoes string, taxPublisher TaxPublisher) *PurchaseProgramEngine {
	return &PurchaseProgramEngine{
		db:            db,
		parser:        cotahist.NewParser(),
		pastaCotacoes: pastaCotacoes,
		taxPublisher:  taxPublisher,
	}
}

// Executar executa o motor de compra para a data informada
func (e *PurchaseProgramEngine) Executar(dataRef time.Time) (*ResultadoCompra, error) {
	// 1. Buscar clientes ativos
	var clientes []models.Cliente
	if err := e.db.Where("ativo = ?", true).Preload("ContaGrafica").Find(&clientes).Error; err != nil {
		return nil, err
	}
	if len(clientes) == 0 {
		return &ResultadoCompra{Mensagem: "Nenhum cliente ativo para compra."}, nil
	}

	// 2. Buscar cesta ativa
	var cesta models.CestaRecomendacao
	if err := e.db.Where("ativa = ?", true).Preload("Itens").First(&cesta).Error; err != nil {
		return nil, fmt.Errorf("cesta ativa não encontrada: %w", err)
	}

	// 3. Buscar conta master
	var contaMaster models.ContaGrafica
	if err := e.db.Where("tipo = ?", models.TipoContaMaster).First(&contaMaster).Error; err != nil {
		return nil, fmt.Errorf("conta master não encontrada: %w", err)
	}

	// 4. Calcular total consolidado (1/3 de cada cliente)
	totalConsolidado := 0.0
	aportePorCliente := make(map[int64]float64)
	for _, c := range clientes {
		aporte := c.ValorMensal / 3
		aportePorCliente[c.ID] = aporte
		totalConsolidado += aporte
	}

	// 5. Obter cotações e calcular quantidades
	valorPorAtivo := make(map[string]float64)
	for _, item := range cesta.Itens {
		valorPorAtivo[item.Ticker] = totalConsolidado * (item.Percentual / 100)
	}

	cotacoes := make(map[string]float64)
	for _, item := range cesta.Itens {
		cot, err := e.parser.ObterFechamento(e.pastaCotacoes, item.Ticker)
		if err != nil || cot == nil {
			return nil, fmt.Errorf("cotação não encontrada para %s: verifique arquivo COTAHIST em %s", item.Ticker, e.pastaCotacoes)
		}
		cotacoes[item.Ticker] = cot.PrecoFechamento
	}

	// 6. Buscar saldo custódia master
	saldoMaster := e.obterSaldoMaster(contaMaster.ID)

	// 7. Calcular quantidade a comprar (TRUNCAR, descontar saldo master)
	qtdPorAtivo := make(map[string]int)
	for _, item := range cesta.Itens {
		valor := valorPorAtivo[item.Ticker]
		cot := cotacoes[item.Ticker]
		qtd := int(math.Trunc(valor / cot))
		saldo := saldoMaster[item.Ticker]
		qtdAComprar := qtd - saldo
		if qtdAComprar < 0 {
			qtdAComprar = 0
		}
		qtdPorAtivo[item.Ticker] = qtdAComprar
	}

	// 8. Registrar ordens e distribuir (lote padrão + fracionário)
	agora := time.Now()
	var ordens []models.OrdemCompra
	distribuicoesPorCliente := make(map[int64][]DistribuicaoCliente)

	for _, item := range cesta.Itens {
		qtdTotal := qtdPorAtivo[item.Ticker]
		if qtdTotal <= 0 {
			continue
		}

		preco := cotacoes[item.Ticker]
		lotes := qtdTotal / 100
		frac := qtdTotal % 100

		tickerLote := item.Ticker
		tickerFrac := item.Ticker + "F"
		if cotacoes[tickerFrac] == 0 {
			cotFrac, _ := e.parser.ObterFechamento(e.pastaCotacoes, tickerFrac)
			if cotFrac != nil {
				cotacoes[tickerFrac] = cotFrac.PrecoFechamento
			} else {
				cotacoes[tickerFrac] = preco
			}
		}

		if lotes > 0 {
			ordem := models.OrdemCompra{
				ContaMasterID: contaMaster.ID,
				Ticker:        tickerLote,
				Quantidade:    lotes * 100,
				PrecoUnitario: preco,
				TipoMercado:   models.TipoMercadoLote,
				DataExecucao:  agora,
			}
			e.db.Create(&ordem)
			ordens = append(ordens, ordem)
		}
		if frac > 0 {
			precoFrac := cotacoes[tickerFrac]
			ordem := models.OrdemCompra{
				ContaMasterID: contaMaster.ID,
				Ticker:        tickerFrac,
				Quantidade:    frac,
				PrecoUnitario: precoFrac,
				TipoMercado:   models.TipoMercadoFracionario,
				DataExecucao:  agora,
			}
			e.db.Create(&ordem)
			ordens = append(ordens, ordem)
		}
	}

	// 9. Calcular disponível por ativo (comprado + saldo master)
	disponivel := make(map[string]int)
	for _, item := range cesta.Itens {
		disponivel[item.Ticker] = qtdPorAtivo[item.Ticker] + saldoMaster[item.Ticker]
	}

	// 10. Distribuir proporcionalmente
	for _, cliente := range clientes {
		aporte := aportePorCliente[cliente.ID]
		proporcao := aporte / totalConsolidado

		for _, item := range cesta.Itens {
			qtdDisponivel := disponivel[item.Ticker]
			qtdCliente := int(math.Trunc(float64(qtdDisponivel) * proporcao))
			if qtdCliente <= 0 {
				continue
			}

			preco := cotacoes[item.Ticker]
			valorOperacao := float64(qtdCliente) * preco

			// Atualizar custódia filhote
			var custodia models.Custodia
			err := e.db.Where("conta_grafica_id = ? AND ticker = ?", cliente.ContaGrafica.ID, item.Ticker).First(&custodia).Error
			if err != nil {
				custodia = models.Custodia{
					ContaGraficaID: cliente.ContaGrafica.ID,
					Ticker:         item.Ticker,
					Quantidade:     0,
					PrecoMedio:     0,
				}
			}

			qtdAnt := custodia.Quantidade
			pmAnt := custodia.PrecoMedio
			pmNovo := preco
			if qtdAnt+qtdCliente > 0 {
				pmNovo = (float64(qtdAnt)*pmAnt + float64(qtdCliente)*preco) / float64(qtdAnt+qtdCliente)
			}

			custodia.Quantidade += qtdCliente
			custodia.PrecoMedio = pmNovo
			agora := time.Now()
			custodia.DataUltimaAtualizacao = &agora
			e.db.Save(&custodia)

			disponivel[item.Ticker] -= qtdCliente

			distribuicoesPorCliente[cliente.ID] = append(distribuicoesPorCliente[cliente.ID], DistribuicaoCliente{
				Ticker:         item.Ticker,
				Quantidade:     qtdCliente,
				PrecoUnitario: preco,
				ValorOperacao:  valorOperacao,
			})

			// RN-053 a RN-056: IR dedo-duro 0,005% e publicar no Kafka
			valorIR := valorOperacao * 0.00005
			if valorIR < 0.01 {
				valorIR = 0.01
			}
			eventoIR := models.EventoIR{
				ClienteID:      cliente.ID,
				Tipo:           models.TipoEventoIRDedoDuro,
				ValorBase:      valorOperacao,
				ValorIR:        valorIR,
				DataEvento:     agora,
			}
			e.db.Create(&eventoIR)

			if e.taxPublisher != nil {
				_ = e.taxPublisher.PublishIRDedoDuro(context.Background(), kafka.IRDedoDuroEvent{
					ClienteID:     cliente.ID,
					CPF:           cliente.CPF,
					Ticker:        item.Ticker,
					Quantidade:    qtdCliente,
					PrecoUnitario: preco,
					ValorOperacao: valorOperacao,
					DataOperacao:  agora,
				})
			}
		}
	}

	// 11. Resíduos na master
	for ticker, qtd := range disponivel {
		if qtd > 0 {
			var custMaster models.Custodia
			err := e.db.Where("conta_grafica_id = ? AND ticker = ?", contaMaster.ID, ticker).First(&custMaster).Error
			if err != nil {
				custMaster = models.Custodia{
					ContaGraficaID: contaMaster.ID,
					Ticker:         ticker,
					Quantidade:     0,
					PrecoMedio:     cotacoes[ticker],
				}
			}
			custMaster.Quantidade += qtd
			agora := time.Now()
			custMaster.DataUltimaAtualizacao = &agora
			e.db.Save(&custMaster)
		}
	}

	return &ResultadoCompra{
		DataExecucao:    agora,
		TotalClientes:   len(clientes),
		TotalConsolidado: totalConsolidado,
		Distribuicoes:   distribuicoesPorCliente,
		Mensagem:        fmt.Sprintf("Compra programada executada para %d clientes.", len(clientes)),
	}, nil
}

func (e *PurchaseProgramEngine) obterSaldoMaster(contaMasterID int64) map[string]int {
	var custodias []models.Custodia
	e.db.Where("conta_grafica_id = ?", contaMasterID).Find(&custodias)
	saldo := make(map[string]int)
	for _, c := range custodias {
		ticker := c.Ticker
		if len(ticker) > 1 && ticker[len(ticker)-1] == 'F' {
			ticker = ticker[:len(ticker)-1]
		}
		saldo[ticker] += c.Quantidade
	}
	return saldo
}

type ResultadoCompra struct {
	DataExecucao     time.Time
	TotalClientes    int
	TotalConsolidado float64
	Distribuicoes    map[int64][]DistribuicaoCliente
	Mensagem         string
}

type DistribuicaoCliente struct {
	Ticker         string
	Quantidade     int
	PrecoUnitario  float64
	ValorOperacao  float64
}
