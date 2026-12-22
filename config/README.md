# 运行时配置目录

所有供应商 YAML 和 JSON 请求体模板统一放在本目录。

\`\`\`text
config/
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
\`\`\`

## 配置规则

- provider.yaml 只保存供应商身份、API 基础设置和认证。
- 一个 API 操作对应一个 workflow YAML。
- 一个 workflow 可通过 body_file 引用独立 JSON 请求体模板。
- 文件存在即表示支持该操作；不支持的操作不创建文件。
- 新供应商原则上只需要新增配置，不需要新增 Go 代码。
- 模板占位符只支持安全路径引用，不执行脚本或表达式。

## 已提供供应商配置

- [Vultr](providers/vultr/)：套餐发现、创建、实例查询和实例释放配置；真实 API 端到端验证待完成。\n- [UpCloud](providers/upcloud/)：套餐发现、创建、实例查询和实例释放配置；真实 API 端到端验证待完成。
- [Example](providers/example/)：格式示例，使用 .invalid 域名，不可用于真实采购。
- 完整清单见 [供应商清单](../docs/SUPPORTED_PROVIDERS.md)。

安装时必须将整个 config/ 目录复制到 share/unified-cloud-buyer/config/。升级时跳过已存在文件，保留用户自定义配置；卸载程序不删除配置目录。
