FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY . .
RUN go mod tidy && go test ./... && CGO_ENABLED=0 go build -trimpath -o /controller .
FROM alpine:3.22
RUN apk add --no-cache ca-certificates
COPY --from=build /controller /controller
USER 65532:65532
ENTRYPOINT ["/controller"]
