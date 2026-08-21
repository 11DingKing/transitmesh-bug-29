FROM golang:1.26 AS builder
ENV GOTOOLCHAIN=local
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /transitmesh ./cmd/transitmesh
RUN CGO_ENABLED=0 go build -o /transitmeshctl ./cmd/transitmeshctl

FROM golang:1.26
COPY --from=builder /transitmesh /transitmesh
COPY --from=builder /transitmeshctl /transitmeshctl
EXPOSE 56058
ENTRYPOINT ["/transitmesh"]
