**Qué pasó.** El registro del servicio de pedidos creció hasta llenar el disco de datos. Al borrarlo desapareció su nombre, pero el servicio seguía con el archivo abierto, así que el sistema conservó su contenido y su espacio.

**Cómo verlo.** `df` mostraba un disco lleno y `du` no encontraba casi nada. `lsof +L1` muestra los archivos abiertos sin nombre y el proceso que los tiene.

**La solución.** Cierra el archivo reiniciando el servicio: `service orders restart`. Si no se puede reiniciar, vacía el archivo a través del proceso: `truncate -s 0 /proc/<pid>/fd/<número>`.

**Prevención.** Rota los registros con un límite de tamaño y crea una alerta antes de que el disco se llene. Si necesitas espacio con urgencia, vacía el registro en uso en lugar de borrarlo.
