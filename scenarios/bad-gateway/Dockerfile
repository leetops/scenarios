FROM ghcr.io/leetops/base-linux:1
RUN apt-get update \
    && apt-get install --yes --no-install-recommends nginx-light python3 \
    && rm -rf /var/lib/apt/lists/* /etc/nginx/sites-enabled/default /etc/nginx/sites-available/default
COPY shop.py /opt/shop/shop.py
COPY shop.conf /etc/shop.conf
COPY shop.init /etc/init.d/shop
COPY site.conf /etc/nginx/sites-available/harbor.conf
COPY boot.sh /usr/local/sbin/boot
COPY break.sh /tmp/break.sh
RUN chmod 755 /etc/init.d/shop /usr/local/sbin/boot \
    && ln -s ../sites-available/harbor.conf /etc/nginx/sites-enabled/harbor.conf \
    && nginx -t \
    && sh /tmp/break.sh && rm /tmp/break.sh
EXPOSE 80
CMD ["boot"]
