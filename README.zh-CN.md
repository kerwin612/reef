# Reef

<p align="center">
  <img src="assets/brand/reef-logo.svg" alt="Reef logo" width="420" />
</p>

<p align="center">
  面向 OpenClaw Agent 系统的可观测与运维平台。
</p>

<p align="center">
  <a href="README.md">English README</a>
  ·
  <a href="DEVELOPMENT.md">开发说明</a>
  ·
  <a href="CONTRIBUTING.md">贡献指南</a>
  ·
  <a href="ROADMAP.md">路线图</a>
</p>

## 这是什么

Reef 解决的是 Agent 进入真实业务后最常见的运维问题：

- 一个会话到底发生了什么
- 中间调用了哪些工具、参数和结果是什么
- Token 和成本花在了哪里
- 哪些工具不稳定
- 哪些会话可能已经异常或卡住

Reef 将 OpenClaw 本地状态目录中的数据读取、融合并暴露为统一服务，同时内置一个可直接使用的 Web Console。

## 当前组成

| 组件 | 作用 |
| --- | --- |
| `reef` | Go 服务，负责扫描数据、融合结果、提供 REST API 与内嵌 Console |
| `Reef Console` | React 控制台，面向浏览器操作 |
| `Reef Probe` | 可选的 OpenClaw 插件，用于补充运行时诊断事件 |

## 当前能力

- 会话列表、状态、类型、参与者、Token、成本、文件体积等基础视图
- 单会话回放，包括消息、工具调用、技能、归档记录与终止会话操作
- Dashboard 总览，包括健康状态、日志、模型分布、工具统计
- Tool Analysis 页面
- System Prompt 拆解页面
- Pricing 管理页面
- Gateway 健康检查与日志流
- 可选 Probe 事件接收与事件查看

## 快速开始

### 依赖

- Go `1.22+`
- Node.js `22+`
- `pnpm` `10+`

安装工作区依赖：

```bash
pnpm install
```

构建：

```bash
make build
```

启动真实环境：

```bash
./bin/reef --config ./reef.yaml
```

默认访问地址：

```text
http://localhost:9520
```

### 使用 mock 数据本地演示

终端 1：

```bash
go run ./cmd/reef mock --dir /tmp/reef-mock-openclaw --sessions 5 --interval 3s
```

终端 2：

```bash
go run ./cmd/reef --config /tmp/reef-dev.yaml
```

也可以直接使用：

```bash
make dev
```

## 配置与运行说明

- 配置模板见 [configs/reef.example.yaml](configs/reef.example.yaml)
- OpenClaw 状态目录为空时默认使用 `~/.openclaw`
- Probe 接收端口默认为 `9521`
- 启用 token 鉴权时，需要通过 `Authorization: Bearer <token>` 访问 API
- Console 中修改的运行时配置会写入 `<stateDir>/reef-runtime.json`

## 更多文档

- [README.md](README.md)
- [DEVELOPMENT.md](DEVELOPMENT.md)
- [CONTRIBUTING.md](CONTRIBUTING.md)
- [ROADMAP.md](ROADMAP.md)
- [SECURITY.md](SECURITY.md)
- [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)

## 许可证

项目使用 [Apache License 2.0](LICENSE)。
