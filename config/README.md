# 运行时配置目录

供应商配置、请求模板和本地凭证统一放在本目录。真实凭证只保存在本机 credentials.yaml，不能提交。

```text
config/
  credentials.example.yaml
  credentials.yaml              # 本地文件，Git 忽略
  capabilities/
    <capability>.yaml
  providers/
    <provider-id>/
      provider.yaml
      products.yaml                 # 可选
      workflows/
        discover.yaml               # 按需创建
        purchase.yaml               # 按需创建
        resource_get.yaml           # 按需创建
        renew.yaml                  # 按需创建
        release.yaml                # 按需创建
        templates/*.json
```

## 配置规则

- provider.yaml 只保存供应商身份、API 基础设置及凭证引用，不保存密钥。
- credentials.yaml 集中保存 API Token、API Key 或 Basic 用户名/密码。
- 一个 API 操作对应一个 workflow YAML。
- 一个 workflow 可通过 body_file 引用独立 JSON 请求体模板。
- 文件存在即表示支持该操作；不支持的操作不创建文件。\n- 不创建 products.yaml；商品、套餐和 SKU 由 discover API 实时返回。
- 新供应商原则上只需要新增配置，不需要新增 Go 代码。
- 模板占位符只支持安全路径引用，不执行脚本或表达式。

## 已提供供应商配置

- [Vultr](providers/vultr/)：套餐发现、创建、实例查询和实例释放配置；真实 API 端到端验证待完成。
- [UpCloud](providers/upcloud/)：套餐发现、创建、实例查询和实例释放配置；真实 API 端到端验证待完成。
- [Example](providers/example/)：格式示例，使用 .invalid 域名，不可用于真实采购。
- 完整清单见 [供应商清单](../docs/SUPPORTED_PROVIDERS.md)。

安装时必须将整个 config/ 目录复制到 share/unified-service-tool/config/。升级时跳过已存在文件，保留用户自定义配置；卸载程序不删除配置目录。


## 配置凭证

首次配置时复制示例文件：

```sh
cp config/credentials.example.yaml config/credentials.yaml
chmod 600 config/credentials.yaml
```

在 credentials.yaml 中填写真实密钥。文件已加入 .gitignore，不要提交或发送给他人。程序不会从环境变量读取供应商 API 凭证。缺少凭证时，相关 API 调用会失败关闭。
