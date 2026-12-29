**What happened.** During the tidy-up, someone renamed `DATABASE_URL` to `DATABASE_URI` in the ConfigMap `payments-settings`. The program needs the first name, so it ended as soon as it started. Kubernetes started it again, each time after a longer wait. That wait is `CrashLoopBackOff`.

**How to see it.** `CrashLoopBackOff` only says that the container keeps ending. The reason is in `kubectl logs`, and in `kubectl logs --previous` when the new attempt has not said anything yet. `kubectl describe pod` shows the exit code: 1 is an error of the program, and 137 with `OOMKilled` is a lack of memory.

**The fix.** Give the setting its right name and run `kubectl rollout restart`. A running container does not read a ConfigMap again when it is used as environment variables.

**Prevention.** Name the required settings one by one with `configMapKeyRef`, so that Kubernetes refuses to start a pod without them and says which one is missing. Add the ConfigMap to the same review and release as the code that reads it.
