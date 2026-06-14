# multi-stage Dockerfile for building the Go server

FROM golang:1.26 AS builder
WORKDIR /src

# download deps
COPY go.mod go.sum ./
RUN go mod download

# copy source
COPY . .

# build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /app/server ./cmd/server

# final image
FROM gcr.io/distroless/static-debian11
COPY --from=builder /app/server /usr/local/bin/server

EXPOSE 3000
USER nonroot
ENTRYPOINT ["/usr/local/bin/server"]
