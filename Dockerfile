# --- front : Svelte + Vite -> web/dist ---
FROM node:alpine AS front
WORKDIR /web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# --- build : binaire Go statique (SQLite sans CGO) ---
FROM golang:alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=front /web/dist ./web/dist
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /spool .

# --- exécution : yt-dlp + ffmpeg + le binaire (~150 Mo, ~25 Mo de RAM au repos) ---
FROM alpine:3.20
RUN apk add --no-cache ffmpeg python3 ca-certificates \
 && wget -qO /usr/local/bin/yt-dlp https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp \
 && chmod +x /usr/local/bin/yt-dlp
COPY --from=build /spool /usr/local/bin/spool
ENV SPOOL_DATA=/data SPOOL_ADDR=:8484
VOLUME /data
EXPOSE 8484
# yt-dlp se casse quand YouTube change : on le met à jour à chaque démarrage
ENTRYPOINT ["sh", "-c", "yt-dlp -U >/dev/null 2>&1 || true; exec spool"]
