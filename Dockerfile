FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /vk-notify .

FROM gcr.io/distroless/static-debian12
COPY --from=build /vk-notify /vk-notify
ENTRYPOINT ["/vk-notify"]
