**实现入口：**[Go 控制器源码、架构和镜像构建](controller/README.md)。控制器已实现；镜像需自行构建，尚未进行真实集群联调。

# Apollo Nginx

Apollo Nginx 面向 Kubernetes 中 Nginx 配置的集中管理。项目保留 Apollo 配置中心现有服务与部署方式，新增 Go 控制器监听 Apollo 配置发布，并将指定配置同步到 Kubernetes ConfigMap。

## 如何部署

从[部署手册](deploy/install.md)开始：准备 Apollo、配置控制器、部署到多个 Kubernetes 命名空间，再接入 Java 应用并验证发布结果。

## 工作流程

1. 运维人员在 Apollo Portal 中维护并发布配置。
2. Go 控制器通过 Apollo ConfigService 的通知与配置读取接口获取更新。
3. 控制器将配置映射到目标 Kubernetes ConfigMap。
4. Nginx Pod 通过 Volume 挂载 ConfigMap；Go reloader 检查变更，执行 `nginx -t`，通过后平滑重载。
5. 配置校验或加载失败时保留当前运行配置，恢复上一版 ConfigMap 并记录告警。

## 设计原则

- **Apollo 保持原样：**不改写 Apollo 服务、数据库、客户端协议或既有部署方式。
- **Go 负责新增能力：**控制器订阅 Apollo 配置变更并更新指定 ConfigMap；Pod 内的 reloader 负责校验与 Nginx 平滑重载。
- **同仓规划：**Apollo 原有源码与部署文件保持原目录；新增 Go 组件独立构建和部署。
- **范围受控：**通过 Kubernetes RBAC 限制控制器可访问的 Namespace 和 ConfigMap。

## 架构图

![Apollo 配置同步到 Kubernetes ConfigMap 的架构图](docs/architecture.svg)

## 项目状态

Go 控制器已提供源码及单元测试；自动回滚和真实集群端到端验证尚未完成。

## 许可证

本项目采用 [Apache License 2.0](LICENSE)（Apache-2.0）许可证。
