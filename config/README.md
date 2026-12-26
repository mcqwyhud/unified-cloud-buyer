# 供应商运行配置目录

UST 主运行配置文件为安装目录中的 `ust.yaml`（参见仓库根目录的 `ust.example.yaml`）。其中 `paths.provider_config_dir` 指向本目录，`paths.database` 指向 SQLite 状态数据库。相对路径相对于 `ust.yaml` 所在目录解析。

本目录只负责供应商定义、能力 Schema 和供应商凭证，不存放 UST 全局运行参数。

供应商配置、请求模板和本地凭证统一放在本目录。真实凭证只保存在本机 credentials.yaml，不能提交到 Git。

```text
config/
  credentials.example.yaml
  credentials.yaml              # 本地文件，Git 忽略
  capabilities/                 # 可选的通用属性 Schema
  providers/
    <provider-id-or-localized-name>/
      provider.yaml
      workflows/
        discover.yaml           # 按需创建
        purchase.yaml           # 按需创建
        resource_get.yaml       # 按需创建
        renew.yaml              # 按需创建
        release.yaml            # 按需创建
        <read-operation>.yaml   # 其他只读工作流，如 list/balance
        templates/*.json
```

## 配置规则

- provider.yaml 保存供应商身份、API 基础设置及凭证引用，不保存真实密钥。
- credentials.yaml 集中保存 API Token、API Key、Basic 凭证、自定义 HTTP 头或阿里云 RPC AccessKey；采用可人工直接编辑的明文 YAML，不做静态加密或解密。
- 一个 workflow YAML 描述一次 HTTP API 调用；一个 workflow 可通过 body_file 引用独立 JSON 请求体模板。
- 文件存在即表示配置了该操作；不支持的操作不创建文件。
- 不创建 products.yaml；商品、套餐和 SKU 由 discover API 实时返回。没有 discover 工作流的供应商由上层手工维护目录。
- 新供应商原则上只需要新增配置，不需要新增供应商专属 Go 代码。
- 模板占位符只支持安全路径引用，不执行脚本或表达式。
- provider.call 仅执行 effect: read 工作流；provider.execute 仅执行受限 effect: write 工作流。采购、续费、释放和资源查询等专用操作不能借通用入口绕过生命周期校验。

## 当前供应商配置目录

- [Vultr](providers/vultr/)：套餐发现、购买、实例列表/查询和释放。
- [UpCloud](providers/upcloud/)：套餐发现（含按 zone 补充价格）、购买、服务器查询和释放。
- [阿里云 ECS](providers/阿里云/)：规格发现、按量购买、资源详情/磁盘补充查询和释放。
- [阿里云域名](providers/阿里云域名/)：域名注册购买。
- [OnesProxy 静态住宅](providers/OnesProxy静态住宅/)：发现、购买、订单资源列表、查询、续费及只读辅助查询。
- [OnesProxy 动态住宅](providers/OnesProxy动态住宅/)：发现、购买、账户/资源查询、地区、连接和子账户只读查询。
- [Rainproxy](providers/Rainproxy/)：静态 Dedicated ISP IP 发现和购买。
- [Example](providers/example/)：格式示例，使用 .invalid 域名，不可用于真实采购。

完整操作范围及限制见 [供应商清单](../docs/SUPPORTED_PROVIDERS.md)。

## 凭证配置

首次配置时复制示例文件：

```sh
cp config/credentials.example.yaml config/credentials.yaml
chmod 600 config/credentials.yaml
```

在 credentials.yaml 中填写真实密钥。文件已加入 .gitignore；不要提交或发送给他人。程序不会从环境变量读取供应商 API 凭证。缺少凭证时，相关 API 调用会失败关闭。

安装时按安装包说明复制整个 config/ 目录。升级时应保留现有 credentials.yaml 和用户自定义供应商配置；卸载程序不应擅自删除用户配置。
