# Go 同步控制器
Apollo 原部署保持不变。本控制器是客户端，不是流量代理，不直接操作 Nginx 或 JVM 进程。

```mermaid
flowchart LR
 Portal -->|发布| Apollo[ConfigService]
 Go[Go Controller] -->|长轮询与配置读取| Apollo
 Go -->|携带 resourceVersion 的局部 PATCH| API[Kubernetes API]
 API --> A[nginx-a 的业务 CM]
 API --> B[nginx-b 的业务 CM]
 A --> PA[本地 Nginx / Java Pod]
 B --> PB[本地 Nginx / Java Pod]
```

启动时读取 /etc/apollo/client.json，从 /configs 取完整发布，先验证所有映射键，再依次 GET 各目标 CM，仅 patch 不同的受管键。监听 /notifications/v2，成功处理后推进通知游标；超时后续订，失败后重试，定期全量对账。跨目标不原子；部分成功后重试会跳过已一致的键。CM 必须预建。可在 JSON 中设置 accessKeyFile 使用挂载的 Apollo 签名密钥。修改引导配置后需重启控制器。

从仓库根目录运行：
```sh
(cd controller && go test ./...)
docker build -t YOUR_REGISTRY/apollo-sync:v0.1 ./controller
docker push YOUR_REGISTRY/apollo-sync:v0.1
```
将 deploy/multi-namespace.yaml 的占位镜像替换成该镜像，并配置 Apollo 地址。启动参数见清单。按 deploy/install.md 部署，用 deploy/verify.py 比对发布快照。Pod 端 Nginx 校验和 reload 由示例工作负载处理；Java 启动参数通过滚动重启生效。回退通过 Apollo 重新发布历史配置，不自动撤销集群发布。
