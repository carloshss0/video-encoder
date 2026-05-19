FROM golang:1.22-alpine
ENV BENTO4_BIN="/opt/bento4/bin"
ENV PATH="/opt/bento4/bin:/usr/local/go/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"

# FFMPEG
RUN apk add --update ffmpeg bash make

# Install Bento
WORKDIR /tmp/bento4
# Install Bento4 (prebuilt SDK, no source compile)
WORKDIR /tmp/bento4
ENV BENTO4_BASE_URL="https://www.bok.net/Bento4/binaries" \
    BENTO4_VERSION="1-6-0-641" \
    BENTO4_ARCHIVE="Bento4-SDK-1-6-0-641.x86_64-unknown-linux.zip" \
    BENTO4_SHA256="d48dc6b164941212e5614237b4d9aeff81d4d111ee8b1508892764078a0870e8" \
    BENTO4_PATH="/opt/bento4"

RUN apk add --no-cache unzip wget && \
    wget -q "${BENTO4_BASE_URL}/${BENTO4_ARCHIVE}" -O bento4.zip && \
    echo "${BENTO4_SHA256}  bento4.zip" | sha256sum -c - && \
    unzip -q bento4.zip && \
    mkdir -p "${BENTO4_PATH}" && \
    cp -R Bento4-SDK-${BENTO4_VERSION}.x86_64-unknown-linux/bin "${BENTO4_PATH}/bin" && \
    rm -rf /tmp/bento4

WORKDIR /go/src

ENTRYPOINT ["tail", "-f", "/dev/null"]