# 已提供供应商配置清单

本清单描述仓库中实际存在的配置工作流。状态严格区分：配置存在、结构校验通过、Mock/单元测试通过、真实 API 端到端验证；前者不能代替后者。除非另有明确记录，以下供应商均未据此宣称完成真实账户端到端验证。

## 供应商

| 供应商 | 类别/产品 | 配置目录 | 当前配置的操作 | 认证 |
|---|---|---|---|---|
| Vultr | 虚拟机 | [config/providers/vultr](../config/providers/vultr/) | discover、purchase、list、os_list、resource_get、release | Bearer，本地 credentials.yaml |
| UpCloud | 虚拟机 | [config/providers/upcloud](../config/providers/upcloud/) | discover、purchase、resource_get、release | Bearer，本地 credentials.yaml |
| 阿里云 ECS | 虚拟机 | [config/providers/阿里云](../config/providers/%E9%98%BF%E9%87%8C%E4%BA%91/) | discover、purchase、resource_get（含 enrichments）、release | alibaba_rpc，本地 AccessKey |
| 阿里云域名 | 域名注册 | [config/providers/阿里云域名](../config/providers/%E9%98%BF%E9%87%8C%E4%BA%91%E5%9F%9F%E5%90%8D/) | purchase | alibaba_rpc，本地 AccessKey |
| OnesProxy 静态住宅 | 原生 ISP / 广播 ISP | [config/providers/OnesProxy静态住宅](../config/providers/OnesProxy%E9%9D%99%E6%80%81%E4%BD%8F%E5%AE%85/) | discover、purchase、list、resource_get、renew、bandwidth_list、label_list、balance | Userid + Token，本地 credentials.yaml |
| OnesProxy 动态住宅 | 动态住宅流量套餐 | [config/providers/OnesProxy动态住宅](../config/providers/OnesProxy%E5%8A%A8%E6%80%81%E4%BD%8F%E5%AE%85/) | discover、purchase、resource_get、account_get、area_list、generate、subaccount_simple_list、subaccount_list、subaccount_detail、balance | Userid + Token，本地 credentials.yaml |
| Rainproxy | 静态 Dedicated ISP IP | [config/providers/Rainproxy](../config/providers/Rainproxy/) | discover、purchase | Bearer，本地 credentials.yaml |
| Example | 格式示例 | [config/providers/example](../config/providers/example/) | 示例工作流 | 示例凭证引用；.invalid 地址 |

> 目录链接及操作名称以仓库当前配置目录为准。某项操作未列出，表示当前没有将其作为该供应商的已配置能力。

## 重要边界

### Vultr
- discover 从套餐 API 获取 plan 信息和月度 USD 价格。
- purchase 创建 VPS；user_data 由调用方自行 Base64 编码。
- release 删除指定实例，操作不可逆；没有 renew workflow，不声明独立续费能力。

### UpCloud
- discover 先读取 /1.3/plan，再通过 offer_enrichments 调用 /1.3/price，按调用方提供的 zone 补充小时价格；币种来自账户。
- 价格比较只允许相同币种、相同计价周期；不能跨币种或跨周期直接比较。
- purchase 创建服务器；resource_get 查询服务器；release 仅能删除已停止的服务器。
- 删除服务器默认不删除附属 storage；不配置独立续费。

### 阿里云 ECS 与域名
- ECS purchase 使用按量付费配置；RunInstances 返回实例 ID 表示请求受理，不代表实例已运行。
- ECS resource_get 使用只读 enrichments 查询操作系统和磁盘详情；缺少相应 RAM 权限会导致查询失败。
- ECS release 前必须满足供应商删除前置条件；当前没有 stop workflow。EIP、快照及磁盘保留/释放规则需按阿里云实际设置分别核对。
- 阿里云域名当前只有 purchase。接口返回 TaskNo 表示任务已受理，不代表域名注册完成；当前目录未配置任务查询 workflow。

### OnesProxy
- 静态住宅支持发现、购买、订单资源列表、资源查询和按天续费；动态住宅支持流量套餐购买、账户/地区/连接及子账户查询。
- 当前没有配置住宅代理 release；动态住宅没有独立 renew workflow。
- 子账户创建/分配不在当前已配置操作中；需要隔离用户时，必须先通过供应商支持的方式创建/分配子账户。
- 供应商返回的采购报价不是 SUI 对用户的销售价格。

### Rainproxy
- 当前仅配置静态 Dedicated ISP IP 的发现和购买。
- 未配置资源详情、续费或释放；不能将停止续费等同于立即释放资源。

## 验证状态

CI 中的配置校验只证明配置可被当前 UST 加载。单元测试/Mock 测试只证明对应模拟路径。真实 API 可用性、账户权限、实际价格和真实采购/释放语义仍须在受控账户中单独验证。

新增供应商前阅读 [AI 供应商配置生成规范](AI_PROVIDER_BUILDER.md)。若 Runtime 能力不足，先说明最小通用缺口，不伪造 YAML 字段或供应商能力。
