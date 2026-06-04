FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/library/node:20 AS ui
WORKDIR /rttys-ui
COPY ui .
RUN npm install && npm run build

FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/library/golang:1.24.5 AS rttys
WORKDIR /rttys-build
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=sum.golang.google.cn
COPY . .
COPY --from=ui /rttys-ui/dist assets/dist
RUN CGO_ENABLED=0 \
    GitCommit=$(git log --pretty=format:"%h" -1) \
    BuildTime=$(date +%FT%T%z) \
    go build -ldflags="-s -w -X main.gitCommit=$GitCommit -X main.buildTime=$BuildTime"

FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/library/alpine:latest
COPY --from=rttys /rttys-build/rttys /usr/bin/rttys
ENTRYPOINT ["/usr/bin/rttys", "--remarks-file /remarks.conf" ]
