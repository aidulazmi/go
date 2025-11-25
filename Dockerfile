# Stage build
FROM golang:1.22-alpine AS builder

WORKDIR /app

# copy go.mod & go.sum dulu supaya cache dependency
COPY go.mod ./
RUN go mod download

# copy source code
COPY . .

# build binary
RUN go build -o warehouse-api .

# Stage run
FROM alpine:3.18

WORKDIR /app

# copy binary dari stage builder
COPY --from=builder /app/warehouse-api .

# port yang dipakai aplikasi
EXPOSE 8080

# jalankan app
CMD ["./warehouse-api"]
