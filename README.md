# scheduled-stock-purchase-system

Sistema de Compra Programada de Acoes

## Ambiente Local (Docker)

Para subir MySQL e Kafka para testes locais:

```bash
docker-compose up -d
```

**Serviços:**
- **MySQL** – `localhost:3306` (user: `app`, password: `app123`, database: `scheduled_stock_purchase`)
- **Kafka** – `localhost:9092`

Copie o `.env.example` para `.env` e ajuste se necessário:

```bash
cp .env.example .env
```

## Estrutura do Projeto

O projeto segue a arquitetura **Domain-Driven Design (DDD)** com os pacotes organizados na pasta `internal/`:

```
/
├── cmd/
│   └── main.go                    # Ponto de entrada da aplicação
│
├── internal/                      # Código interno (não exportável)
│   │
│   ├── SharedKernel/              # Conceitos compartilhados entre contextos
│   │   ├── Domain/
│   │   │   └── Entity.go
│   │   ├── ValueObjects/
│   │   │   ├── Money.go
│   │   │   ├── Percentage.go
│   │   │   └── Ticker.go
│   │   └── Errors/
│   │       └── DomainErrors.go
│   │
│   ├── Client/                    # Bounded Context: Cliente e Adesão
│   │   ├── Domain/
│   │   │   ├── Entities/
│   │   │   │   ├── Client.go
│   │   │   │   └── GraphicAccount.go
│   │   │   ├── ValueObjects/
│   │   │   │   └── MonthlyContribution.go
│   │   │   ├── Enums/
│   │   │   │   └── AdhesionStatus.go
│   │   │   └── Repositories/
│   │   │       └── ClientRepository.go
│   │   ├── Application/
│   │   │   ├── Commands/
│   │   │   │   ├── AdhereToProduct.go
│   │   │   │   ├── ExitProduct.go
│   │   │   │   └── UpdateMonthlyContribution.go
│   │   │   └── Queries/
│   │   │       └── GetClient.go
│   │   └── Infrastructure/
│   │       └── Persistence/
│   │           └── ClientRepositoryImpl.go
│   │
│   ├── Portfolio/                 # Bounded Context: Custódia e Carteira
│   │   ├── Domain/
│   │   │   ├── Entities/
│   │   │   │   ├── Custody.go
│   │   │   │   └── Position.go
│   │   │   ├── ValueObjects/
│   │   │   │   ├── AveragePrice.go
│   │   │   │   └── Quantity.go
│   │   │   ├── Services/
│   │   │   │   └── PortfolioValuationService.go
│   │   │   └── Repositories/
│   │   │       └── CustodyRepository.go
│   │   ├── Application/
│   │   │   ├── Queries/
│   │   │   │   ├── GetClientPortfolio.go
│   │   │   │   └── GetProfitabilityReport.go
│   │   │   └── DTOs/
│   │   │       └── PortfolioDTO.go
│   │   └── Infrastructure/
│   │       └── Persistence/
│   │           └── CustodyRepositoryImpl.go
│   │
│   ├── Recommendation/           # Bounded Context: Cesta Top Five
│   │   ├── Domain/
│   │   │   ├── Entities/
│   │   │   │   └── TopFiveBasket.go
│   │   │   ├── ValueObjects/
│   │   │   │   └── BasketComposition.go
│   │   │   ├── DomainEvents/
│   │   │   │   └── BasketChanged.go
│   │   │   └── Repositories/
│   │   │       └── BasketRepository.go
│   │   ├── Application/
│   │   │   ├── Commands/
│   │   │   │   └── UpdateTopFiveBasket.go
│   │   │   └── Queries/
│   │   │       ├── GetCurrentBasket.go
│   │   │       └── GetBasketHistory.go
│   │   └── Infrastructure/
│   │       └── Persistence/
│   │           └── BasketRepositoryImpl.go
│   │
│   ├── MarketData/                # Bounded Context: Cotações (COTAHIST)
│   │   ├── Domain/
│   │   │   ├── Entities/
│   │   │   │   └── Quote.go
│   │   │   └── Repositories/
│   │   │       └── QuoteRepository.go
│   │   ├── Application/
│   │   │   └── Queries/
│   │   │       └── GetClosingPrice.go
│   │   └── Infrastructure/
│   │       ├── Cotahist/
│   │       │   ├── Parser.go
│   │       │   └── FileReader.go
│   │       └── Persistence/
│   │           └── QuoteRepositoryImpl.go
│   │
│   ├── Trading/                  # Bounded Context: Compra Consolidada
│   │   ├── Domain/
│   │   │   ├── Entities/
│   │   │   │   ├── MasterAccount.go
│   │   │   │   ├── PurchaseOrder.go
│   │   │   │   └── MasterCustody.go
│   │   │   ├── ValueObjects/
│   │   │   │   ├── StandardLot.go
│   │   │   │   └── OrderQuantity.go
│   │   │   ├── Services/
│   │   │   │   └── PurchaseCalculationService.go
│   │   │   └── Repositories/
│   │   │       └── PurchaseOrderRepository.go
│   │   ├── Application/
│   │   │   ├── Commands/
│   │   │   │   └── ExecuteConsolidatedPurchase.go
│   │   │   └── Services/
│   │   │       └── PurchaseProgramEngine.go
│   │   └── Infrastructure/
│   │       └── Persistence/
│   │           └── PurchaseOrderRepositoryImpl.go
│   │
│   ├── Distribution/             # Bounded Context: Distribuição
│   │   ├── Domain/
│   │   │   ├── Entities/
│   │   │   │   └── Distribution.go
│   │   │   ├── Services/
│   │   │   │   └── DistributionService.go
│   │   │   └── Repositories/
│   │   │       └── DistributionRepository.go
│   │   ├── Application/
│   │   │   ├── Commands/
│   │   │   │   └── DistributeToChildAccounts.go
│   │   │   └── Services/
│   │   │       └── DistributionEngine.go
│   │   └── Infrastructure/
│   │       └── Persistence/
│   │           └── DistributionRepositoryImpl.go
│   │
│   ├── Rebalancing/              # Bounded Context: Rebalanceamento
│   │   ├── Domain/
│   │   │   ├── Services/
│   │   │   │   ├── BasketChangeRebalancingService.go
│   │   │   │   └── ProportionDeviationRebalancingService.go
│   │   │   └── ValueObjects/
│   │   │       └── DeviationThreshold.go
│   │   └── Application/
│   │       └── Services/
│   │           └── RebalancingEngine.go
│   │
│   ├── Tax/                      # Bounded Context: Impostos
│   │   ├── Domain/
│   │   │   ├── ValueObjects/
│   │   │   │   ├── IRDedoDuro.go
│   │   │   │   └── IRProfitTax.go
│   │   │   └── Services/
│   │   │       └── TaxCalculationService.go
│   │   ├── Application/
│   │   │   └── Commands/
│   │   │       └── PublishTaxEvent.go
│   │   └── Infrastructure/
│   │       └── Kafka/
│   │           └── TaxEventPublisher.go
│   │
│   ├── Scheduler/                # Bounded Context: Agendamento
│   │   ├── Domain/
│   │   │   └── ValueObjects/
│   │   │       └── PurchaseSchedule.go
│   │   └── Application/
│   │       └── Services/
│   │           └── PurchaseSchedulerService.go
│   │
│   ├── Infrastructure/           # Infraestrutura compartilhada
│   │   ├── Config/
│   │   │   └── AppConfig.go
│   │   ├── Database/
│   │   │   ├── MySQL/
│   │   │   │   └── Connection.go
│   │   │   └── Migrations/
│   │   ├── Kafka/
│   │   │   ├── Producer.go
│   │   │   └── Consumer.go
│   │   ├── logger/
│   │   │   └── logger.go
│   │   └── server/
│   │       └── server.go
│   │
│   └── Presentation/              # Camada de apresentação
│       ├── API/
│       │   ├── Client/
│       │   │   └── ClientController.go
│       │   ├── Admin/
│       │   │   └── AdminController.go
│       │   ├── Middleware/
│       │   └── Swagger/
│       └── DTOs/
│
├── cotacoes/                     # Arquivos COTAHIST da B3
│
├── tests/
│   ├── Unit/
│   │   ├── Client/
│   │   ├── Portfolio/
│   │   ├── Recommendation/
│   │   ├── MarketData/
│   │   ├── Trading/
│   │   ├── Distribution/
│   │   ├── Rebalancing/
│   │   ├── Tax/
│   │   └── Scheduler/
│   └── Integration/
│       ├── API/
│       └── Kafka/
│
├── go.mod
├── go.sum
└── README.md
```
