FROM golang:1.26-alpine AS go-build
WORKDIR /app
COPY backend/go.mod ./
COPY backend/cmd ./cmd
COPY backend/internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/api ./cmd/api \
    && CGO_ENABLED=0 go build -trimpath -o /out/calculator ./cmd/calculator

FROM scratch AS api
COPY --from=go-build /out/api /api
USER 65532:65532
ENTRYPOINT ["/api"]

FROM scratch AS calculator
COPY --from=go-build /out/calculator /calculator
USER 65532:65532
ENTRYPOINT ["/calculator"]

FROM node:24-bookworm-slim AS web-build
WORKDIR /app
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/index.html frontend/tsconfig.json frontend/vite.config.ts ./
COPY frontend/src ./src
RUN npm run build

FROM nginx:stable-alpine AS web
COPY docker/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=web-build /app/dist /usr/share/nginx/html
