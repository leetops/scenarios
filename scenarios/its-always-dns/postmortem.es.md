**Qué pasó.** En una migración anterior alguien añadió `db.harbor.internal` a `/etc/hosts` con una dirección fija, y la entrada se quedó allí. Cuando la base de datos se mudó, el DNS tenía la dirección nueva, pero esta máquina siguió usando la antigua.

**Por qué el DNS parecía estar bien.** `dig` pregunta al servidor DNS e ignora `/etc/hosts`. Los programas usan el orden de `/etc/nsswitch.conf`, donde `files` va antes que `dns`. `getent hosts` sigue el mismo orden que los programas, por eso mostraba la dirección antigua.

**La solución.** Quita la entrada de `/etc/hosts`. En un contenedor ese archivo está montado, así que un editor que lo reemplaza, como `sed -i`, falla: escribe el contenido en el mismo archivo.

**Prevención.** No uses `/etc/hosts` para cambios temporales, o gestiónalo con la misma herramienta que el resto de la máquina, para que las entradas antiguas desaparezcan. Antes de una migración, es mejor bajar el TTL del registro.
