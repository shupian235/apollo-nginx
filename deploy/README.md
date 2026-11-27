# Apollo 单一配置源：多命名空间应用
在 Apollo properties Namespace（示例 AppId nginx、cluster default、Namespace application）按 apollo-release.example.json 建立三个键并发布。JSON 是键值样例，不是单个配置项。业务参数只从 Apollo 修改。K8s ConfigMap 是发布内容的副本；清单里的初值只用于首次引导，请勿用 GitOps 持续覆盖 data。控制器自己的连接地址、凭据及 RBAC 保留为引导配置，避免循环依赖。不要把密钥发布到 ConfigMap。
 
multi-namespace.yaml 为两套业务 ns 提供 Nginx 和 Java ConfigMap、限定名称的 RBAC，以及控制器的目标键映射。控制器镜像和映射协议尚待实现。已有 Nginx 模板从本地 CM 读 default.conf。每个 Java 应用（JDK 9+ java launcher）应用 java-app.patch.yaml 前须替换实际容器名并合并原有 JDK_JAVA_OPTIONS；init 容器从同一次卷投影复制 JVM 参数和日志文件。无需更改 Apollo 服务端启动。其他应用仅挂载自己使用的配置，不传 JVM 选项给 Nginx 或 Go。

发布后，从对应环境的 ConfigService 获取 /configs/nginx/default/application 响应并保存为 release.json（如开启鉴权，使用已授权的客户端）。运行 python3 deploy/verify.py release.json；所有 MATCH 才表示该发布的受管键已同步到两个 ns。出现 DRIFT 时检查同步日志并重试，不推进重启。该检查不证明运行中的进程已经加载配置。

Java 参数在 JVM 启动时生效。CM 对齐后滚动重启对应 Java Deployment，等待 rollout status 完成，再逐 Pod 比较 /etc/app-options 下文件与发布值，并在支持 jcmd 的镜像中检查实际 JVM 属性。Nginx 应另行核查 nginx -t、重载结果和业务探测。跨 ns 同步不是原子事务；回退通过 Apollo 重新发布上一版，再执行相同校验。
