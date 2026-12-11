FROM golang:latest

WORKDIR /app

COPY go.* .

RUN go mod download

COPY .. .

RUN go build -o pulse-scheduler ./cmd/main.go

CMD [ "./pulse-scheduler" ]
