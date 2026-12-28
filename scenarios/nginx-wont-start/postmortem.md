**What happened.** A change in `/etc/nginx/sites-available/harbor.conf` removed the semicolon after `root /srv/www`. Nginx read the next line as part of the same directive, found too many arguments and refused to start.

**Why the error looked wrong.** Nginx reports the line where the directive ends, not the one where it starts. The missing semicolon was one line above.

**The fix.** Put the semicolon back, check it with `nginx -t` and start the service with `service nginx start`.

**Why it went down.** A running Nginx keeps its old configuration when a reload fails, but a restart stops the service first. The mistake only hurts when nobody tests it before.

**Prevention.** Run `nginx -t` before every reload or restart, and prefer `reload` to `restart`. Better still, let the deploy do both and stop when the test fails.
