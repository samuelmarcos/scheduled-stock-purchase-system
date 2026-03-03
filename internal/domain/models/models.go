package models

import (
	"time"

	"gorm.io/gorm"
)

// Cliente representa um cliente do produto
type Cliente struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	Nome        string         `gorm:"size:200;not null" json:"nome"`
	CPF         string         `gorm:"size:11;uniqueIndex;not null" json:"cpf"`
	Email       string         `gorm:"size:200;not null" json:"email"`
	ValorMensal float64        `gorm:"type:decimal(18,2);not null" json:"valorMensal"`
	Ativo       bool           `gorm:"default:true" json:"ativo"`
	DataAdesao  time.Time      `gorm:"not null" json:"dataAdesao"`
	DataSaida   *time.Time     `json:"dataSaida,omitempty"`
	CreatedAt   time.Time      `json:"-"`
	UpdatedAt   time.Time      `json:"-"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	ContaGrafica *ContaGrafica `gorm:"foreignKey:ClienteID" json:"contaGrafica,omitempty"`
}

func (Cliente) TableName() string { return "clientes" }

// TipoConta - MASTER ou FILHOTE
type TipoConta string

const (
	TipoContaMaster  TipoConta = "MASTER"
	TipoContaFilhote TipoConta = "FILHOTE"
)

// ContaGrafica - conta da corretora (master ou filhote)
type ContaGrafica struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ClienteID   *int64         `gorm:"index" json:"clienteId,omitempty"`
	NumeroConta string         `gorm:"size:20;uniqueIndex;not null" json:"numeroConta"`
	Tipo        TipoConta      `gorm:"type:enum('MASTER','FILHOTE');not null" json:"tipo"`
	DataCriacao time.Time      `gorm:"not null" json:"dataCriacao"`
	CreatedAt   time.Time      `json:"-"`
	UpdatedAt   time.Time      `json:"-"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Custodias []Custodia `gorm:"foreignKey:ContaGraficaID" json:"custodias,omitempty"`
}

func (ContaGrafica) TableName() string { return "contas_graficas" }

// Custodia - posição de ativos
type Custodia struct {
	ID                    int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ContaGraficaID        int64          `gorm:"index;not null" json:"contaGraficaId"`
	Ticker                string         `gorm:"size:10;not null" json:"ticker"`
	Quantidade            int            `gorm:"not null;default:0" json:"quantidade"`
	PrecoMedio            float64        `gorm:"type:decimal(18,4);not null;default:0" json:"precoMedio"`
	DataUltimaAtualizacao *time.Time     `json:"dataUltimaAtualizacao,omitempty"`
	CreatedAt             time.Time      `json:"-"`
	UpdatedAt             time.Time      `json:"-"`
	DeletedAt             gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Custodia) TableName() string { return "custodias" }

// CestaRecomendacao - cesta Top Five
type CestaRecomendacao struct {
	ID              int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	Nome            string     `gorm:"size:100;not null" json:"nome"`
	Ativa           bool       `gorm:"default:false" json:"ativa"`
	DataCriacao     time.Time  `gorm:"not null" json:"dataCriacao"`
	DataDesativacao *time.Time `json:"dataDesativacao,omitempty"`
	CreatedAt       time.Time  `json:"-"`
	UpdatedAt       time.Time  `json:"-"`

	Itens []ItemCesta `gorm:"foreignKey:CestaID" json:"itens,omitempty"`
}

func (CestaRecomendacao) TableName() string { return "cestas_recomendacao" }

// ItemCesta - item da cesta (ticker + percentual)
type ItemCesta struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	CestaID    int64     `gorm:"index;not null" json:"cestaId"`
	Ticker     string    `gorm:"size:10;not null" json:"ticker"`
	Percentual float64   `gorm:"type:decimal(5,2);not null" json:"percentual"`
	CreatedAt  time.Time `json:"-"`
	UpdatedAt  time.Time `json:"-"`
}

func (ItemCesta) TableName() string { return "itens_cesta" }

// TipoMercado - LOTE ou FRACIONARIO
type TipoMercado string

const (
	TipoMercadoLote        TipoMercado = "LOTE"
	TipoMercadoFracionario TipoMercado = "FRACIONARIO"
)

