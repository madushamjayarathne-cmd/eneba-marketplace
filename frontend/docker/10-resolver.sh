#!/bin/sh
# Writes the container's DNS resolver into nginx http context so the upstream host is resolved per request.
ns=$(awk '/^nameserver/ {print $2; exit}' /etc/resolv.conf)
printf 'resolver %s valid=10s;\n' "${ns:-127.0.0.11}" > /etc/nginx/conf.d/00-resolver.conf
