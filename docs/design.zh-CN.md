# 设计

[English](design.md) | 简体中文

本文说明这个 provider 生成什么、资源和函数怎样工作，以及有意不做的事。添加资源、函数或属性之前
先读这里。与本文矛盾的改动，先改本文。

## 目标

这个 provider 在 Terraform 里生成 [WireGuard](https://www.wireguard.com/) 的密钥，让配置
WireGuard 的东西（cloud-init、`templatefile`、Ansible inventory、路由器的 provider）从 Terraform
拿到密钥，而不是手动运行 `wg genkey`：

- 私钥和它的公钥；
- 预共享密钥（preshared key）；
- 私钥对应的公钥，作为函数。

它不做：

- 配置 WireGuard：接口、peer、路由和配置文件。`wg0.conf` 用 `templatefile` 渲染；主机归
  cloud-init、Ansible 或路由器的 provider 管。
- 分配地址或端口。
- 把密钥存到别处。把密钥放进密钥管理服务，是那个服务的 provider 的资源。

provider 支持 Terraform 1.8 及以上（provider 定义的函数）。它的用户是作者自己的 WireGuard 网络，
某个网络需要时才添加资源、函数或属性。

## 资源和函数

| 名称 | 生成 | 对应的 `wg` 命令 | import ID |
|---|---|---|---|
| `wireguard_private_key` | 私钥和它的公钥 | `wg genkey`、`wg pubkey` | 私钥 |
| `wireguard_preshared_key` | 预共享密钥 | `wg genpsk` | 预共享密钥 |
| `provider::wireguard::public_key(private_key)` | 私钥对应的公钥 | `wg pubkey` | — |

没有 data source。

## 原则

### 密钥和 `wg` 生成的一样

- 密钥是 32 字节，用带填充的标准 Base64 编码，共 44 个字符。`wg genkey`、`wg genpsk` 和
  `wg pubkey` 输出的是这个格式，`wg` 和 `wg-quick` 读的也是。
- 私钥是 `crypto/rand` 生成的 32 个随机字节，按 X25519 的要求 clamp，和 `wg genkey` 一样。
  预共享密钥是 32 个随机字节。公钥是私钥和基点的 X25519 结果。
- provider 读入的密钥（函数参数、import ID）按 `wg` 的方式检查：Base64 的填充位必须是零，解码后
  正好 32 字节。结尾的换行会被忽略，所以 `file("server.key")` 和 `wg pubkey < server.key` 一样能用。
  没有 clamp 的私钥也接受，`wg` 同样接受：X25519 会对它做 clamp。state 里保存的总是那 44 个字符，
  不带换行。
- 名称用 WireGuard 的叫法：private key、public key、preshared key。

### 只生成一次，保存在 state 里

- 密钥在资源创建时生成，而且只在这时生成。读取和更新资源都不会改变它。销毁资源只是把密钥从 state
  里移除，不做别的事：密钥不存在于别处，provider 没有东西可删。
- 私钥和预共享密钥在 state 里：只有这样，Terraform 每次运行才能把同一个密钥交给所有需要它的地方。
  它们是 `Sensitive` 属性，plan 和 output 会隐藏它们，但 state 里是明文，state 要加密保存。公钥不是
  敏感值。
- 关于密钥的错误信息从不重复密钥本身。

### 轮换

- 新密钥就是替换资源。修改 `keepers`（字符串 map）会替换资源，例如
  `keepers = { rotation = "2026-12" }`。`lifecycle { replace_triggered_by = [...] }` 在另一个资源
  变化时替换它，`terraform apply -replace` 立即替换它。
- 只有从一个 map 改成另一个 map 才会替换密钥。原来没有 `keepers` 时设置它，或者删掉它，都是原地
  更新：可以给 import 进来的密钥、或者设置 keepers 之前就有的密钥加上 `keepers`，而不轮换密钥。
  `keepers` 不能是空 map；不设置就表示没有。
- plan 时 map 未知、或者其中有未知值，并且 state 里有 keepers，就会替换密钥：新的值可能不同。
- 没有原地重新生成，这和 PBS token 的 `secret_version` 不同：Terraform 之外没有东西持有这个密钥，
  替换资源不会丢失任何东西。

### import

- import 用来接管已有的密钥，例如主机 `wg0.conf` 里的密钥。import ID 就是密钥本身：
  `wireguard_private_key` 用私钥，`wireguard_preshared_key` 用预共享密钥。import 进来的密钥没有
  keepers。
- Terraform 会在输出里显示 import ID，它也会出现在保存命令或 `import` 块的地方：shell 历史、配置。
  从文件读取它，例如 `terraform import wireguard_private_key.server "$(cat server.key)"`，并把输出
  当作机密。

### 函数

- 函数是纯函数：相同的参数得到相同的结果。所以没有生成密钥的函数；生成密钥是资源的事。
- 参数不合法时返回参数错误，说明哪里不对，但不重复参数的值。

### 版本

- state 是生成的密钥唯一的副本，丢了就等于轮换密钥。所以即使在 1.0 之前，修改资源 schema 的版本
  也会迁移已有资源的 state（schema version 和 state upgrader），升级 provider 永远不会轮换密钥。
  需要修改配置的变更会写在 changelog 里。
- 0.2.0 从两个资源中删除 `id` 和 `rotation`。state 里的 `rotation` 移进 `keepers`，成为
  `keepers.rotation`：配置里的 `rotation = "x"` 改成 `keepers = { rotation = "x" }`，和其他
  keepers 合并。

## 保证与限制

- 密钥只在资源被替换时改变：`keepers` 改变、`replace_triggered_by` 引用的资源改变、`-replace`，
  或者销毁后重新创建。
- 按 changelog 修改配置之后，升级 provider 永远不会轮换密钥。
- 在一次 apply 里删掉 `keepers`，之后再设置成别的值，不会轮换密钥：两次变化都不是从一个 map 改成
  另一个 map。
- 销毁资源不会让使用这个密钥的 peer 失效。provider 不知道密钥在哪里使用，也不知道它是否泄露。
- state 里的私钥和预共享密钥是明文。

## 代码结构

```text
internal/wgkey/                  generating, encoding and deriving keys; no Terraform packages
internal/provider/               the provider and the registration of resources and functions
internal/resources/privatekey/   one package per resource: schema, CRUD, import, state upgrade, tests
internal/resources/presharedkey/
internal/resources/keepers/      the keepers attribute that both resources share
internal/functions/publickey/    the public_key function
internal/acctest/                what the acceptance tests share
```

- provider 只用 Terraform Plugin Framework（protocol 6）。
- `internal/wgkey` 不引用 Terraform 的包，输入和输出都是 Go 字符串。资源和函数负责把它们转换成
  Terraform 的值和错误。

## 测试

测试需要 Go 和 Terraform，兼容性测试还需要 wireguard-tools 里的 `wg`。本地和 CI 的运行方式相同。

- 单元测试覆盖 `internal/wgkey`：RFC 7748 的 X25519 测试向量（`wg pubkey` 给出的结果也一样），以及
  不合法的密钥：Base64 错误、填充位不为零、长度不对、密钥前后有多余字符。
- 兼容性测试运行 `wg`：provider 生成的密钥，公钥必须和 `wg pubkey` 给出的一样；`wg genkey` 生成的
  密钥，provider 算出的公钥也必须一样。没有安装 `wg` 时跳过，但在 CI 里（设置了 `CI`）不跳过，CI 会
  安装 wireguard-tools。
- 验收测试（`TF_ACC`）运行 Terraform。每个资源都测试：创建、keepers 不变时 plan 为空、keepers 改变
  时替换、添加或删除 keepers 时原地更新、用 CLI 和 `import` 块 import，以及从 0.1.0（从 Registry
  安装）升级后密钥不变。`public_key` 函数必须给出和资源的 `public_key` 相同的值。CI 用支持的最旧
  Terraform 和最新版各跑一遍。
- 文档里的示例都在测试中运行。

## 文档

- Registry 文档由 `tfplugindocs` 根据 schema 描述和示例生成，说明每个资源、函数和属性是什么。
- 本文说明为什么，以及 provider 不做什么。本文有英文和中文两份，标题结构相同。

## 发布

- 版本遵循 SemVer，tag 是 `vX.Y.Z`。GoReleaser 构建发布，并用 GPG 签名校验和文件，这是
  Terraform Registry 的要求。provider 以 `eyebrowkang/wireguard` 发布，平台和 0.1.0 相同：Linux、
  macOS、Windows 和 FreeBSD，Go 支持的 amd64、arm64、386 和 arm。
- 每个用户能看到的变更都有 changelog 条目。

## 不在范围内

- 配置 WireGuard、它的主机和配置文件（[目标](#目标)）。
- 分配地址和端口。
- 生成密钥的函数：函数是纯函数。
- ephemeral resource。不在 state 里的密钥每次运行都是新的：它只能用于别的 provider 的 write-only
  属性，而且它的公钥无法保留。需要单独设计。
- 其他编码（十六进制、原始字节）和其他 VPN 的密钥。
