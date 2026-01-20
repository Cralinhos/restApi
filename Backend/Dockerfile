FROM golang:1.25.5

# diretório do arquivo de trabalho
WORKDIR /go/src/app

# Copia o código fonte
COPY . .

# mostra a rota
EXPOSE 8000

# builda o app go
RUN go build -o main cmd/main.go

# roda o executavel
CMD ["./main"]

# Basicamente coloca instrução que gera uma imagem dessa aplicação

# para gera a imagem da api, abra o terminal e digite:
  # docker build -t (nome da imagem com tudo minusculo) .