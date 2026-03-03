package usecases

import (
	cotahist "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/MarketData/Infrastructure/Cotahist"
)

// QuoteUseCase obtém cotações do COTAHIST
type QuoteUseCase struct {
	parser        *cotahist.Parser
	pastaCotacoes string
}

func NewQuoteUseCase(pastaCotacoes string) *QuoteUseCase {
	return &QuoteUseCase{
		parser:        cotahist.NewParser(),
		pastaCotacoes: pastaCotacoes,
	}
}

// ObterFechamentos retorna map[ticker]precoFechamento para os tickers informados
func (s *QuoteUseCase) ObterFechamentos(tickers []string) map[string]float64 {
	result := make(map[string]float64)
	for _, t := range tickers {
		cot, err := s.parser.ObterFechamento(s.pastaCotacoes, t)
		if err == nil && cot != nil {
			result[t] = cot.PrecoFechamento
		}
	}
	return result
}
