FROM golang:latest

WORKDIR /app

COPY . .

RUN go build -o server ./cmd/web

CMD ./server
