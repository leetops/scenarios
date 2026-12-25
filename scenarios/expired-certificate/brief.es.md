Desde esta mañana, ningún cliente confía en `https://shop.harbor.internal`: todos dicen que el certificado ha caducado. El sitio funciona.

Un proceso renueva los certificados cada noche, y su registro en `/var/log/harbor` no tiene errores. Haz que los clientes vuelvan a confiar en la tienda. La autoridad interna está en `/etc/harbor/ca.crt`.
