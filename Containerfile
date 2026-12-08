# ============================================================================
# Coffeeshop — multi-stage build
#
# Target:
#   dev   → toolchain lengkap + hot reload (air). Dipakai compose.
#   prod  → distroless, ~15 MB, tanpa shell. Dipakai CI/CD.
#
#   docker build --target dev  -t coffeeshop-api:dev  .
#   docker build --target prod -t coffeeshop-api:prod .
#
# Docker memakai file ini lewat `dockerfile: Containerfile` di compose,
# atau `docker build -f Containerfile`.
# ============================================================================

# ============================================================================
# BASE — setelan yang dipakai semua stage turunannya.
# ============================================================================
FROM docker.io/library/golang:1.27-alpine AS base

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOTOOLCHAIN=local \
    GOFLAGS=-buildvcs=false

# git dibutuhkan `go mod download` untuk sebagian dependensi.
# tzdata dibutuhkan APP_TIMEZONE=Asia/Jakarta saat format invoice.
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /src


# ============================================================================
# DEPS — layer terpisah supaya `go mod download` di-cache selama
# go.mod/go.sum tidak berubah. Ubah kode aplikasi tidak akan memicu
# download ulang dependensi.
# ============================================================================
FROM base AS deps

COPY go.mod go.sum ./
RUN go mod download


# ============================================================================
# DEV — dipakai compose untuk development.
#
# Source TIDAK di-COPY ke sini; compose me-mount direktori repo ke /src.
# Jadi ubah kode langsung terbaca tanpa rebuild image.
#
# air memantau perubahan file dan otomatis rebuild + restart binary.
# ============================================================================
FROM deps AS dev

RUN go install github.com/air-verse/air@latest

EXPOSE 8080

CMD ["air", "-c", ".air.toml"]


# ============================================================================
# BUILDER — kompilasi binary untuk production.
# ============================================================================
FROM deps AS builder

COPY . .

RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api && \
    go build -trimpath -ldflags="-s -w" -o /out/migration ./cmd/migration


# ============================================================================
# PROD — image akhir. Distroless static: tidak ada shell, tidak ada package
# manager, sudah membawa ca-certificates (wajib untuk panggilan HTTPS ke
# Midtrans) dan tzdata.
# ============================================================================
FROM gcr.io/distroless/static-debian12:nonroot AS prod

ENV TZ=Asia/Jakarta

COPY --from=builder /out/api /api
COPY --from=builder /out/migration /migration

# PENTING: migration runner membaca file .sql dari disk saat runtime, jadi
# file-file itu harus ikut masuk image. Sesuaikan path di bawah dengan
# lokasi migrasi di repo-mu, lalu hapus tanda komentar.
# Alternatif yang lebih rapi: go:embed file .sql ke dalam binary, sehingga
# baris ini tidak diperlukan sama sekali.
#
# COPY --from=builder /src/database/migrations /migrations

USER nonroot:nonroot
EXPOSE 8080

ENTRYPOINT ["/api"]