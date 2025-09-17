# --- Tahap 1: Build ---
# Menggunakan image Go resmi sebagai builder
FROM golang:1.21-alpine AS builder

# Set direktori kerja di dalam container
WORKDIR /app

# Copy file go.mod dan go.sum terlebih dahulu untuk caching dependensi
COPY go.mod go.sum ./
RUN go mod download

# Copy sisa source code
COPY . .

# Compile aplikasi Go.
# CGO_ENABLED=0 untuk build statis, -o /app/server untuk output binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

# --- Tahap 2: Run ---
# Menggunakan image minimalis (distroless) untuk keamanan & ukuran kecil
FROM gcr.io/distroless/static-debian11

# Set direktori kerja
WORKDIR /app

# Copy binary yang sudah di-compile dari tahap builder
COPY --from=builder /app/server .

# Expose port yang digunakan aplikasi
EXPOSE 8080

# Perintah untuk menjalankan aplikasi saat container dimulai
CMD ["/app/server"]