FROM golang:1.24-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o server .

FROM alpine:3.20

WORKDIR /app
COPY --from=build /app/server .

EXPOSE 8080

ENV DATABASE_URL=postgres://app:app@db:5432/pr_assign?sslmode=disable

CMD ["./server"]
