FROM scratch

EXPOSE 8205

COPY profiles-svc-s06 /profiles-svc-s06

USER 65532:65532

ENTRYPOINT ["/profiles-svc-s06"]
