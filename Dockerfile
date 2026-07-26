FROM alpine:3.24 AS builder
WORKDIR /plugins
ARG TARGETOS
ARG TARGETARCH
ARG ALIDKMS_VERSION="v0.1.0"
RUN apk update \
    && apk add --no-cache curl \
    && curl -sL -o alidkms-go-kms-wrapping "https://github.com/durianpay/alidkms-go-kms-wrapping/releases/download/${ALIDKMS_VERSION}/alidkms-go-kms-wrapping-${TARGETOS}-${TARGETARCH}"

FROM alpine:3.24
WORKDIR /plugins
COPY --from=builder /plugins/alidkms-go-kms-wrapping .
