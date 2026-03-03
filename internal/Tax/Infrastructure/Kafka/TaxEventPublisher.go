package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

const AliquotaDedoDuro = 0.00005

type IRDedoDuroEvent struct {
	Tipo          string    `json:"tipo"`
	ClienteID     int64     `json:"clienteId"`
	CPF           string    `json:"cpf"`
	Ticker        string    `json:"ticker"`
	TipoOperacao  string    `json:"tipoOperacao"`
	Quantidade    int       `json:"quantidade"`
	PrecoUnitario float64   `json:"precoUnitario"`
	ValorOperacao float64   `json:"valorOperacao"`
	Aliquota      float64   `json:"aliquota"`
	ValorIR       float64   `json:"valorIR"`
	DataOperacao  time.Time `json:"dataOperacao"`
}

type TaxEventPublisher struct {
	writer *kafka.Writer
	topic  string
}

func NewTaxEventPublisher(broker, topic string) *TaxEventPublisher {
	return &TaxEventPublisher{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(broker),
			Topic:    topic,
			Balancer: &kafka.LeastBytes{},
		},
		topic: topic,
	}
}

func (p *TaxEventPublisher) PublishIRDedoDuro(ctx context.Context, evento IRDedoDuroEvent) error {
	evento.Tipo = "IR_DEDO_DURO"
	evento.TipoOperacao = "COMPRA"
	evento.Aliquota = AliquotaDedoDuro
	evento.ValorIR = evento.ValorOperacao * AliquotaDedoDuro
	if evento.ValorIR < 0.01 {
		evento.ValorIR = 0.01
	}

	body, err := json.Marshal(evento)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(fmt.Sprintf("%d-%s", evento.ClienteID, evento.Ticker)),
		Value: body,
	})
}

func (p *TaxEventPublisher) Close() error {
	return p.writer.Close()
}
