FROM golang:1.26.2-alpine

ENV GOTOOLCHAIN=local
WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN go build ./...

CMD ["sh", "-c", "sleep infinity"]
