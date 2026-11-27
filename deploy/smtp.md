# Apollo 发布邮件
控制器使用 agollo/v4 的 ChangeListener 唤醒同步；仍用 ConfigService 读取含 releaseKey 的完整快照，定期对账兜底。启动时建立基线，不发送历史发布。观察到新版本且所有目标 CM 核对/更新成功后发邮件，不包含配置值。这不是 Pod 生效回执。快速连续发布可合并；去重状态在内存，非持久化投递队列。发送失败后重试当前版本，尚未实现独立故障告警。

在 apollo-sync 命名空间通过现有密钥管理流程创建 apollo-smtp Secret，键为 SMTP_HOST、SMTP_PORT（默认 465，隐式 TLS）、SMTP_USER、SMTP_FROM、SMTP_TO（逗号分隔）。另建 apollo-smtp-password Secret，password 键存授权码。不要提交真实凭据。未设置 SMTP_HOST 时关闭发信。

重新构建并部署新版镜像后执行：
```sh
kubectl -n apollo-sync patch deployment apollo-sync --type=strategic --patch-file=deploy/smtp.patch.yaml
kubectl -n apollo-sync rollout status deployment/apollo-sync
```
确认 Pod 可以访问 Apollo 服务发现返回的地址和 SMTP 服务。首次同步完成后在测试 Namespace 更改一个受管参数并发布，核对 releaseKey、目标 CM 和测试收件箱。若邮件服务仅支持 STARTTLS/587，本实现不适用。
