# --------- Stage 1: Build ---------
    FROM golang:1.26-alpine AS builder

    WORKDIR /app
    
    RUN apk add --no-cache git
    
    COPY go.mod go.sum ./
    RUN go mod download
    
    COPY . .
    
    RUN go build -o app .
    
    # --------- Stage 2: Run ---------
    FROM alpine:latest
    
    WORKDIR /root/
    
    COPY --from=builder /app/app .
    
    EXPOSE 8080
    
    CMD ["./app"]