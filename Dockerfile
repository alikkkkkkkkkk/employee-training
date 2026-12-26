FROM node:22-bookworm-slim AS ui
WORKDIR /ui
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ .
RUN npm run build

FROM golang:1.26-bookworm AS backend
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN go build -o /training ./cmd/employee-training

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends poppler-utils && rm -rf /var/lib/apt/lists/* && mkdir /data && chown 10001 /data
WORKDIR /srv
COPY --from=ui /ui/dist frontend/dist
COPY --from=backend /training /srv/training
USER 10001
ENTRYPOINT ["/srv/training", "-db", "/data/platform.db", "-addr", "0.0.0.0:8080"]
