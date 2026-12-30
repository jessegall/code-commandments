# The scanner as a program of its own: every language's reader beside the binary, for a project mounted read only and a
# memory in /cache. It needs no network. Built by the release from the files it publishes, which stand in dist/.
FROM golang:1.25-alpine AS go

# Debian, as the reader of C# needs its C library. The image of PHP 8.6 comes without mbstring, whose functions a
# project's code calls.
FROM php:8.6-cli
ARG TARGETARCH

COPY bridge/mypy/requirements.txt /tmp/mypy.txt
RUN apt-get update \
    && apt-get install --yes --no-install-recommends libonig-dev nodejs python3 python3-venv \
    && docker-php-ext-install mbstring \
    && rm -rf /var/lib/apt/lists/* \
    && python3 -m venv /opt/mypy \
    && /opt/mypy/bin/pip install --no-cache-dir --requirement /tmp/mypy.txt \
    && rm /tmp/mypy.txt \
    && install -d -o 10001 -g 10001 /cache

# The packages that come with Go, which the types of a Go project lean on.
COPY --from=go /usr/local/go/src /usr/local/go/src
COPY --chmod=0755 dist/roslyn-bridge-linux-${TARGETARCH} /usr/local/bin/roslyn-bridge
COPY --chmod=0755 dist/commandments-linux-${TARGETARCH} /usr/local/bin/commandments

ENV COMMANDMENTS_MYPY_PYTHON=/opt/mypy/bin/python \
    COMMANDMENTS_ROSLYN=/usr/local/bin/roslyn-bridge \
    DOTNET_SYSTEM_GLOBALIZATION_INVARIANT=1 \
    GOROOT=/usr/local/go \
    XDG_CACHE_HOME=/cache \
    HOME=/tmp

USER 10001:10001
ENTRYPOINT []
CMD ["commandments", "--help"]
