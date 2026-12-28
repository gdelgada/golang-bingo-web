FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
	go build -trimpath -ldflags="-s -w" -o /bingo .

# No shell or package manager, and an unprivileged user
FROM gcr.io/distroless/static-debian13:nonroot
COPY LICENSE THIRD_PARTY_LICENSES.txt /
COPY --from=build /bingo /bingo
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/bingo", "-healthcheck"]
ENTRYPOINT ["/bingo"]
