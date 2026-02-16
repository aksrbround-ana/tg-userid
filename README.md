# tg-userid

```bash
go mod init tg-userid
go get github.com/gotd/td
go get go.uber.org/zap
go mod tidy
```
```bash
export APP_ID="ваш_api_id"
export APP_HASH="ваш_api_hash"
```
```bash
go run main.go -phone "+79161234567" @username
```

```bash
# Удалите старую версию (если устанавливали через apt)
sudo apt remove golang-go
sudo apt remove gccgo-go

# Скачайте и установите последнюю версию с сайта (пример для amd64)
wget https://go.dev/dl/go1.23.4.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.23.4.linux-amd64.tar.gz
```