# 运行时配置目录

所有随程序分发的 YAML 配置统一放在本目录。

```text
config/
  capabilities/
    <capability>.yaml
  providers/
    <provider-id>/
      provider.yaml
      products.yaml
      workflows/
        *.yaml
```

## 已提供供应商配置

- [Vultr](providers/vultr/)：VPS 套餐发现和创建配置；真实 API 端到端验证待完成。
- [Example](providers/example/)：格式示例，使用 `.invalid` 域名，不可用于真实采购。
- 完整清单见 [docs/SUPPORTED_PROVIDERS.md](../docs/SUPPORTED_PROVIDERS.md)。

## 当前已实现：
- capabilities/*.yaml：受限 v1 Capability Registry。
- providers/<id>/provider.yaml：严格加载、API 主机/认证/operation 安全校验。
- providers/<id>/products.yaml：商品条目及能力引用、属性校验。
- provider.yaml operation 的 request_mapping、query_mapping、response_mapping、response_defaults、response_collection_path / response_item_mapping / response_item_defaults；Provider categories 和 max_quantity；采购请求的 parameters。

`workflows/` 目录为完整 Workflow DSL 预留，当前不会被执行。示例供应商使用保留的 `.invalid` 域名，不能用于真实采购。

安装时必须将整个 config/ 目录复制到 share/unified-cloud-buyer/config/。升级时跳过已存在文件，保留用户自定义配置；卸载程序不删除配置目录。
