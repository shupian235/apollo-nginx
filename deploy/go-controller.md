# 在 Kubernetes 部署 Go 同步控制器

控制器以一个 Deployment 运行在 apollo-sync 命名空间。它连接已有 Apollo，并更新目标命名空间内预先创建的 ConfigMap；不需要在 Apollo 主机或 Nginx 容器里安装 Go。以下从仓库根目录操作，需要 Docker Buildx、可推送且集群可访问的镜像仓库，以及正确的 kubectl 上下文。

## 1. 构建并推送镜像
```sh
kubectl config current-context
kubectl get nodes -L kubernetes.io/arch
# 改成自己的镜像仓库；先完成 docker login
IMAGE="registry.example.com/team/apollo-sync:$(git rev-parse --short HEAD)"
docker buildx build --platform linux/amd64 -t "$IMAGE" --push ./controller
```
ARM 节点用 linux/arm64，混合节点可指定 linux/amd64,linux/arm64。Dockerfile 在 Go 1.27.4 构建阶段运行测试并编译，构建机不需要另装 Go；需要能下载依赖。镜像推送成功后记录 digest。

## 2. 首次部署
复制 `deploy/multi-namespace.yaml` 到 `/tmp/apollo-sync.yaml`，不要覆盖源模板。做以下替换：

- 将 controller 容器的占位镜像替换为刚推送的镜像，正式部署建议使用 digest。私有镜像仓库需在 apollo-sync 命名空间配置 imagePullSecrets。
- 在 client.json 中设置 configService、appId、cluster、namespace；确保 **Pod 能访问 Apollo 地址及 SDK 服务发现返回的地址**。targets 指定写入哪些 K8s 命名空间、CM 和键。
- 若 Apollo 启用访问密钥，先在 apollo-sync 命名空间创建 apollo-client-auth Secret（键名 access-key），并在 client.json 中添加 accessKeyFile，值为 /var/run/secrets/apollo/access-key。不要将凭据写入清单。
- 模板包含示例 Nginx 工作负载和初始 CM。已有业务集群先审查差异，不覆盖现有应用配置。保留每个目标命名空间中限定 CM 名称的 Role 与 RoleBinding。

```sh
kubectl apply -f /tmp/apollo-sync.yaml
kubectl -n apollo-sync rollout status deploy/apollo-sync --timeout=180s
kubectl -n apollo-sync logs deploy/apollo-sync --tail=100
```

## 3. 验收一次发布
在 Apollo 发布一个有变化的受管键，取该次发布的 /configs 响应保存为 release.json，然后运行：

```sh
python3 deploy/verify.py release.json --wait 60
```

确认同一 releaseKey 的所有目标均为 MATCH。Deployment 就绪只说明容器启动；MATCH 说明 CM 已同步，应用是否加载仍需分别检查 Nginx 重载结果或 JVM 参数。[启用 SMTP 邮件](smtp.md)后，在控制器完成首次同步后再发布测试版本并检查收件箱。

## 4. 更新与回退
仅升级 Go 镜像时不要重新 apply 整份含初始 CM 的清单。构建并推送新版本后执行：
```sh
kubectl -n apollo-sync set image deploy/apollo-sync controller="$IMAGE"
kubectl -n apollo-sync rollout status deploy/apollo-sync --timeout=180s
# 如需恢复上一版控制器：
# kubectl -n apollo-sync rollout undo deploy/apollo-sync
```
修改控制器引导配置后执行 rollout restart。回退控制器镜像不会回退已发布的配置；业务配置需从 Apollo 回退，再执行一致性验收。
