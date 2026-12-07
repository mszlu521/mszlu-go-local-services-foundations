# Go 本地服务环境课程源码

课程：[码神 AI](https://www.mszlu.com/)。课程从进程环境、工作目录与健康接口开始，逐步加入 Docker、容器网络、数据卷、Compose、令牌文件和恢复操作。

本仓库用于与自己的代码对照。根目录是完成六课后的版本，`checkpoints/01` 至 `checkpoints/06` 分别保存每课结束时的代码。Docker 实验仅使用自己的练习容器、网络与卷，不需要连接数据库。

## 本机检查

使用 Go 1.25.7 或同系列更新版本：

```sh
go test -count=1 .
go vet .
```

`Dockerfile` 固定 Go 1.25.14 构建镜像与 Alpine 3.22 运行镜像。首次构建需要下载镜像。`compose.yml` 对应第五课；`compose.secure.yml` 对应第六课，启动前需按课程创建本地令牌文件。凭据、便笺数据与备份不在仓库中。

## 代码顺序

1. `checkpoints/01`：环境变量、路径、启动日志与停止信号。
2. `checkpoints/02`：多阶段镜像、普通用户、容器可写层。
3. `checkpoints/03`：健康检查命令、宿主机端口与容器网络。
4. `checkpoints/04`：受大小限制的便笺读写、命名卷与备份。
5. `checkpoints/05`：Compose 健康检查、服务依赖与配置重建。
6. `checkpoints/06`：令牌文件、认证、只读挂载、资源限制与恢复。
