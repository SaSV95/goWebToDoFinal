FROM golang:1.25.0 AS builder

WORKDIR /usr/src/app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /todo


FROM ubuntu:latest

WORKDIR /app

COPY --from=builder /todo /app/todo
COPY --from=builder /usr/src/app/web /app/web

RUN mkdir -p /data

ENV TODO_DBFILE=/data/scheduler.db
ENV TODO_PORT=7540

EXPOSE 7540

CMD ["/app/todo"]
