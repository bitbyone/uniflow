# syntax=docker/dockerfile:1
FROM scratch
COPY defaults/ /opt/uniflow/defaults/
COPY --chmod=0755 bin/ /usr/local/bin/
