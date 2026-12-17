FROM scratch
WORKDIR /orihub
COPY .local/linux/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY .local/linux/orihub /orihub/server
COPY dist /orihub/dist
COPY docs/openapi.yaml /orihub/docs/openapi.yaml
COPY deploy/index.html /orihub/deploy/index.html
COPY licenses /orihub/licenses
USER 65532:65532
ENTRYPOINT ["/orihub/server"]
