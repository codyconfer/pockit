# syntax=docker/dockerfile:1
FROM golang:1.26.5-trixie@sha256:f1a132429b98724a904e9b3bdbaed399d8f923203c3e5170e6def66d0a7cc04c AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY cmd ./cmd
COPY data ./data
COPY internal ./internal
COPY integration ./integration
RUN test -z "$(gofmt -l main.go cmd data internal integration)" \
    && go vet ./... \
    && go test ./... \
    && go test -race ./... \
    && go build -trimpath -buildvcs=false -o /out/pockit . \
    && go test -c -tags=integration -o /out/packages.test ./integration

FROM node:24-trixie@sha256:5c6e2e57d7dd6652ce6f087ba0328312059d7c77f93baa8751865dbf103f1acb AS hosts
ARG PI_VERSION=1.5.0
RUN npm install --global "@earendil-works/pi-coding-agent@${PI_VERSION}" \
    && npm cache clean --force

FROM hosts AS integration
COPY --from=build /out/pockit /out/packages.test /usr/local/bin/
COPY integration/pi-discover.mjs /opt/pockit-tests/pi-discover.mjs
ENV PI_MODULE_PATH=/usr/local/lib/node_modules/@earendil-works/pi-coding-agent/dist/index.js \
    PI_SKIP_VERSION_CHECK=1 \
    NO_COLOR=1
RUN useradd --create-home --uid 10001 pockit && mkdir /work && chown pockit:pockit /work
USER pockit
WORKDIR /work
ENTRYPOINT ["/usr/local/bin/packages.test", "-test.v", "-test.timeout=8m"]
