package main

import (
	config "github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/Config"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/logger"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/router"
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/Infrastructure/server"
)

func main() {
	logger := logger.NewLogger()
	confg, err := config.LoadConfig(".")
	if err != nil {
		logger.Error("Erro ao carregar configuração: %v", err)
		panic(err)
	}
	router := router.NewRouter()
	server := server.NewWebServer(logger, router, confg.ServerPort)
	server.Start()
}
