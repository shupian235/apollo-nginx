# 部署手册：单机 Apollo + Kubernetes
适用场景：一个 Apollo 配置环境，一个 Kubernetes 集群，两个业务命名空间。以下命令在仓库根目录执行，需要 kubectl、Python 3 和目标测试集群权限。

**当前状态：**本仓库提供部署模板，已有[控制器源码和构建步骤](../controller/README.md)，尚未发布预构建镜像。没有实现模板所列参数及跨命名空间同步协议的镜像时，请停在步骤 2；单独启动 Nginx 不会监听 Apollo。

**部署 Go 组件：**见[Go 控制器部署手册](go-controller.md)，包含镜像构建推送、集群安装、发布验收及升级回退。

## 1. 准备 Apollo
长期单机联调推荐[持久化启动与 K8s 实时更新指南](single-host/README.md)；下方内存方式仅用于一次性测试。
按[单机部署教程](standalone.md)启动 Apollo，在 Portal 发布 nginx / default / application。将 [配置样例](apollo-release.example.json) 的三个键分别录入，不要整份 JSON 当成一个键。已有 Apollo 直接使用，无须重装。

## 2. 准备集群清单
```sh
kubectl config current-context
cp deploy/multi-namespace.yaml /tmp/apollo-nginx-install.yaml
```
编辑副本：把 configService 改为 Pod 可达的 Apollo ConfigService 内网地址，把 example.invalid/apollo-sync:dev 换成真实控制器镜像（建议固定 digest）。检查 appId、cluster、Apollo namespace 以及两个 K8s 目标 namespace。需要访问密钥时预先按镜像要求配置 Secret，并确认控制器支持 Apollo 签名。集群需能拉取所列镜像。清单会创建命名空间、配置、RBAC 和示例 Deployment，请勿直接覆盖已有同名资源。

## 3. 首次安装
```sh
kubectl apply -f /tmp/apollo-nginx-install.yaml
kubectl -n apollo-sync rollout status deployment/apollo-sync --timeout=180s
kubectl -n apollo-sync logs deployment/apollo-sync --tail=100
for ns in nginx-a nginx-b; do
  kubectl -n "$ns" rollout status deployment/apollo-nginx-demo --timeout=180s
done
```
ImagePullBackOff 先查镜像地址与拉取凭据；同步出现 Forbidden 时检查目标 ns 的 RoleBinding 是否引用 apollo-sync 命名空间中的服务账号。后续改业务配置从 Apollo 发布，不要反复 apply 初始 CM。

## 4. 接入现有 Java 应用（可选）
在每个业务 ns 单独执行；下面以 nginx-a 为例。先替换 APP，复制补丁并将 containers 中的 app 改为实际容器名，合并已有 JDK_JAVA_OPTIONS。此补丁适用于 JDK 9+ 的 java 启动器。
```sh
NS=nginx-a
APP=your-java-deployment
kubectl -n "$NS" get deploy "$APP" -o jsonpath='{.spec.template.spec.containers[*].name}'
cp deploy/java-app.patch.yaml /tmp/java-app.patch.yaml
# 编辑 /tmp/java-app.patch.yaml 后，先预览，再应用：
kubectl -n "$NS" patch deploy "$APP" --type=strategic --patch-file=/tmp/java-app.patch.yaml --dry-run=server -o yaml
kubectl -n "$NS" patch deploy "$APP" --type=strategic --patch-file=/tmp/java-app.patch.yaml
kubectl -n "$NS" rollout status deploy/"$APP"
```

## 5. 验收与回退
在 Apollo 修改一个受管键并发布。按[一致性验收](standalone.md#3-以真实发布值核对四个目标)下载该版本快照并运行 `python3 deploy/verify.py release.json`。两套 ns 的四个目标都 MATCH 后，逐 Pod 检查 Nginx 重载及业务路由；Java 启动参数变化需滚动重启 Java Deployment 后检查实际 JVM 属性。回退配置时在 Apollo 发布上一版并重复验收。不要用删除命名空间作为回退手段。
