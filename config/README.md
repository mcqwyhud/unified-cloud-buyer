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

当前已实现：
- capabilities/*.yaml：受限 v1 Capability Registry。
- providers/<id>/provider.yaml：严格加载、API 主机/认证/operation 安全校验。
- providers/<id>/products.yaml：商品条目及能力引用、属性校验。
- provider.yaml operation 的 request_mapping、query_mapping、response_mapping 和 response_collection_path / response_item_mapping。

`workflows/` 目录为完整 Workflow DSL 预留，当前不会被执行。示例供应商使用保留的 `.invalid` 域名，不能用于真实采购。

安装时必须将整个 config/ 目录复制到 share/unified-cloud-buyer/config/。升级时跳过已存在文件，保留用户自定义配置；卸载程序不删除配置目录。
