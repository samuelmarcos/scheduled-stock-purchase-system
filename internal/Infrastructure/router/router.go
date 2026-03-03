package router

import (
	"github.com/gin-gonic/gin"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/logger"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/server"
	admin "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Presentation/API/Admin"
	client "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Presentation/API/Client"
	motor "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Presentation/API/Motor"
	taxkafka "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Tax/Infrastructure/Kafka"
	usecases "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Trading/Application/UseCases"
	"gorm.io/gorm"
)

func NewKafkaTaxPublisher(broker, topic string) *taxkafka.TaxEventPublisher {
	return taxkafka.NewTaxEventPublisher(broker, topic)
}

type RouterConfig struct {
	DB           *gorm.DB
	Logger       logger.Logger
	CotacoesPath string
	KafkaBroker  string
	KafkaTopic   string
}

// GetHandlers retorna a lista de handlers para o server registrar no Start()
func GetHandlers(cfg RouterConfig) []server.Handler {
	quoteUseCase := client.NewQuoteUseCaseAdapter(cfg.CotacoesPath)
	clientHandler := client.NewClientHandler(cfg.DB, quoteUseCase, cfg.Logger)
	adminHandler := admin.NewAdminHandler(cfg.DB, cfg.Logger)

	var taxPublisher usecases.TaxPublisher
	if cfg.KafkaBroker != "" && cfg.KafkaTopic != "" {
		taxPublisher = NewKafkaTaxPublisher(cfg.KafkaBroker, cfg.KafkaTopic)
	}
	engine := usecases.NewPurchaseProgramEngine(cfg.DB, cfg.CotacoesPath, taxPublisher)
	motorHandler := motor.NewMotorHandler(engine, cfg.Logger)

	return []server.Handler{
		// Health
		{Method: "GET", Path: "/health", HandlerFunc: func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) }},
		// API Cliente
		{Method: "POST", Path: "/api/clientes/adesao", HandlerFunc: clientHandler.Adesao},
		{Method: "POST", Path: "/api/clientes/:clienteId/saida", HandlerFunc: clientHandler.Saida},
		{Method: "PUT", Path: "/api/clientes/:clienteId/valor-mensal", HandlerFunc: clientHandler.AlterarValorMensal},
		{Method: "GET", Path: "/api/clientes/:clienteId/carteira", HandlerFunc: clientHandler.ConsultarCarteira},
		{Method: "GET", Path: "/api/clientes/:clienteId/rentabilidade", HandlerFunc: clientHandler.ConsultarRentabilidade},
		// API Admin
		{Method: "POST", Path: "/api/admin/cesta", HandlerFunc: adminHandler.CadastrarCesta},
		{Method: "GET", Path: "/api/admin/cesta/atual", HandlerFunc: adminHandler.CestaAtual},
		{Method: "GET", Path: "/api/admin/cesta/historico", HandlerFunc: adminHandler.HistoricoCestas},
		// API Motor
		{Method: "POST", Path: "/api/motor/executar-compra", HandlerFunc: motorHandler.ExecutarCompra},
	}
}

// NewRouter retorna o gin.Engine (para compatibilidade com NewWebServer)
func NewRouter(cfg RouterConfig) *gin.Engine {
	return gin.Default()
}
