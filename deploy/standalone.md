# Apollo 单机联调：从发布到 Kubernetes 一致性验收

## 1. 在单机启动 Apollo
以下采用官方 Apollo 3.x Quick Start 的 all-in-one JAR + H2 内存模式，不修改 Portal、AdminService 或 ConfigService。适合一次性验证，停止后发布数据会丢失；已有 Apollo 实例直接跳到第 2 步。长期运行请使用持久化数据库、备份和正式鉴权。
在测试机准备 Java 17+ 和官方 Quick Start 包中的真实 apollo-all-in-one.jar（不是 Git LFS 指针）。确认 8070、8080、8090 未被占用；仅向管理员开放 Portal 8070，仅向受信任的客户端开放 ConfigService 8080，勿将测试实例暴露到公网。

在 JAR 所在目录执行（前台运行，Ctrl-C 停止）：

```sh
java -version
export SPRING_PROFILES_ACTIVE=github,database-discovery,auth
export SPRING_H2_CONSOLE_ENABLED=false
unset SPRING_SQL_CONFIG_INIT_MODE SPRING_SQL_PORTAL_INIT_MODE
java -jar apollo-all-in-one.jar
```

打开 http://localhost:8070 登录 Portal。参考：[官方 Quick Start 与数据库选项](https://github.com/apolloconfig/apollo/blob/master/docs/en/deployment/quick-start.md)、[安装包及 Git LFS 说明](https://github.com/apolloconfig/apollo-quick-start)。

## 2. 发布配置并设置 K8s 调用参数
在 Portal 创建 AppId 为 nginx 的项目，在 DEV 环境、default 集群、application（properties）Namespace 下逐键录入 [示例](apollo-release.example.json) 的三个字符串值并发布；保留多行文本及末尾换行。保存草稿不会产生已发布版本。

编辑 [多命名空间模板](multi-namespace.yaml) 中 apollo-client-settings 的 client.json：
- configService：替换为 **Pod 可以访问的单机内网地址**，例如 http://apollo.internal:8080；不要使用 localhost 或集群内部 Apollo Service 的示例域名。此地址选择的是环境。
- appId、cluster、namespace：分别为 nginx、default、application；这里的 namespace 是 Apollo 配置分组，并非 K8s 命名空间。
- targets：nginx-a 和 nginx-b 各使用 nginx-config/default.conf，以及 apollo-java-options 中的 jvm.options、logging.properties。
- 控制器挂载 /etc/apollo/client.json，按配置订阅通知并拉取发布值；有鉴权时使用 Secret 和支持签名的客户端，不把密钥写入业务 CM。

按 [Go 控制器构建说明](../controller/README.md) 构建并推送镜像。模板仍含占位控制器镜像：替换为实现上述映射的镜像后才可运行自动同步。在测试集群首次初始化执行 kubectl apply -f deploy/multi-namespace.yaml；已有环境不要重复覆盖 CM 的业务数据。Java 工作负载按 [应用补丁](java-app.patch.yaml) 匹配实际容器名，保留已有 JVM 参数。

## 3. 以真实发布值核对四个目标
在可访问单机内网和测试集群的终端，从本项目根目录执行。以下 curl 适用于未开启访问密钥的测试实例；开启签名的环境用已授权客户端保存同一接口的响应。不要用示例 JSON 作为发布结果。

```sh
APOLLO=http://apollo.internal:8080
kubectl config current-context
curl -fsS "$APOLLO/configs/nginx/default/application" -o release.json &&
  python3 deploy/verify.py release.json
```

四行均为同一 releaseKey 且均为 MATCH，退出码为 0，表示两个 ns 的三个受管键与该发布快照逐值相同；DRIFT 表示不同，读取失败也不能算通过。如验收期间又有新发布，重新取快照再比对。建议在 Apollo 将日志级别由 INFO 改成 WARNING 并发布后重复一次，以排除模板初值碰巧相同。

## 4. 确认应用实际生效
CM 一致不代表进程已加载。Nginx 各副本需等待卷刷新，核对挂载的 default.conf，查看 nginx -t、重载日志并请求变更涉及的路由。Java 的 initContainer 只在 Pod 初始化时复制配置：四项 MATCH 后滚动重启对应 Deployment，等待 rollout status，再逐 Pod 比对 /etc/app-options 下文件；若镜像提供 jcmd，检查运行 JVM 的 VM.system_properties。回退同样在 Apollo 发布历史版本，然后重复以上验收。
