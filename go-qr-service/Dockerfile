FROM golang:1.25.4-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o server main.go

FROM alpine:3.20

WORKDIR /app

COPY --from=build /app/server .

ENV PORT=8080

CMD ["./server"]
