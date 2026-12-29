# The cluster of the Kubernetes scenarios: k3s in one container. It is the only
# image that LeetOps runs with privileges, so nothing from an author goes here.

# The images that the pods can use, so that playing needs no network.
FROM debian:13-slim AS images
RUN apt-get update \
    && apt-get install --yes --no-install-recommends ca-certificates skopeo \
    && mkdir /images
RUN for image in \
        rancher/mirrored-coredns-coredns:1.15.0 \
        rancher/mirrored-pause:3.10.2 \
        busybox:1.38 \
        nginx:1.31.11-alpine; \
    do \
        skopeo copy --quiet "docker://docker.io/$image" \
            "docker-archive:/images/$(echo "$image" | tr /: --).tar:docker.io/$(echo "$image" | sed '/\//!s,^,library/,')" || exit 1; \
    done

FROM rancher/k3s:v1.36.8-k3s1
COPY --from=images /images /var/lib/rancher/k3s/agent/images
COPY config.yaml /etc/rancher/k3s/config.yaml
COPY admission.yaml /etc/leetops/admission.yaml
COPY --chmod=755 leetops-open /bin/leetops-open
CMD ["server"]
