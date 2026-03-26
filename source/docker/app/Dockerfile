FROM golang:1.24.13-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /out/xdp47-demoapp ./cmd/demoapp

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/xdp47-demoapp /usr/local/bin/xdp47-demoapp
ENV APP_STATE_DIR=/var/lib/xdp47
EXPOSE 9090
CMD ["xdp47-demoapp"]
