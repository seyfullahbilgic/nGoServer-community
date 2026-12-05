# nGoServer magnus (DB proxy) — Faz 3 iskeleti
FROM golang:1.21-bookworm AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o /out/magnus ./cmd/magnus

FROM debian:bookworm-slim
COPY --from=build /out/magnus /usr/local/bin/magnus
ENTRYPOINT ["/usr/local/bin/magnus"]
