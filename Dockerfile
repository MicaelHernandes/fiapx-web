FROM node:26-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27-alpine AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 web
WORKDIR /srv/app
COPY --from=binary /out/app ./app
COPY --from=assets /src/public ./public
COPY --chown=web:web storage ./storage
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
USER web
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000 LOG_CHANNEL=stderr
EXPOSE 8000
ENTRYPOINT ["docker-entrypoint.sh"]
CMD ["./app"]
