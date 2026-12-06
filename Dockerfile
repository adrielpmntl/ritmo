FROM node:26-alpine AS frontend
WORKDIR /frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /ritmo ./cmd/ritmo

FROM alpine:3.23
WORKDIR /app
COPY --from=backend /ritmo ./ritmo
COPY backend/internal/banco/migracoes ./migracoes
COPY --from=frontend /frontend/dist ./web
EXPOSE 8080
CMD ["./ritmo"]
