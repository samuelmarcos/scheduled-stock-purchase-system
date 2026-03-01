export $(cat .env | xargs)
go build -o scheduled-stock-purchase-system cmd/main.go
./scheduled-stock-purchase-system