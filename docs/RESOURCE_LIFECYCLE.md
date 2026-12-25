# 资源生命周期

## 统一操作

- `purchase`：创建新资源或提交创建任务。
- `resource.get`：查询已有资源。
- `resource.renew`：延长单个已有资源的有效期。
- `resource.renew.batch`：先校验全部资源，再按供应商批量接口续费多个资源。
- `resource.release`：终止/释放已有资源。

以上操作共用同一 Provider 和 Application Service，不按 VPS、住宅 IP、域名等品类拆分实现。具体供应商是否支持某操作，以其 workflow 文件是否存在为准。

## 续费

请求包含 `provider_id`、`resource_id`、`period` 和 `idempotency_key`。Service 先读取资源并核实身份、活动状态和 `renewable` 标记，再执行写操作。单资源续费周期单位支持 day/month/year，数量 1–120；批量续费仅接受 day，数量 1–360。供应商实际支持范围仍由供应商 API 决定。

## 批量续费

`resource.renew.batch` 接受 `provider_id`、1–20 个不重复的 `resource_ids`、以天为单位的 `period` 和 `idempotency_key`。Service 在写请求前逐个读取资源，确认资源 ID、Provider 归属及 renewable 标记；随后通过专用的批量续费入口执行供应商工作流。批量续费工作流不允许从通用 `provider.execute` 调用。

同一幂等键重放时返回缓存结果，不会再次向供应商扣款。供应商部分成功时返回完整逐资源结果，业务层必须对账；UST 不自动补发失败项，也不把部分成功伪装为整体成功。

## 释放

请求只接受精确的 `provider_id`、`resource_id` 和 `idempotency_key`。Service 在执行破坏性 API 前读取资源，核实 ID、Provider ID 和活动状态。资源已删除、终止、释放或取消时拒绝再次释放；无法读取状态时不执行删除。

释放不可逆。供应商 API 可能使用 DELETE、取消订阅或释放 IP 等不同语义，由 YAML 的 `release` workflow 映射。不能把 stop/halt 当作释放，也不能因为调用超时就盲目重试。

HTTP 204 No Content 可按 workflow 配置视为成功确认。未知结果进入 `result_unknown` 并保持不可自动重放。

## 自动续费与运行模型

UST 不运行 cron 或 worker。供应商托管自动续费由供应商 API 管理；平台侧自动续费由外部调度器按期调用 `resource.renew`，并复用稳定幂等键。

## 当前供应商生命周期限制

### Vultr
已配置实例查询与实例释放；当前没有独立 renew workflow。Vultr 自动按账户计费，不应将 stop 视为停止计费或 release。

### UpCloud
已配置套餐发现、购买、服务器查询和 release。discover 通过 `offer_enrichments` 请求 `GET /1.3/price`，按调用方提供的 zone 补充小时价格，币种取自账户。服务器必须先处于 stopped 状态才能删除；当前没有 stop workflow，UST 不会自动停止服务器。删除服务器默认保留附属 storage，服务器释放不等于删除磁盘或备份。

### 阿里云 ECS
已配置规格发现、按量付费购买、资源查询和释放。 `RunInstances` 是异步创建接口，返回实例 ID 仅表示请求受理，不能当作实例已运行。当前没有 stop workflow，因此释放前必须通过阿里云控制台或其他受控方式满足停止条件。 `DeleteInstance` 不会自动释放 EIP；手动快照仍可能产生费用，云盘是否随实例释放取决于 `DeleteWithInstance` 设置。当前不配置订阅续费。

### 阿里云域名
当前只配置域名注册 purchase。接口返回 `TaskNo` 表示任务已受理，不代表域名注册完成；目录尚未配置官方任务查询 workflow，因此调用方必须保留待确认状态并通过供应商支持的方式核实最终结果。当前不声明查询、续费或释放能力。

### OnesProxy
静态住宅已配置发现、购买、订单资源列表、资源查询和按天续费；动态住宅已配置套餐发现、购买、账户/资源查询、地区、连接生成及子账户只读查询。当前没有配置 release；动态住宅没有独立 renew workflow。子账户自动创建/分配未纳入当前配置，不能把查询能力误认为创建能力。

### Rainproxy
当前只配置静态 Dedicated ISP IP 的发现和购买。未配置资源详情、续费或释放。停止续费不等于立即释放资源。

## 验证边界

配置加载/校验通过不代表供应商 API 已完成真实账户验证。Mock 测试也不代表真实采购、续费或释放已成功。所有真实写操作必须在明确授权、受控账户和可接受费用/数据风险的前提下单独验证。
