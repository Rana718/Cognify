FROM golang:1.26-bookworm AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/api    ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/worker ./cmd/worker


FROM debian:12-slim AS api

COPY --from=builder /bin/api /api

EXPOSE 8080

ENTRYPOINT ["/api"]


FROM python:3.13-slim-bookworm AS worker

WORKDIR /app

COPY requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt

COPY scripts/pdf_extractor.py ./scripts/pdf_extractor.py

COPY --from=builder /bin/worker /app/worker

ENTRYPOINT ["/app/worker"]
