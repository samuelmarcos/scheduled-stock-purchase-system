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

## Arquitetura DDD

O projeto foi desenvolvido utilizando **Domain-Driven Design (DDD)**, uma abordagem que coloca o domínio de negócio no centro do design e organiza o código em camadas bem definidas. O DDD ajuda a manter a complexidade sob controle, facilita a evolução do sistema e torna as regras de negócio explícitas e testáveis.

### Bounded Contexts

O sistema é dividido em **Bounded Contexts** (contextos delimitados), cada um com sua própria linguagem ubíqua e responsabilidades:

| Contexto | Responsabilidade |
|----------|------------------|
| **Client** | Adesão, saída e alteração de aporte do cliente |
| **Portfolio** | Custódia, posições e carteira do cliente |
| **Recommendation** | Cesta Top Five e composição de ativos |
| **MarketData** | Cotações (COTAHIST da B3) |
| **Trading** | Motor de compra consolidada |
| **Distribution** | Distribuição proporcional para contas filhote |
| **Rebalancing** | Rebalanceamento da carteira |
| **Tax** | IR dedo-duro, IR sobre vendas e eventos fiscais |
| **Scheduler** | Agendamento (dias 5, 15 e 25) |

### Camadas da Arquitetura

| Camada | Função |
|--------|--------|
| **Domain** | Contém as entidades, value objects, repositórios (interfaces) e regras de negócio puras. É o coração do sistema — não depende de frameworks ou infraestrutura. |
| **Application** | Orquestra os casos de uso. Contém Commands (ações que alteram estado), Queries (leituras), UseCases (fluxos executados pelo usuário) e DTOs. Coordena o Domain e a Infrastructure. |
| **Infrastructure** | Implementações concretas: persistência (MySQL), mensageria (Kafka), parser COTAHIST, servidor HTTP, router. Aqui ficam os detalhes técnicos. |
| **Presentation** | Camada de entrada: controllers HTTP, adaptadores que expõem a API REST. Traduz requisições em chamadas à Application. |

### SharedKernel

O **SharedKernel** agrupa conceitos compartilhados entre contextos (Money, Percentage, Ticker, Entity base, erros de domínio), evitando duplicação e mantendo consistência.

### UseCases

As ações executadas pelo usuário são modeladas como **UseCases** (pastas `UseCases/` e sufixo `*UseCase.go`), deixando explícito que representam fluxos de aplicação iniciados por interação do usuário.

---

## Estrutura do Projeto

O código está organizado na pasta `internal/`:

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
│   │   │   ├── UseCases/
│   │   │   │   └── PortfolioValuationUseCase.go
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
│   │   │   ├── UseCases/
│   │   │   │   └── QuoteUseCase.go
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
│   │   │   ├── UseCases/
│   │   │   │   └── PurchaseCalculationUseCase.go
│   │   │   └── Repositories/
│   │   │       └── PurchaseOrderRepository.go
│   │   ├── Application/
│   │   │   ├── Commands/
│   │   │   │   └── ExecuteConsolidatedPurchase.go
│   │   │   └── UseCases/
│   │   │       └── PurchaseProgramEngine.go
│   │   └── Infrastructure/
│   │       └── Persistence/
│   │           └── PurchaseOrderRepositoryImpl.go
│   │
│   ├── Distribution/             # Bounded Context: Distribuição
│   │   ├── Domain/
│   │   │   ├── Entities/
│   │   │   │   └── Distribution.go
│   │   │   ├── UseCases/
│   │   │   │   └── DistributionUseCase.go
│   │   │   └── Repositories/
│   │   │       └── DistributionRepository.go
│   │   ├── Application/
│   │   │   ├── Commands/
│   │   │   │   └── DistributeToChildAccounts.go
│   │   │   └── UseCases/
│   │   │       └── DistributionEngine.go
│   │   └── Infrastructure/
│   │       └── Persistence/
│   │           └── DistributionRepositoryImpl.go
│   │
│   ├── Rebalancing/              # Bounded Context: Rebalanceamento
│   │   ├── Domain/
│   │   │   ├── UseCases/
│   │   │   │   ├── BasketChangeRebalancingUseCase.go
│   │   │   │   └── ProportionDeviationRebalancingUseCase.go
│   │   │   └── ValueObjects/
│   │   │       └── DeviationThreshold.go
│   │   └── Application/
│   │       └── UseCases/
│   │           └── RebalancingEngine.go
│   │
│   ├── Tax/                      # Bounded Context: Impostos
│   │   ├── Domain/
│   │   │   ├── ValueObjects/
│   │   │   │   ├── IRDedoDuro.go
│   │   │   │   └── IRProfitTax.go
│   │   │   └── UseCases/
│   │   │       └── TaxCalculationUseCase.go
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
│   │       └── UseCases/
│   │           └── PurchaseSchedulerUseCase.go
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
│   │   ├── router/
│   │   │   └── router.go
│   │   └── server/
│   │       └── server.go
│   │
│   └── Presentation/              # Camada de apresentação
│       └── API/
│           ├── Client/
│           │   ├── ClientController.go
│           │   └── quote_adapter.go
│           ├── Admin/
│           │   └── AdminController.go
│           └── Motor/
│               └── MotorController.go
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
