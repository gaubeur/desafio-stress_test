# Usa a imagem oficial do Go para construir a aplicação
FROM golang:latest AS builder

# Define o diretório de trabalho dentro do contêiner
WORKDIR /app

# Copia os arquivos de código do seu projeto para o diretório de trabalho
# O '.' antes de '.' significa copiar tudo do diretório atual
COPY . .

# Baixa as dependências do módulo e constrói o executável.
# CGO_ENABLED=0 garante que o binário seja estático e não dependa de bibliotecas C.
# GOOS=linux garante que o binário seja compilado para Linux, independentemente do seu sistema operacional.
RUN go mod tidy
RUN CGO_ENABLED=0 go build -o server .

# Usa uma imagem "scratch" (muito pequena) para o executável final
# Isso inclui apenas o binário e dependências essenciais, tornando a imagem final minúscula.
FROM scratch

# Copia o certificado raiz (necessário para HTTPS)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copia o executável compilado do builder stage para a imagem final
COPY --from=builder /app/server /server

# Define o ponto de entrada da aplicação.
# Quando o contêiner iniciar, ele executará este comando.
ENTRYPOINT ["/server"]