# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/calculator ./cmd/calculator

# Minimal runtime: no shell, runs as non-root.
FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/calculator /calculator
ENV PORT=8080
EXPOSE 8080
USER nonroot:nonroot
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/calculator", "-healthcheck"]
ENTRYPOINT ["/calculator"]
