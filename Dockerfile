# Used by GoReleaser (dockers_v2): the build context holds the prebuilt binary
# per platform under $TARGETPLATFORM/.
FROM --platform=$BUILDPLATFORM alpine:3.25.0 AS certs
RUN apk add --no-cache ca-certificates tzdata

FROM scratch
ARG TARGETPLATFORM
COPY --from=certs /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY LICENSE /usr/share/licenses/cloudflare-dyndns/LICENSE
COPY $TARGETPLATFORM/cloudflare-dyndns /cloudflare-dyndns
USER 65532:65532
ENTRYPOINT ["/cloudflare-dyndns"]
