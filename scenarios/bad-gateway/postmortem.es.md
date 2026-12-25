**Qué pasó.** El despliegue movió la tienda del puerto 8000 al 8800 en `/etc/shop.conf`. Nginx siguió enviando las peticiones al puerto 8000, donde nadie escucha, y respondió `502 Bad Gateway`.

**Cómo verlo.** `/var/log/nginx/error.log` dice `connect() failed (111: Connection refused)` con la dirección que intentó usar, y `ss -ltnp` muestra dónde escucha la tienda en realidad.

**La solución.** Usa el mismo puerto en los dos lados. Cambiar `proxy_pass` y ejecutar `service nginx reload` lo arregla sin detener el servidor web.

**Prevención.** Guarda el puerto en un solo lugar y genera los dos archivos a partir de él. Después de cada despliegue, comprueba la página a través del proxy, no solo la aplicación.
