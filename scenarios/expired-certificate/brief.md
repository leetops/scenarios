Since this morning, no client trusts `https://shop.harbor.internal`: they all say that the certificate has expired. The site itself is up.

Certificates are renewed by a job every night, and its log in `/var/log/harbor` has no errors. Make clients trust the shop again. The internal authority is in `/etc/harbor/ca.crt`.
