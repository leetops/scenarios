FROM ghcr.io/leetops/base-linux:1
RUN apt-get update \
    && apt-get install --yes --no-install-recommends python3 \
    && rm -rf /var/lib/apt/lists/*
COPY orders.py /opt/orders/orders.py
COPY orders.init /etc/init.d/orders
COPY boot.sh /usr/local/sbin/boot
RUN chmod 755 /etc/init.d/orders /usr/local/sbin/boot
EXPOSE 8080
CMD ["boot"]
