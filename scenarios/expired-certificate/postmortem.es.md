**Qué pasó.** El proceso nocturno renovó el certificado y lo guardó en `/etc/harbor/tls`, pero nadie avisó a Nginx. Un servidor web lee sus certificados cuando arranca o se recarga, así que siguió enviando el antiguo hasta que caducó.

**Cómo verlo.** El certificado del disco y el que envía el servidor son cosas distintas. Compáralos:

```
openssl x509 -noout -dates -in /etc/harbor/tls/shop.crt
openssl s_client -connect 127.0.0.1:443 </dev/null | openssl x509 -noout -dates
```

**La solución.** Carga el certificado nuevo sin cerrar conexiones: `service nginx reload`.

**Prevención.** Haz que el proceso de renovación recargue el servidor al terminar. Vigila el certificado que reciben los clientes, no el archivo del disco, y crea una alerta algunas semanas antes de que caduque.
