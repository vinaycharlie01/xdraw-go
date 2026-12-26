# The backend in one image. docker-compose.yml runs it with a database; without
# one:
#
#   docker build -t xdraw .
#   docker run -p 3002:3002 -v xdraw-data:/data xdraw
FROM --platform=${BUILDPLATFORM} golang:1.27 AS server

WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags "-s -w" -o /out/xdraw-server ./cmd/xdraw-server \
    && mkdir /out/data

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=server /out/xdraw-server /
COPY --from=server --chown=nonroot:nonroot /out/data /data
VOLUME /data
EXPOSE 3002
ENTRYPOINT ["/xdraw-server", "-addr", ":3002", "-data", "/data"]
