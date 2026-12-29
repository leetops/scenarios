**Qué pasó.** Durante la limpieza, alguien cambió `DATABASE_URL` por `DATABASE_URI` en el ConfigMap `payments-settings`. El programa necesita el primer nombre, así que terminaba apenas arrancaba. Kubernetes lo volvía a iniciar, cada vez tras una espera más larga. Esa espera es `CrashLoopBackOff`.

**Cómo verlo.** `CrashLoopBackOff` solo dice que el contenedor termina una y otra vez. El motivo está en `kubectl logs`, y en `kubectl logs --previous` cuando el intento nuevo todavía no dijo nada. `kubectl describe pod` muestra el código de salida: 1 es un error del programa, y 137 con `OOMKilled` es falta de memoria.

**La solución.** Devuelve al ajuste su nombre correcto y ejecuta `kubectl rollout restart`. Un contenedor en marcha no vuelve a leer un ConfigMap que usa como variables de entorno.

**Prevención.** Nombra los ajustes obligatorios uno por uno con `configMapKeyRef`, para que Kubernetes no inicie un pod sin ellos y diga cuál falta. Incluye el ConfigMap en la misma revisión y despliegue que el código que lo lee.
