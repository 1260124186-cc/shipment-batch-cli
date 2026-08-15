FROM golang:1.26.2-bookworm

WORKDIR /app
ENV GOTOOLCHAIN=local \
    CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build ./...

ENTRYPOINT ["go", "run", "./cmd/dispatchctl"]
