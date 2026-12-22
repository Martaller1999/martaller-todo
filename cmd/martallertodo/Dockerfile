FROM golang:1.27.0-bookworm AS martaller
WORKDIR  /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/cmd/martallertodo/exe /app/cmd/martallertodo

FROM alpine:3.24
WORKDIR /app
COPY --from=martaller /app/cmd/martallertodo/exe /app/
COPY --from=martaller /app/public /app/public
ENV PROJECT_ROOT=/app
CMD ["/app/exe"]