package usecases

import (
	"time"
)

// PurchaseSchedulerUseCase determina se uma data é dia de compra programada
// RN-020: Compras nos dias 5, 15 e 25
// RN-021: Se cair em sábado/domingo, executar no próximo dia útil
// RN-022: Dias úteis = segunda a sexta
type PurchaseSchedulerUseCase struct{}

func NewPurchaseSchedulerUseCase() *PurchaseSchedulerUseCase {
	return &PurchaseSchedulerUseCase{}
}

// DatasBase retorna os dias base do mês (5, 15, 25)
func (s *PurchaseSchedulerUseCase) DatasBase() []int {
	return []int{5, 15, 25}
}

// ProximoDiaUtil retorna o próximo dia útil a partir de t (segunda=1, domingo=7)
func ProximoDiaUtil(t time.Time) time.Time {
	wd := int(t.Weekday())
	if wd == 0 {
		wd = 7
	}
	if wd <= 5 {
		return t
	}
	diasParaSegunda := 8 - wd
	return t.AddDate(0, 0, diasParaSegunda)
}

// DataExecucaoPara retorna a data de execução para um dia base no mês/ano
// Ex: diaBase=5, ano=2026, mes=2 => se dia 5 é quinta, retorna 5; se dia 5 é domingo, retorna 9 (segunda)
func (s *PurchaseSchedulerUseCase) DataExecucaoPara(ano int, mes time.Month, diaBase int) time.Time {
	data := time.Date(ano, mes, diaBase, 0, 0, 0, 0, time.UTC)
	return ProximoDiaUtil(data)
}

// DeveExecutarHoje verifica se hoje é dia de compra (5, 15 ou 25 ou próximo dia útil)
func (s *PurchaseSchedulerUseCase) DeveExecutarHoje() bool {
	hoje := time.Now()
	return s.EhDataDeCompra(hoje)
}

// EhDataDeCompra verifica se a data fornecida é uma data de execução de compra
func (s *PurchaseSchedulerUseCase) EhDataDeCompra(t time.Time) bool {
	for _, diaBase := range s.DatasBase() {
		dataExec := s.DataExecucaoPara(t.Year(), t.Month(), diaBase)
		if t.Year() == dataExec.Year() && t.Month() == dataExec.Month() && t.Day() == dataExec.Day() {
			return true
		}
	}
	return false
}
