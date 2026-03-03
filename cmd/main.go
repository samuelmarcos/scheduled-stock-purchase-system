package main

import (
	"time"

	config "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/Config"
	mysql "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/Database/MySQL"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/logger"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/router"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/server"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/domain/models"
	"gorm.io/gorm"
)

func main() {
	log := logger.NewLogger()

	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Error("Erro ao carregar configuração: %v", err)
		panic(err)
	}

	db, err := mysql.NewConnection(cfg)
	if err != nil {
		log.Error("Erro ao conectar ao banco: %v", err)
		panic(err)
	}

	if err := ensureSchema(db); err != nil {
		log.Error("Erro ao garantir schema: %v", err)
		panic(err)
	}

	ensureContaMaster(db)

	r := router.NewRouter(router.RouterConfig{})
	srv := server.NewWebServer(log, r, cfg.ServerPort)

	handlers := router.GetHandlers(router.RouterConfig{
		DB:           db,
		Logger:       log,
		CotacoesPath: cfg.CotacoesPath,
		KafkaBroker:  cfg.KafkaBroker,
		KafkaTopic:   cfg.KafkaTopic,
	})
	srv.AddHandlers(handlers)

	srv.Start()
}

func ensureSchema(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.Cliente{},
		&models.ContaGrafica{},
		&models.Custodia{},
		&models.CestaRecomendacao{},
		&models.ItemCesta{},
		&models.OrdemCompra{},
		&models.Distribuicao{},
		&models.EventoIR{},
		&models.Cotacao{},
		&models.Rebalanceamento{},
	)
}

func ensureContaMaster(db *gorm.DB) {
	var master models.ContaGrafica
	if err := db.Where("tipo = ?", models.TipoContaMaster).First(&master).Error; err != nil {
		conta := models.ContaGrafica{
			NumeroConta: "MST-000001",
			Tipo:        models.TipoContaMaster,
			DataCriacao: time.Now(),
		}
		db.Create(&conta)
	}
}
