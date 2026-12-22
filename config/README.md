# 运行时配置目录

所有随程序分发的 YAML 配置统一放在本目录。

目录约定：

```text
config/
  providers/
    <provider-id>/
      provider.yaml
      products.yaml
      workflows/
        *.yaml
  capabilities/
    *.yaml
```

当前仅实现 `providers/<provider-id>/provider.yaml` 的首版加载器和 HTTP Runtime 基础层；products、workflows、capabilities 仍在开发中。

`providers/example/provider.yaml` 是不可用于真实采购的格式示例，域名使用保留的 `.invalid` 后缀。

安装时必须将整个 `config/` 目录复制到安装前缀下的 `share/unified-cloud-buyer/config/`。请勿只复制可执行文件。
