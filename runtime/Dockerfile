FROM python:3.10-slim-trixie
RUN sed -i 's|http://deb.debian.org|https://deb.debian.org|g' /etc/apt/sources.list.d/debian.sources \
 && apt-get update \
 && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    nginx-light postgresql-17 postgresql-client-17 sqlite3 python3 gunicorn \
    procps psmisc lsof vim-tiny nano less file curl iproute2 netcat-openbsd jq \
    openssh-client openssl openjdk-21-jdk-headless bind9-dnsutils dnsmasq-base \
 && rm -rf /var/lib/apt/lists/* /var/lib/postgresql/17/main \
 && useradd --uid 1000 -d /tmp -M learner
ENV HOME=/tmp
WORKDIR /tmp
USER 1000:1000
