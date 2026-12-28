**What happened.** The nightly job renewed the certificate and saved it in `/etc/harbor/tls`, but nobody told Nginx. A web server reads its certificates when it starts or reloads, so it kept sending the old one until it expired.

**How to see it.** The certificate on disk and the one that the server sends are different things. Compare them:

```
openssl x509 -noout -dates -in /etc/harbor/tls/shop.crt
openssl s_client -connect 127.0.0.1:443 </dev/null | openssl x509 -noout -dates
```

**The fix.** Load the new certificate without closing connections: `service nginx reload`.

**Prevention.** Make the renewal job reload the server when it finishes. Watch the certificate that clients receive, not the file on disk, and set an alert some weeks before it expires.
