FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /harness ./cmd/harness

FROM gcr.io/distroless/static-debian12:nonroot
USER nonroot:nonroot
WORKDIR /app
COPY --from=builder /harness /harness
ENV PORT=8080 STATELESS_MODE=true ENV=production
EXPOSE 8080
CMD ["/harness"]
