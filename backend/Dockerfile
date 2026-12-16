FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
# Pasta das fotos dos documentos, já do usuário nonroot (o volume herda o dono).
RUN mkdir -p /out/dados/arquivos

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
COPY --from=build --chown=65532:65532 /out/dados /dados
EXPOSE 8000
ENTRYPOINT ["/api"]
