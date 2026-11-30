FROM golang:1.26.9-alpine3.22 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/eudi-conformance-evidence .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates \
    && addgroup --system app \
    && adduser --system --ingroup app app

WORKDIR /app

COPY --from=build /out/eudi-conformance-evidence ./eudi-conformance-evidence

USER app

EXPOSE 8080

ENTRYPOINT ["/app/eudi-conformance-evidence"]
CMD ["web", "--addr", ":8080"]
