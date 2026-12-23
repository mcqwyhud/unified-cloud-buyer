# OnesProxy 住宅代理接入说明

本接入只覆盖住宅代理，不接入机房代理、手机代理等其他产品。

## 配置拆分

OnesProxy 的静态住宅和动态住宅使用不同的价格查询接口、商品参数和购买请求。当前 Runtime 每个供应商配置只有一个 `discover` 工作流，因此拆成两个轻量配置目录，避免一次请求同时返回两类商品并发生误选：

- `config/providers/OnesProxy静态住宅/`，provider ID：`onesproxy-static`，类别：`proxy.residential.static`
- `config/providers/OnesProxy动态住宅/`，provider ID：`onesproxy-dynamic`，类别：`proxy.residential.dynamic`

两个配置共用同一组 OnesProxy API 凭证。凭证文件按 provider ID 分别填写。

## 认证

官方要求每次 API 请求携带 `Userid`、`Token` 两个 HTTP 请求头，API 地址为 `https://thirdapi.onesproxy.com`。通用 Runtime 的 `headers` 认证从 `config/credentials.yaml` 读取这些值。

复制 `config/credentials.example.yaml` 为 `config/credentials.yaml`，分别在两个 provider ID 下填写：

```yaml
providers:
  onesproxy-static:
    main:
      headers:
        Userid: "你的用户 ID"
        Token: "你的 API Token"
  onesproxy-dynamic:
    main:
      headers:
        Userid: "你的用户 ID"
        Token: "你的 API Token"
```

不要把真实凭证提交到 Git。

## 已配置操作

### 静态住宅

- `discover`：查询静态住宅套餐可用地区及价格。通过 `request.parameters.proxy_format` 选择 `StaticNativeISPIP`（原生住宅）或 `StaticBroadcastISPIP`（广播住宅），通过 `request.parameters.days` 选择 30、90、180、360 天。
- `purchase`：购买静态住宅。需要 `request.parameters.proxy_format`、`request.parameters.country_code`、`request.parameters.days`；数量使用统一请求的 `quantity`。默认关闭自动续费（`auto_extend: -1`）。
- `list`：根据购买订单号查询该订单实际分配的代理资源；这是把采购订单关联到一个或多个静态代理资源 ID 的必要步骤。
- `resource_get`：按静态代理 ID 查询连接信息和状态。
- `renew`：支持按天续费，官方文档列出的套餐周期为 30、90、180、360 天。

静态住宅价格取决于地区、产品类型和时长，地区列表与价格应以 `discover` 返回值为准。静态购买 API 先返回订单号，资源分配可能需要等待；采购订单不能直接当作代理资源 ID。

### 动态住宅

- `discover`：查询动态住宅流量套餐，返回流量额度、有效天数和供应商价格。
- `purchase`：购买动态住宅流量套餐。需要 `request.parameters.gigabyte` 和 `request.parameters.days`；套餐必须来自官方价格列表，当前供应商配置限制单次数量为 1。
- `resource_get`：按产品类型读取动态住宅账户详情。
- `account_get`：只读工作流，供管理/诊断场景查询动态住宅账户信息、流量使用量、连接线路和账号信息。

动态住宅支持国家/州/城市定位；连接参数支持按请求轮转，或 1～120 分钟粘性会话。可用地区应以供应商地区查询接口为准。

**重要限制：** 官方动态住宅详情接口的请求体只接受产品类型，不接受订单号或代理资源 ID；因此当前 API 文档不能证明每笔购买都能独立映射到一个独立用户资源。动态住宅不能仅凭订单号就按多用户独立资源履约。在供应商提供可按订单/资源 ID 查询的接口，或确认账户级流量池的隔离与分配规则之前，SUI 不应将动态住宅 SKU 开放为自动交付商品。

## 产品范围

本配置只纳入 OnesProxy 的住宅产品：

- 静态原生 ISP 住宅。
- 静态广播 ISP 住宅。
- 动态住宅。

静态机房代理、动态手机代理不是住宅 IP，不纳入住宅 IP 商品。共享/独享也不是 OnesProxy 住宅 API 中已确认的标准可选参数，不能仅凭营销页的定制描述就生成 SKU。

## UST 生命周期边界

- 静态住宅采购返回订单号；通过 `list` 按订单号解析实际代理资源 ID 后，才能保存外部资源关联。
- 动态住宅详情接口当前为账户级查询，不能安全地假设每笔订单都有独立资源。
- 不配置释放：当前接入范围没有确认供应商释放接口。
- 静态续费使用现有代理 ID；动态住宅续费暂不配置。
- 供应商写请求的幂等和结果未知保护由 UST 负责；SUI 不得在结果未知时更换幂等键盲目重购。
- 真实购买会产生费用，且官方说明正式售出的代理不接受退款或更换。本次没有执行真实购买，也没有使用真实凭证做端到端验证。

## 官方文档

- [OnesAPI 通用规范](https://help.onesproxy.com/docs/onesAPI-jie-kou-wen-dang-gui-fan)
- [产品介绍](https://help.onesproxy.com/docs/chan-pin-jie-shao)
- [新购静态类型代理](https://help.onesproxy.com/docs/xin-gou-jing-tai-lei-xing-dai-li)
- [静态代理套餐单价表](https://help.onesproxy.com/docs/huo-qu-jing-tai-lei-xing-dai-li-tao-can-dan-jia-biao)
- [静态代理列表信息](https://help.onesproxy.com/docs/huo-qu-jing-tai-lei-xing-dai-li-lie-biao-xin-xi)
- [静态代理详细信息](https://help.onesproxy.com/docs/huo-qu-jing-tai-xing-dai-li-xiang-xi-xin-xi)
- [续费静态类型代理](https://help.onesproxy.com/docs/xu-fei-jing-tai-lei-xing-dai-li)
- [动态住宅流量套餐价格](https://help.onesproxy.com/docs/huo-qu-dong-tai-dai-li-liu-liang-tao-can-jia-ge-lie-biao)
- [动态住宅可用地区](https://help.onesproxy.com/docs/huo-qu-dong-tai-zhu-zhai-dai-li-ke-yong-di-qu)
- [动态代理详细信息](https://help.onesproxy.com/docs/huo-qu-dong-tai-lei-xing-dai-li-xiang-xi-xin-xi)
- [动态代理粘性和轮转周期](https://help.onesproxy.com/docs/dong-tai-dai-li-nian-xing-he-lun-zhuan-zhou-qi-gong-neng)
