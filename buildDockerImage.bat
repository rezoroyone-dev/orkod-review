docker compose down --remove-orphans app

:: Build: dev
:: Linux/macOS
set GOOS=linux
set GOARCH=amd64
go build -C src/phealing/ -ldflags="-s -w" -trimpath -o bin/PranicServer main.go

docker compose up -d