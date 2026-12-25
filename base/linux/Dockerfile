# Base image for the Linux scenarios: Debian with the tools that players expect.
FROM debian:13-slim

RUN apt-get update \
    && apt-get install --yes --no-install-recommends \
        bash-completion \
        bind9-dnsutils \
        ca-certificates \
        curl \
        file \
        iproute2 \
        iputils-ping \
        less \
        lsof \
        nano \
        netcat-openbsd \
        openssl \
        procps \
        psmisc \
        strace \
        tree \
        vim-tiny \
    && rm -rf /var/lib/apt/lists/* \
    && ln -s vi /usr/bin/vim

# A scenario stays open while the player works, even if its service is down.
CMD ["sleep", "infinity"]
