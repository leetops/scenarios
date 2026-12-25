FROM ghcr.io/leetops/base-linux:1
RUN apt-get update \
    && apt-get install --yes --no-install-recommends nginx-light \
    && rm -rf /var/lib/apt/lists/* /etc/nginx/sites-enabled/default /etc/nginx/sites-available/default
COPY index.html /srv/www/index.html
COPY site.conf /etc/nginx/sites-available/harbor.conf
RUN ln -s ../sites-available/harbor.conf /etc/nginx/sites-enabled/harbor.conf && nginx -t
COPY break.sh /tmp/break.sh
RUN sh /tmp/break.sh && rm /tmp/break.sh
EXPOSE 80
