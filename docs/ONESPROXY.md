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

- `discover`：查询静态住宅套餐可用地区及价格。通过 `request.parameters.proxy_format` 选择 `StaticNativeISPIP`（原生住宅）或 `StaticBroadcastISPIP`（广播住宅），通过 `request.parameters.days` 选择 30、90、180、360 天。可选带宽包、业务标签和 UDP 参数也可传入发现请求。
- `purchase`：购买静态住宅。需要 `request.parameters.proxy_format`、`request.parameters.country_code`、`request.parameters.days`；数量使用统一请求的 `quantity`。默认关闭自动续费（`auto_extend: -1`），带宽包、业务标签、UDP 和备注为可选参数。
- `list`：根据购买订单号查询该订单实际分配的代理资源；这是把采购订单关联到一个或多个静态代理资源 ID 的必要步骤。
- `bandwidth_list`：按产品格式和地区查询可选带宽包及其美元价格。
- `label_list`：查询静态住宅可选业务标签及标签 ID。
- `resource_get`：按静态代理 ID 查询连接信息和状态。
- `balance`：查询 OnesProxy 主账户余额。
- `renew`：支持按天续费，官方文档列出的套餐周期为 30、90、180、360 天。

静态住宅价格取决于地区、产品类型、时长及可选服务，地区列表与基础价格应以 `discover` 返回值为准；可选带宽和业务标签分别以 `bandwidth_list`、`label_list` 返回值为准。静态购买 API 先返回订单号，资源分配可能需要等待；采购订单不能直接当作代理资源 ID。

### 动态住宅

- `discover`：查询动态住宅流量套餐，返回流量额度、有效天数和供应商价格。
- `purchase`：购买动态住宅流量套餐。需要 `request.parameters.gigabyte` 和 `request.parameters.days`；套餐必须来自官方价格列表，当前供应商配置限制单次数量为 1。
- `resource_get` / `account_get`：读取动态住宅账户详情、流量使用量、连接线路和账号信息。
- `balance`：查询 OnesProxy 主账户余额。
- `area_list`：根据国家和州查询可用地区层级。
- `generate`：根据动态代理资源 ID 生成连接信息，支持国家、州、城市、粘性/轮转、粘性分钟数、SOCKS5/HTTP、连接格式、生成数量、接入线路及子账户 ID。
- `subaccount_simple_list`：查询动态住宅代理下的子账户 ID 和连接用户名。
- `subaccount_list`：查询动态住宅代理下的子账户列表。
- `subaccount_detail`：查询单个子账户详情，包括分配额度、有效期和账号状态。

动态住宅支持按请求轮转，或 1～120 分钟粘性会话。子账户可采用定额分配或共享分配。官方 API 文档目前可确认子账户查询和连接生成接口；未发现可供当前 UST 工作流调用的子账户自动创建/分配接口。因此，若要给每位 SUI 用户隔离动态住宅流量，需要先在 OnesProxy 后台创建/分配子账户，再由 SUI 安全地关联对应子账户 ID。不能让多个用户共用主账户凭证并误认为流量已隔离。

## 产品范围

本配置只纳入 OnesProxy 的住宅产品：

- 静态原生 ISP 住宅。
- 静态广播 ISP 住宅。
- 动态住宅。

静态机房代理、动态手机代理不是住宅 IP，不纳入住宅 IP 商品。共享/独享也不是 OnesProxy 住宅 API 中已确认的标准可选参数，不能仅凭营销页的定制描述就生成 SKU。

## UST 生命周期边界

- 静态住宅采购返回订单号；通过 `list` 按订单号解析实际代理资源 ID 后，才能保存外部资源关联。
- 动态住宅连接生成必须使用已确认的代理资源 ID；如按用户隔离，还必须关联独立子账户 ID。
- 动态住宅子账户目前没有已确认的自动创建工作流，需先人工创建/分配；没有子账户隔离时，不应按独立用户额度销售。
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
- [动态代理生成连接信息](https://help.onesproxy.com/docs/sheng-cheng-dong-tai-lei-xing-dai-li-xin-xi)
- [动态代理粘性和轮转周期](https://help.onesproxy.com/docs/dong-tai-dai-li-nian-xing-he-lun-zhuan-zhou-qi-gong-neng)
- [子账户列表](https://help.onesproxy.com/docs/zi-zhang-hu-ID-lie-biao)
- [子账户详情](https://help.onesproxy.com/docs/zi-zhang-hu-xiang-xi-xin-xi)


## 目录发现价格语义

OnesProxy discover 返回的是供应商采购报价，不是 SUI 对用户的销售价格。当前静态和动态住宅发现结果在 attributes 中同时保留供应商原始报价字段，并提供统一字段：

- purchase_price：供应商报价数值。
- purchase_currency：采购报价币种（当前接口报价按 USD 处理）。
- purchase_unit：静态住宅为 per_proxy_per_selected_term（每个代理对应本次查询的所选期限），动态住宅为 package。
- price_role：固定为 supplier_purchase_cost，明确这不是零售价。

静态住宅报价查询需要指定产品格式和天数，报价还需结合地区、代理数量及可选附加服务解释；动态住宅报价按供应商流量套餐组合解释。调用方必须保留地区、产品格式、期限/流量和原始供应商产品标识，不能只按一个价格字段合并不同组合。采购报价缺失时应保持未知，不能默认为 0。

UST 不负责 SUI 的加价、售价、利润或商品发布。没有 discover 工作流的供应商仍然可以通过其已配置的购买/资源工作流接入；目录由上层系统手工维护。UST 的工作流文件缺失即表示该操作不支持，不应伪造一个空目录接口。


## 管理端目录同步调用

SUI 管理端通过 `ust tool provider.call -` 调用只读 `discover` 工作流。输入 `input.parameters` 提供本次查询条件；UST 同时将其暴露给 discover 请求模板的 `request.parameters`，不影响购买流程使用的专用 discover 逻辑。静态住宅必须传入线路对应的 `proxy_format` 和已选 `days`；动态住宅可传 `gigabyte` 筛选条件。该调用只读取目录，不执行购买。

没有 `discover` 工作流的供应商调用会返回明确的不支持错误。SUI 应允许管理员手工维护目录快照，而不是在 UST 中添加空的 discover 工作流。手工目录同样要求明确记录采购价、币种和计价单位。
