FROM scratch

EXPOSE 8216

COPY tasks-svc-s06 /tasks-svc-s06

USER 65532:65532

ENTRYPOINT ["/tasks-svc-s06"]
