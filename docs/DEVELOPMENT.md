# 开发进度

> 本文只记录仓库当前实际实现；真实供应商端到端验证单独标记。

## 核心能力

- [x] 统一 Purchase Request、Offer、Order、Resource、Renewal、Release 模型。
- [x] Purchase / GetResource / Renew / Release Application Service。
- [x] Go SDK 公共入口（模块根包 `buyer`）。
- [x] CLI 与协议无关 Tool Handler 复用同一业务服务。
- [x] SQLite 持久化幂等、跨进程原子 claim、写请求前持久化 submitting。
- [x] 写请求不确定时保存 result_unknown，不自动重放。
- [x] Provider YAML 严格加载、主机白名单、请求超时、响应体限制。
- [x] JSON / Form / XML 基础编解码。
- [x] Bearer、Basic、API Key（Header / Query / Form）环境变量认证。
- [x] 受限 Path / Query / Header / Body 映射。
- [x] 必填/可选请求体字段映射；可选字段缺失时省略，JSON 原生类型保持不变。
- [x] Vultr 采购 YAML 覆盖 os_id、snapshot_id、IPv6、SSH Key、User Data、label、tag 等可选参数；资源查询映射保留通用 attributes。
- [x] Tool Handler：purchase、purchase.get、resource.get、resource.renew、resource.renew.get、resource.release、resource.release.get。
- [x] Vultr YAML：套餐发现、创建、实例查询、实例删除（DELETE 204）。

## 仍未验证/未实现

- [ ] Vultr 真实账户端到端验证；目前没有使用真实 API Key 进行真实采购或删除。
- [ ] result_unknown 自动对账/恢复。
- [ ] 通用分页和异步任务轮询。
- [ ] OAuth2、HMAC、AWS SigV4。
- [ ] Workflow DAG、CEL、脚本扩展：明确不在当前轻量版本范围内。

## 本地验证

```sh
go test ./...
go build ./cmd/buyer
buyer providers validate
```

CI 状态以 GitHub Actions 对应提交的实际运行结果为准。
