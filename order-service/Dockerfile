# Gunakan image Golang 1.25 sebagai base
FROM golang:1.25-alpine

# Install bash untuk wait-for-it.sh
RUN apk add --no-cache bash

# Set working directory
WORKDIR /usr/src/app

# Copy file go.mod dan go.sum terlebih dahulu untuk caching dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy seluruh kode aplikasi ke dalam container
COPY . .

# Salin file wait-for-it.sh ke dalam container
COPY wait-for-it.sh /usr/local/bin/wait-for-it
RUN chmod +x /usr/local/bin/wait-for-it

# Salin start script
COPY start.sh /usr/local/bin/start.sh
RUN chmod +x /usr/local/bin/start.sh

# Build aplikasi Go
RUN go build -o /usr/src/app/order-service

# Expose port yang akan digunakan aplikasi
EXPOSE 8080

# Perintah untuk menjalankan aplikasi menggunakan start script
CMD ["/usr/local/bin/start.sh"]