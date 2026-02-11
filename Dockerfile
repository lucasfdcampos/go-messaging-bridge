# Dockerfile multi-stage para otimizar o tamanho da imagem

# Stage 1: Build
FROM golang:1.21-alpine AS builder

# Instala dependências necessárias
RUN apk add --no-cache git make

# Define o diretório de trabalho
WORKDIR /app

# Copia os arquivos de dependências
COPY go.mod go.sum ./

# Download das dependências
RUN go mod download

# Copia o código fonte
COPY . .

# Compila a aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api cmd/api/main.go

# Stage 2: Runtime
FROM alpine:latest

# Instala certificados CA para HTTPS
RUN apk --no-cache add ca-certificates

# Cria usuário não-root
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

# Copia o binário do stage de build
COPY --from=builder /app/api .

# Muda ownership para o usuário não-root
RUN chown -R appuser:appgroup /app

# Usa usuário não-root
USER appuser

# Expõe a porta
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Comando para executar
CMD ["./api"]
