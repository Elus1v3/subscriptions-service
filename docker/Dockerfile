FROM golang:1.25.5-bookworm AS build

RUN apt-get update && apt-get install -y git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/main.go


FROM debian:bookworm

RUN apt-get update && apt-get install -y ca-certificates

WORKDIR /root/

COPY --from=build /app/main .

COPY .env ./

EXPOSE 8081

CMD ["./main"]
