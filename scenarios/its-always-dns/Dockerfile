FROM ghcr.io/leetops/base-linux:1
RUN apt-get update \
    && apt-get install --yes --no-install-recommends dnsmasq-base python3 \
    && rm -rf /var/lib/apt/lists/*
COPY shop.py /opt/shop/shop.py
COPY shop.conf /etc/shop.conf
COPY shop.init /etc/init.d/shop
COPY database.py /opt/database/database.py
COPY dnsmasq.conf /etc/dnsmasq.conf
COPY boot.sh /usr/local/sbin/boot
RUN chmod 755 /etc/init.d/shop /usr/local/sbin/boot
EXPOSE 8080
CMD ["boot"]
