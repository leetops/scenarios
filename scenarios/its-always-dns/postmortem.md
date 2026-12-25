**What happened.** During an earlier migration someone added `db.harbor.internal` to `/etc/hosts` with a fixed address, and the entry stayed there. When the database moved, the DNS had the new address, but this machine kept using the old one.

**Why DNS looked fine.** `dig` asks the DNS server and ignores `/etc/hosts`. Programs use the order in `/etc/nsswitch.conf`, where `files` comes before `dns`. `getent hosts` follows the same order as the programs, so it showed the old address.

**The fix.** Remove the entry from `/etc/hosts`. In a container that file is mounted, so an editor that replaces the file, like `sed -i`, fails: write the content in place instead.

**Prevention.** Do not use `/etc/hosts` for temporary changes, or manage it with the same tool as the rest of the machine, so that old entries disappear. Lower the TTL of the record before a migration instead.
