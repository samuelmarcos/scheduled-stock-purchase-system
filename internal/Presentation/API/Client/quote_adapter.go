package client

import (
	marketdata "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/MarketData/Application/UseCases"
)

// QuoteUseCaseAdapter adapta o QuoteUseCase do MarketData para a interface do Client
type QuoteUseCaseAdapter struct {
	uc *marketdata.QuoteUseCase
}

func NewQuoteUseCaseAdapter(pastaCotacoes string) QuoteUseCase {
	return &QuoteUseCaseAdapter{
		uc: marketdata.NewQuoteUseCase(pastaCotacoes),
	}
}

func (a *QuoteUseCaseAdapter) ObterFechamentos(tickers []string) map[string]float64 {
	return a.uc.ObterFechamentos(tickers)
}
