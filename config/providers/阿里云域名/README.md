# 阿里云域名

当前仅配置域名注册（购买）工作流。

## 支持的操作

- `purchase`：调用 `SaveSingleTaskForCreatingOrderActivate` 提交单个域名注册任务。

未配置发现、资源查询、续费或释放工作流；没有对应工作流文件即表示当前不支持这些操作。

## 购买参数

| 参数 | 必填 | 说明 |
|---|---|---|
| `domain_name` | 是 | 要注册的域名 |
| `registrant_profile_id` | 是 | 已完成实名认证的域名信息模板 ID |
| `subscription_duration` | 否 | 注册年限，阿里云默认 1 年，最多 10 年 |
| `enable_domain_proxy` | 否 | 是否启用域名隐私保护 |
| `permit_premium_activation` | 否 | 是否允许注册白金词 |

阿里云自 2022 年 3 月 1 日起要求通过已实名认证的域名信息模板关联持有者信息。配置因此将 `registrant_profile_id` 设为必填，不使用已废弃的直接传入持有人信息方式。

## 异步任务

注册接口返回 `TaskNo`，表示注册任务编号，不代表域名已经注册成功。阿里云文档要求通过 `QueryTaskDetailList` 查询任务执行结果。本目录暂未配置任务查询工作流，因此调用方必须把购买结果理解为“任务已受理”，不能将其当作域名已成功注册。

## 凭证

在 `config/credentials.yaml` 中配置：

```yaml
providers:
  aliyun-domain:
    main:
      access_key_id: "你的阿里云 AccessKey ID"
      access_key_secret: "你的阿里云 AccessKey Secret"
```

建议使用权限最小化的 RAM 用户。域名注册可能产生实际费用；本次配置生成和校验不调用真实购买 API。

## 官方文档

- [提交域名注册任务](https://help.aliyun.com/zh/dws/developer-reference/api-domain-2018-01-29-savesingletaskforcreatingorderactivate)
- [域名服务 OpenAPI 集成概览](https://help.aliyun.com/zh/dws/developer-reference/call-openapi)
