package cotahist

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// CotacaoB3 representa uma linha de cotação do COTAHIST
type CotacaoB3 struct {
	DataPregao      time.Time
	Ticker          string
	CodigoBDI       string
	TipoMercado     int
	PrecoAbertura   float64
	PrecoFechamento float64
	PrecoMaximo     float64
	PrecoMinimo     float64
}

// Parser parseia arquivos COTAHIST da B3
type Parser struct{}

func NewParser() *Parser {
	return &Parser{}
}

// ParsePreco converte valor inteiro do arquivo para decimal (valor/100)
func ParsePreco(s string) float64 {
	s = strings.TrimSpace(s)
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return float64(val) / 100.0
}

// ParseArquivo lê e parseia um arquivo COTAHIST
func (p *Parser) ParseArquivo(caminho string) ([]CotacaoB3, error) {
	file, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cotacoes []CotacaoB3
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		linha := scanner.Text()
		if len(linha) < 121 {
			continue
		}

		tipoReg := strings.TrimSpace(linha[0:2])
		if tipoReg != "01" {
			continue
		}

		tipoMercado, _ := strconv.Atoi(strings.TrimSpace(linha[24:27]))
		if tipoMercado != 10 && tipoMercado != 20 {
			continue
		}

		dataStr := strings.TrimSpace(linha[2:10])
		dataPregao, err := time.Parse("20060102", dataStr)
		if err != nil {
			continue
		}

		cot := CotacaoB3{
			DataPregao:      dataPregao,
			CodigoBDI:       strings.TrimSpace(linha[10:12]),
			Ticker:          strings.TrimSpace(linha[12:24]),
			TipoMercado:     tipoMercado,
			PrecoAbertura:   ParsePreco(linha[56:69]),
			PrecoMaximo:     ParsePreco(linha[69:82]),
			PrecoMinimo:     ParsePreco(linha[82:95]),
			PrecoFechamento: ParsePreco(linha[108:121]),
		}
		cotacoes = append(cotacoes, cot)
	}

	return cotacoes, scanner.Err()
}

// ObterFechamento retorna a cotação de fechamento de um ticker no arquivo mais recente
func (p *Parser) ObterFechamento(pastaCotacoes, ticker string) (*CotacaoB3, error) {
	entries, err := os.ReadDir(pastaCotacoes)
	if err != nil {
		return nil, err
	}

	var arquivoMaisRecente string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		nome := e.Name()
		if strings.HasPrefix(nome, "COTAHIST_D") && strings.HasSuffix(nome, ".TXT") {
			if nome > arquivoMaisRecente {
				arquivoMaisRecente = nome
			}
		}
	}

	if arquivoMaisRecente == "" {
		return nil, os.ErrNotExist
	}

	caminho := filepath.Join(pastaCotacoes, arquivoMaisRecente)
	cotacoes, err := p.ParseArquivo(caminho)
	if err != nil {
		return nil, err
	}

	ticker = strings.TrimSpace(ticker)
	tickerFrac := ticker
	if !strings.HasSuffix(strings.ToUpper(ticker), "F") {
		tickerFrac = ticker + "F"
	}

	for i := len(cotacoes) - 1; i >= 0; i-- {
		c := &cotacoes[i]
		t := strings.TrimSpace(c.Ticker)
		if strings.EqualFold(t, ticker) || strings.EqualFold(t, tickerFrac) {
			if c.TipoMercado == 10 {
				return c, nil
			}
		}
	}

	return nil, nil
}
