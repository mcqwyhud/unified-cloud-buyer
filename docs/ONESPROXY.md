# OnesProxy 住宅代理接入说明

本接入只覆盖住宅代理，不接入机房代理、手机代理等其他产品。

## 配置拆分

OnesProxy 的静态住宅和动态住宅使用不同的价格查询接口、商品参数和购买请求。当前 Runtime 每个供应商配置只有一个 `discover` 工作流，因此拆成两个轻量配置目录，避免一次请求同时返回两类商品并发生误选：

- `config/providers/OnesProxy静态住宅/`，provider ID：`onesproxy-static`，类别：`proxy.residential.static`
- `config/providers/OnesProxy动态住宅/`，provider ID：`onesproxy-dynamic`，类别：`proxy.residential.dynamic`

两个配置共用同一组 OnesProxy API 凭证。凭证文件按 provider ID 分别填写。

## 认证

官方要求每次 API 请求携带 `Userid`、`Token` 两个 HTTP 请求头，API 地址为 `https://thirdapi.onesproxy.com`。通用 Runtime 新增的 `headers` 认证从 `config/credentials.yaml` 读取这些值。

复制 `config/credentials.example.yaml` 为 `config/credentials.yaml`，填写两个配置下的：

```yaml
headers:
  Userid: "你的用户 ID"
  Token: "你的 API Token"
```

不要把真实凭证提交到 Git。

## 已配置操作

### 静态住宅

- `discover`：查询静态住宅套餐可用地区及价格。通过 `request.parameters.proxy_format` 选择 `StaticNativeISPIP` 或 `StaticBroadcastISPIP`，通过 `request.parameters.days` 选择 30、90、180、360 天。
- `purchase`：购买静态住宅。需要 `request.parameters.proxy_format`、`request.parameters.country_code`、`request.parameters.days`；数量使用统一请求的 `quantity`。默认关闭自动续费（`auto_extend: -1`）。
- `resource_get`：按静态代理 ID 查询连接信息和状态。
- `renew`：支持按天续费，当前只允许 30、90、180、360 天。

### 动态住宅

- `discover`：查询动态住宅流量套餐。
- `purchase`：购买动态住宅流量套餐。需要 `request.parameters.gigabyte` 和 `request.parameters.days`，套餐必须来自官方价格列表；当前接口按单个账户套餐购买，数量限制为 1。
- `resource_get`：查询动态住宅账户信息、流量使用量、连接线路和账号信息。

## 未配置操作与边界

- 不配置释放：本次不需要释放能力。
- 不配置动态住宅续费：当前接入范围未确认对应续费 API。
- 静态住宅查询需要代理 ID；购买响应返回订单号，不会直接返回代理 ID。可从 OnesProxy 后台获取代理 ID 后调用资源查询/续费。
- 动态住宅详情接口按产品类型返回账户信息，不支持在请求体中指定单个代理 ID。
- 动态住宅生成代理连接串使用官方 `openApiDynamicGenerateProxyRule` 接口；当前工具的标准生命周期接口没有单独的“生成连接串”动作，因此本次先保留详情中的线路、端口、用户名和密码，不把生成动作伪装成资源查询。
- 真实购买会产生费用，且官方说明正式售出的代理不接受退款或更换。本次没有执行真实购买，也没有使用真实凭证做端到端验证。

## 通用 Runtime 扩展

本次只新增可复用能力，没有 OnesProxy 专属 Go 业务代码：

1. `headers` 认证：从凭证文件注入多项自定义 HTTP 请求头。
2. `success_response`：在 HTTP 状态成功后，继续校验 JSON 业务成功字段；避免 HTTP 200、业务失败被误认为购买成功。
3. `renewal_period_unit` / `renewal_period_counts`：按配置约束续费单位和可选周期，避免把月份误传为天数。

## 官方文档

- [OnesAPI 通用规范](https://help.onesproxy.com/docs/onesAPI-jie-kou-wen-dang-gui-fan)
- [新购静态类型代理](https://help.onesproxy.com/docs/xin-gou-jing-tai-lei-xing-dai-li)
- [静态代理套餐单价表](https://help.onesproxy.com/docs/huo-qu-jing-tai-lei-xing-dai-li-tao-can-dan-jia-biao)
- [静态代理列表信息](https://help.onesproxy.com/docs/huo-qu-jing-tai-lei-xing-dai-li-lie-biao-xin-xi)
- [静态代理详细信息](https://help.onesproxy.com/docs/huo-qu-jing-tai-xing-dai-li-xiang-xi-xin-xi)
- [续费静态类型代理](https://help.onesproxy.com/docs/xu-fei-jing-tai-lei-xing-dai-li)
- [新购动态类型代理](https://help.onesproxy.com/docs/xin-gou-dong-tai-lei-xing-dai-li)
- [动态住宅流量套餐价格](https://help.onesproxy.com/docs/huo-qu-dong-tai-lei-xing-dai-li-liu-liang-tao-can-jia-ge-lie-biao)
- [动态代理详细信息](https://help.onesproxy.com/docs/huo-qu-dong-tai-lei-xing-dai-li-xiang-xi-xin-xi)
- [生成动态代理连接信息](https://help.onesproxy.com/docs/sheng-cheng-dong-tai-lei-xing-dai-li-xin-xi)
