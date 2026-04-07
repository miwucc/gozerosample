FROM scratch
WORKDIR /app

# 这里直接复制“宿主机构建好的静态二进制”，避免教学环境受镜像源限制。
COPY .dist/spec12-job /app/spec12-job
COPY job/spec12/etc/spec12-job.yaml /app/etc/spec12-job.yaml

USER 65532:65532
ENTRYPOINT ["/app/spec12-job"]
