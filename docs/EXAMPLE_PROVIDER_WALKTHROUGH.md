# 虚构 VPS 供应商端到端场景

> **用途：设计验证样例，不是真实供应商，也不是可执行配置。** 域名、商品、接口、字段和响应均为虚构。该场景用于检验 provider 定义、认证、分页、商品标准化、库存、下单、异步状态和结果未知恢复能否形成闭环。待 DSL 与 JSON Schema 定稿后，再将本场景转换为可校验 YAML 和模拟服务测试。

## 1. 虚构供应商设定

- 供应商 ID：`demo-vps`
- API 主机：`https://api.demo-vps.example.invalid`
- 认证：Bearer Token，通过环境变量引用 `DEMO_VPS_API_TOKEN`
- 资源类型：VPS
- 订单模式：异步开通
- 分页：页码 + 每页数量，响应明确提供 `has_more`
- 幂等：支持 `client_reference`，可通过订单查询接口按引用核对

以上能力仅是本测试场景的假设，不代表任何真实供应商。

## 2. 供应商 API 合约（虚构）

| 用途 | 方法与路径 | 操作类型 | 预期行为 |
|---|---|---|---|
| 商品列表 | GET `/v1/products?page=1&per_page=50` | read | 返回商品数组和 has_more |
| 库存查询 | GET `/v1/products/{product_id}/availability` | read | 返回 available 与区域信息 |
| 创建订单 | POST `/v1/orders` | write | 接受 client_reference，返回 202 和 order_id |
| 查询订单 | GET `/v1/orders/{order_id}` | read | 返回 pending、provisioning、active 或 failed |
| 按引用查询 | GET `/v1/orders/by-reference/{client_reference}` | read | 用于创建请求结果未知后的核对 |

所有接口均假设要求 Bearer Token。实际接入真实供应商时，必须以官方 API 文档核实路径、方法、认证头、状态码、字段和幂等语义。

## 3. 虚构响应样例

### 3.1 商品列表

```json
{
  "data": [
    {
      "id": "sku-us-basic",
      "name": "US Basic",
      "region": "us-west",
      "cpu": 2,
      "memory_mib": 2048,
      "storage_gib": 40,
      "bandwidth_gib": 1000,
      "price": {
        "amount": "8.50",
        "currency": "USD",
        "period": "month"
      }
    }
  ],
  "page": 1,
  "per_page": 50,
  "has_more": false
}
```

映射要求：

- 保留原始 `id` 作为 provider product ID。
- CPU、内存、磁盘、流量的单位必须明确。
- 金额使用十进制字符串或精确 decimal 表示，禁止浮点数误差。
- 价格必须同时保留币种和计费周期。
- 商品列表分页达到上限时，输出必须标记 truncated；不完整结果不能默认用于采购决策。

### 3.2 库存

```json
{
  "product_id": "sku-us-basic",
  "region": "us-west",
  "available": true
}
```

库存是查询时点信息，不构成下单保证；创建订单时仍需处理供应商拒单或库存变化。

### 3.3 创建订单

请求概念：

```json
{
  "product_id": "sku-us-basic",
  "quantity": 1,
  "region": "us-west",
  "client_reference": "local-order-reference"
}
```

响应概念：

```json
{
  "order_id": "ord_demo_123",
  "client_reference": "local-order-reference",
  "status": "pending"
}
```

HTTP 202 表示已受理，不表示资源已经开通。必须将本地订单保存为 pending，并在后续查询中等待终态。

### 3.4 订单查询

```json
{
  "order_id": "ord_demo_123",
  "status": "provisioning",
  "resource": null
}
```

终态成功示例：

```json
{
  "order_id": "ord_demo_123",
  "status": "active",
  "resource": {
    "resource_id": "vm_demo_456",
    "ipv4": "203.0.113.10"
  }
}
```

状态映射建议：

| 供应商状态 | 本地统一状态 | 说明 |
|---|---|---|
| pending | pending | 已受理 |
| provisioning | pending | 正在开通 |
| active | succeeded | 供应商确认资源可用 |
| failed | failed | 供应商明确失败 |
| 未知枚举 | unknown | 保留原始状态并告警，不默认成功 |

示例 IP 使用文档保留地址段，仅作测试数据。

## 4. 端到端采购流程

1. 加载 provider 和产品定义，校验 schema_version、引用和认证 profile。
2. Secret Resolver 读取 Bearer Token；缺失时在发请求前失败，不能打印 Token。
3. 执行商品列表 read 请求，运行时按页码顺序分页。
4. 标准化商品字段，保留供应商 SKU、币种、计费周期和资源属性。
5. 执行库存 read 请求。
6. 获取当前报价并由采购策略检查预算、币种、计费周期和数量。
7. 展示采购摘要，等待用户明确确认。
8. 在 SQLite 中先保存本地采购意图和稳定 client_reference。
9. 执行创建订单 write 请求，不启用分页或自动重放。
10. 如果收到明确受理响应，保存供应商 order_id 和 pending 状态。
11. 如果请求超时或连接中断，进入 unknown；按 client_reference 查询，不重复提交。
12. CLI 退出。供应商继续开通资源。
13. 用户执行 order status 或 order wait；每次通过独立查询工作流读取状态。
14. 到达 active 后保存资源 ID 和资源属性；如果等待超时，保留 pending，允许以后继续查询。

## 5. 必须覆盖的异常测试

| 场景 | 预期行为 |
|---|---|
| 环境变量不存在 | 请求前失败，不输出 Secret |
| 商品列表第二页 429 | 按明确限流策略处理，计入请求预算 |
| 分页 has_more 永远为 true | 达到 max_pages 后 truncated=true |
| 分页响应缺少 data 数组 | 解码/映射失败，不返回伪造空列表 |
| 库存刚查询可用、下单时售罄 | 保存明确供应商拒绝，不把库存查询当作保证 |
| 创建订单返回 202 | 本地状态 pending，不标记 succeeded |
| 创建订单超时但供应商已受理 | 本地 unknown，通过 client_reference 核对到订单 |
| 创建订单超时且查询暂时无结果 | 保持 unknown，稍后再次核对，不重复 POST |
| CLI 在 pending 时退出 | SQLite 保留订单引用，后续命令可继续查询 |
| 订单接口返回未知状态 | 保留原始状态，映射 unknown，不默认成功 |
| 订单查询接口暂时失败 | 保留最后已知状态和查询错误，不把订单改为 failed |

## 6. 本场景暴露的 DSL/领域层验收点

- [ ] provider 默认认证 profile 与工作流 auth_profile 引用规则。
- [ ] read/write/destructive 操作分类及静态校验。
- [x] 分页 page_number 策略和 has_more_expr 的求值作用域（提案已定义为每页临时 response 变量，仍待测试验证）。
- [ ] 分页聚合输出与 truncated 的类型定义。
- [ ] 可选价格约束的口径、比较和未知值处理。
- [ ] 创建订单的 client_reference 与本地幂等记录关联。
- [ ] write 请求的 on_unknown 独立控制流。
- [ ] 订单状态映射和未知枚举处理。
- [ ] SQLite 订单恢复与有界 wait 用例。
- [ ] 模拟服务对成功、失败、限流、超时和重复请求的可控注入。

## 7. 当前结论

这个场景说明认证和分页适合由通用运行时提供；异步订单状态恢复则必须由应用层和 SQLite 协作完成，不能依赖 CLI 进程常驻。

本场景尚不能证明 DSL 已经定稿。尤其是分页表达式作用域、HTTP 错误分类、on_unknown 路由、价格约束和订单状态映射，需要先定义精确契约，再生成正式 YAML Schema。
