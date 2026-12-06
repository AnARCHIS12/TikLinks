# Image Go. Contexte de construction : la racine du dépôt.
#   docker build -f docker/Dockerfile -t tiklinks .
FROM node:22-alpine AS web
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.27-alpine AS builder
# go-sqlite3 est un module CGO : il faut un compilateur C.
RUN apk add --no-cache gcc musl-dev
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=web /src/backend/web/dist ./web/dist
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /tiklinks ./cmd/tiklinks

FROM alpine:3.23
RUN apk --no-cache add ca-certificates && mkdir /data && chown 82:82 /data
WORKDIR /app
COPY --from=builder /tiklinks .
COPY assets/ ./assets
# Même identifiant que www-data dans l'image PHP : le volume existant reste lisible.
USER 82:82
EXPOSE 4242
CMD ["./tiklinks"]