// OrdemCompra - registro de compra consolidada
type OrdemCompra struct {
	ID            int64       `gorm:"primaryKey;autoIncrement" json:"id"`
	ContaMasterID int64       `gorm:"index;not null" json:"contaMasterId"`
	Ticker        string      `gorm:"size:10;not null" json:"ticker"`
	Quantidade    int         `gorm:"not null" json:"quantidade"`
	PrecoUnitario float64     `gorm:"type:decimal(18,4);not null" json:"precoUnitario"`
	TipoMercado   TipoMercado `gorm:"type:enum('LOTE','FRACIONARIO');not null" json:"tipoMercado"`
	DataExecucao  time.Time   `gorm:"not null" json:"dataExecucao"`
	CreatedAt     time.Time   `json:"-"`
	UpdatedAt     time.Time   `json:"-"`
}

func (OrdemCompra) TableName() string { return "ordens_compra" }

// Distribuicao - alocação para custódia filhote
type Distribuicao struct {
	ID                int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	OrdemCompraID     int64     `gorm:"index;not null" json:"ordemCompraId"`
	CustodiaFilhoteID int64     `gorm:"index;not null" json:"custodiaFilhoteId"`
	Ticker            string    `gorm:"size:10;not null" json:"ticker"`
	Quantidade        int       `gorm:"not null" json:"quantidade"`
	PrecoUnitario     float64   `gorm:"type:decimal(18,4);not null" json:"precoUnitario"`
	DataDistribuicao  time.Time `gorm:"not null" json:"dataDistribuicao"`
	CreatedAt         time.Time `json:"-"`
	UpdatedAt         time.Time `json:"-"`
}

func (Distribuicao) TableName() string { return "distribuicoes" }

// TipoEventoIR - DEDO_DURO ou IR_VENDA
type TipoEventoIR string

const (
	TipoEventoIRDedoDuro TipoEventoIR = "DEDO_DURO"
	TipoEventoIRVenda    TipoEventoIR = "IR_VENDA"
)

// EventoIR - evento de IR para Kafka
type EventoIR struct {
	ID             int64        `gorm:"primaryKey;autoIncrement" json:"id"`
	ClienteID      int64        `gorm:"index;not null" json:"clienteId"`
	Tipo           TipoEventoIR `gorm:"type:enum('DEDO_DURO','IR_VENDA');not null" json:"tipo"`
	ValorBase      float64      `gorm:"type:decimal(18,2);not null" json:"valorBase"`
	ValorIR        float64      `gorm:"type:decimal(18,2);not null" json:"valorIR"`
	PublicadoKafka bool         `gorm:"default:false" json:"publicadoKafka"`
	DataEvento     time.Time    `gorm:"not null" json:"dataEvento"`
	CreatedAt      time.Time    `json:"-"`
	UpdatedAt      time.Time    `json:"-"`
}

func (EventoIR) TableName() string { return "eventos_ir" }

// Cotacao - cotação do COTAHIST
type Cotacao struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	DataPregao      time.Time `gorm:"type:date;not null" json:"dataPregao"`
	Ticker          string    `gorm:"size:10;not null" json:"ticker"`
	PrecoAbertura   float64   `gorm:"type:decimal(18,4);not null" json:"precoAbertura"`
	PrecoFechamento float64   `gorm:"type:decimal(18,4);not null" json:"precoFechamento"`
	PrecoMaximo     float64   `gorm:"type:decimal(18,4);not null" json:"precoMaximo"`
	PrecoMinimo     float64   `gorm:"type:decimal(18,4);not null" json:"precoMinimo"`
	CreatedAt       time.Time `json:"-"`
}

func (Cotacao) TableName() string { return "cotacoes" }

// TipoRebalanceamento
type TipoRebalanceamento string

const (
	TipoRebalanceamentoMudancaCesta TipoRebalanceamento = "MUDANCA_CESTA"
	TipoRebalanceamentoDesvio       TipoRebalanceamento = "DESVIO"
)

// Rebalanceamento - registro de rebalanceamento
type Rebalanceamento struct {
	ID                  int64               `gorm:"primaryKey;autoIncrement" json:"id"`
	ClienteID           int64               `gorm:"index;not null" json:"clienteId"`
	Tipo                TipoRebalanceamento `gorm:"type:enum('MUDANCA_CESTA','DESVIO');not null" json:"tipo"`
	TickerVendido       *string             `gorm:"size:10" json:"tickerVendido,omitempty"`
	TickerComprado      *string             `gorm:"size:10" json:"tickerComprado,omitempty"`
	ValorVenda          *float64            `gorm:"type:decimal(18,2)" json:"valorVenda,omitempty"`
	DataRebalanceamento time.Time           `gorm:"not null" json:"dataRebalanceamento"`
	CreatedAt           time.Time           `json:"-"`
	UpdatedAt           time.Time           `json:"-"`
}

func (Rebalanceamento) TableName() string { return "rebalanceamentos" }
