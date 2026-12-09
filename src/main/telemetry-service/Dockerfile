FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 go build -o /telemetry-service ./cmd

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /telemetry-service /telemetry-service
EXPOSE 8085
ENTRYPOINT ["/telemetry-service"]
