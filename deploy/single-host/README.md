# 单机持久化联调 → Kubernetes 实时同步
与一次性内存模式不同，本方案保留 Apollo 官方 all-in-one JAR，以 systemd 托管，两个 H2 文件保存在 /var/lib/apollo-single。适用于 Linux 单机测试，不提供生产高可用。按[上游文件数据库指南](https://github.com/apolloconfig/apollo/blob/master/docs/en/deployment/quick-start.md)选用支持 H2 的 Apollo 3.x 包，固定所测版本；安装 Java 17+，确认 /usr/bin/java 版本。限制网络：只让管理员访问 8070，集群访问内网 ConfigService 8080，不公开 8090。

## 首次安装（从项目根目录运行）
将校验过的官方 apollo-all-in-one.jar 放在当前目录。以下初始化仅用于全新的数据目录；已有数据库请保留原配置和备份，不重复初始化。
```sh
sudo install -D -m644 apollo-all-in-one.jar /opt/apollo/apollo-all-in-one.jar
sudo install -m600 deploy/single-host/apollo.env /etc/apollo-single.env
sudo install -m644 deploy/single-host/apollo.service /etc/systemd/system/apollo.service
sudo mkdir -p /run/systemd/system/apollo.service.d
printf '[Service]\nEnvironment=SPRING_SQL_CONFIG_INIT_MODE=always SPRING_SQL_PORTAL_INIT_MODE=always\nRestart=no\n' | sudo tee /run/systemd/system/apollo.service.d/first-start.conf
sudo systemctl daemon-reload
sudo systemctl start apollo
sudo journalctl -u apollo -f
```
确认 Portal 可登录、ConfigService 正常后退出日志跟踪，再执行：
```sh
sudo rm /run/systemd/system/apollo.service.d/first-start.conf
sudo systemctl daemon-reload
sudo systemctl enable apollo
sudo systemctl restart apollo
```
重启后检查既有发布仍可读取。备份时先停服务，完整备份状态目录与环境文件，再启动。

## 接入集群
按[安装手册](../install.md)构建控制器镜像。在清单副本的 client.json 设置 configService 为集群可达的单机内网域名，配置 appId、cluster、namespace 和 targets；替换镜像后应用。应用参数只在 Apollo 发布；不要让 GitOps 覆盖受管的 CM 数据。引导配置变化需要重启控制器。

**发布触发，不靠重启控制器刷新：**控制器先取全量发布，再长轮询 /notifications/v2；收到变更立即获取快照并逐目标 patch。5 分钟对账是断线或漂移兜底，不是正常更新周期。ConfigMap 投影到 Pod 有额外延迟，各命名空间不是同时切换。

## 验收一次真实发布
在 Portal 修改测试参数并发布，不要仅保存草稿。用已授权的客户端重新取得该环境的发布快照；未启用访问密钥的内网测试实例示例：
```sh
APOLLO=http://apollo.internal:8080
curl -fsS "$APOLLO/configs/nginx/default/application" -o release.json &&
python3 deploy/verify.py release.json
kubectl -n apollo-sync logs deploy/apollo-sync --since=5m
```
检查四个目标对同一个 releaseKey 均 MATCH，再检查 Pod：Nginx 由模板检测卷更新、校验并重载；失败时检查容器日志。Java 的 jvm.options 和 initContainer 复制的文件不是热更新：对 **Java 业务 Deployment** 执行 rollout restart 并等待 rollout status；不要重启 Apollo。若业务参数必须在 Java 进程内动态生效，应在应用中接入 Apollo SDK 监听器，而不是依赖 JVM 启动参数。

## 等待多命名空间同步收敛
运行 `python3 deploy/verify.py release.json --wait 60`。脚本从集群的 apollo-sync/apollo-client-settings 读取 client.json 的 targets，无需维护第二份命名空间列表。执行者需要配置源和目标 ConfigMap 的 get 权限。只输出差异键名，不打印参数值。退出码 0 为全部匹配，1 为仍有漂移，2 为读取或配置错误。等待期间以同一发布快照为准；这不是 Pod 生效检查。
