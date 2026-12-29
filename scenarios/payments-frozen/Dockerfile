FROM ghcr.io/leetops/base-linux:1
ENV LANG=C.UTF-8 PGDATABASE=shop
RUN apt-get update \
    && apt-get install --yes --no-install-recommends postgresql \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system checkout \
    && useradd --system report
COPY shop.sql /tmp/shop.sql
RUN service postgresql start \
    && runuser -u postgres -- createuser --superuser root \
    && createdb shop \
    && psql --set ON_ERROR_STOP=1 --file /tmp/shop.sql \
    && service postgresql stop \
    && rm /tmp/shop.sql
COPY boot.sh /usr/local/sbin/boot
RUN chmod 755 /usr/local/sbin/boot
CMD ["boot"]
