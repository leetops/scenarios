# Base image for the Kubernetes scenarios: the terminal of the player. The
# cluster runs in another container, from base/cluster.
FROM rancher/kubectl:v1.36.2 AS kubectl

FROM ghcr.io/leetops/base-linux:1
COPY --from=kubectl /bin/kubectl /usr/local/bin/kubectl
RUN printf '%s\n' \
    '. /etc/bash_completion' \
    '. <(kubectl completion bash)' \
    'alias k=kubectl' \
    'complete -o default -F __start_kubectl k' >> /root/.bashrc
