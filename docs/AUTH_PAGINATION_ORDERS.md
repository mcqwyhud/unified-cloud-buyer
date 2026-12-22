# 认证、分页与异步订单：能力边界

> 本文档早期方案中的 OAuth、HMAC、AWS SigV4、通用分页和异步轮询尚未实现，不属于当前轻量版本的承诺能力。

当前运行时支持 Bearer、Basic、API Key（Header / Query / Form）环境变量认证；JSON / Form / XML 基础编解码；单次 HTTP operation；超时、主机白名单、响应体限制；写请求未知结果保护。

当前不支持：
- OAuth2 Client Credentials 自动获取/刷新 Token。
- HMAC、AWS Signature V4 或供应商自定义签名。
- 通用 cursor/page 分页 DSL。
- 常驻异步订单轮询 worker。
- 未知结果自动对账或自动重放。

只有真实供应商官方 API 证明必要时，才为这些能力评估最小通用实现。不要为单个供应商添加专用 Go 业务分支。
