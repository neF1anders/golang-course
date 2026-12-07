FROM golang:1.26 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

ARG SERVICE
COPY platform platform
COPY proto proto
COPY contracts contracts
COPY ${SERVICE} ${SERVICE}
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./${SERVICE}/cmd/app \
    && if [ -d ${SERVICE}/db/migrations ]; then mkdir -p /out/db && cp -r ${SERVICE}/db/migrations /out/db/; fi

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/ /
ENTRYPOINT ["/app", "-config", "/config.yaml"]
