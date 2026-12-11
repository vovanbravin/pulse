FROM golang:1.27.3

WORKDIR /app

COPY go.* .

RUN go mod download

COPY .. .

RUN go build -o pusle-checker ./cmd/main.go

CMD [ "./pusle-checker" ]


