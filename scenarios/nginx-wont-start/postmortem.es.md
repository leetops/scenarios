**Qué pasó.** Un cambio en `/etc/nginx/sites-available/harbor.conf` quitó el punto y coma después de `root /srv/www`. Nginx leyó la línea siguiente como parte de la misma directiva, encontró demasiados argumentos y no quiso arrancar.

**Por qué el error parecía otro.** Nginx muestra la línea donde termina la directiva, no donde empieza. El punto y coma que faltaba estaba una línea antes.

**La solución.** Vuelve a poner el punto y coma, compruébalo con `nginx -t` e inicia el servicio con `service nginx start`.

**Por qué se cayó.** Si una recarga falla, un Nginx en marcha conserva la configuración anterior. Un reinicio, en cambio, primero detiene el servicio. El error solo hace daño si nadie lo prueba antes.

**Prevención.** Ejecuta `nginx -t` antes de cada recarga o reinicio, y prefiere `reload` a `restart`. Mejor aún: que el despliegue haga las dos cosas y se detenga si la prueba falla.
