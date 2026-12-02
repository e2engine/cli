FROM scratch
COPY --from=alpine:3.24.4@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

ARG TARGETPLATFORM

LABEL org.opencontainers.image.source="https://github.com/e2engine/cli"
LABEL org.opencontainers.image.description="Declarative end-to-end testing and service mocking for distributed systems."
LABEL org.opencontainers.image.licenses="Apache-2.0"

COPY ${TARGETPLATFORM}/e2engine /usr/bin/e2engine

ENTRYPOINT ["/usr/bin/e2engine"]