FROM golang:1.25 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/presigned-service ./cmd/server

FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/presigned-service /bin/presigned-service
EXPOSE 8080
ENTRYPOINT ["/bin/presigned-service"]
