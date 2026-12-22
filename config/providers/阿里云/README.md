# 阿里云 ECS 配置

此目录通过阿里云 ECS 官方 RPC API 配置接入，不包含阿里云专属业务代码。

## 已配置操作

- `discover`：发现可购买的实例规格。
- `purchase`：创建按量付费 ECS 实例。
- `resource_get`：按实例 ID 查询实例属性。
- `release`：释放实例。

## 实例查询返回信息

`resource_get` 先调用官方 `DescribeInstanceAttribute`，再通过通用 `enrichments` 查询操作系统和磁盘详情，最终合并到同一个通用资源：

- 基础信息：实例名称、主机名、序列号、状态、创建时间、到期时间。
- 规格信息：地域、可用区、实例规格、CPU、内存、镜像 ID。
- 网络信息：网络类型、公网/私网 IP 列表、VPC、交换机、NAT IP。
- 公网配置：公网入/出带宽上限、计费方式、EIP 地址/带宽/分配 ID。
- 其他配置：计费类型、安全组、I/O 优化、停机模式、突发性能模式、宿主机信息、锁定原因、Jumbo Frame。
- 操作系统：通过 `DescribeInstances` 返回 `OSName`、`OSNameEn`、`OSType`，映射到 `attributes.os_instances[]`（单实例查询正常应只有一项）。
- 磁盘明细：通过 `DescribeDisks` 返回磁盘 ID、名称、系统盘/数据盘类型、容量、状态、性能等级、加密、挂载设备、创建/挂载/卸载时间及 IOPS 等，合并到 `attributes.disks[]`。

所有产品字段都由 `resource_get.yaml` 映射到动态 `attributes`，Runtime 不认识或硬编码这些字段。

## 当前边界


- 磁盘明细通过通用 `enrichments` 能力查询；若 RAM 账号没有 `ecs:DescribeDisks` 权限，资源查询会明确报错。
- 登录密码不会由实例属性查询接口返回；不要期待查询接口返回创建时的密码。
- IP 字段按阿里云响应原样返回为数组/对象，不在 Runtime 中擅自挑选或转换成单个 IP。
- 查询需要对应实例所在地域及实例 ID的 RAM 读取权限；本工作流的 DescribeInstanceAttribute 请求本身只需要 InstanceId。

## 凭证

在仓库根目录的 `config/credentials.yaml` 中配置 `aliyun.main.access_key_id` 和 `access_key_secret`。真实凭证文件不得提交到 Git。
