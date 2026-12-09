# Egress proxy for local rollouts: the agent container sits on an internal Docker network with no route out,
# and reaches only the hosts in filter (the model API) through this proxy, like platform rollouts
# (HTTP(S)_PROXY to the model gateway; anything else answers Forbidden).
FROM alpine:3.20
RUN apk add --no-cache tinyproxy
COPY tinyproxy.conf /etc/tinyproxy/tinyproxy.conf
COPY filter /etc/tinyproxy/filter
EXPOSE 8888
CMD ["tinyproxy", "-d", "-c", "/etc/tinyproxy/tinyproxy.conf"]
