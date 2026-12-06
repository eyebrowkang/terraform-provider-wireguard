# WireGuard 密钥的 Terraform Provider

[English](README.md) | 简体中文

用 Terraform 生成 [WireGuard](https://www.wireguard.com/) 密钥：私钥和它的公钥，以及预共享密钥，
和 `wg genkey`、`wg pubkey`、`wg genpsk` 生成的一样。配置 WireGuard 的东西（cloud-init、
`templatefile`、Ansible inventory、路由器的 provider）再从 Terraform 拿到它们。

它支持 Terraform 1.8 及以上。[文档](https://registry.terraform.io/providers/eyebrowkang/wireguard/latest/docs)
说明每个资源和函数；[设计文档](docs/design.zh-CN.md)说明它们怎样工作，以及 provider 不做什么。

## 用法

```terraform
terraform {
  required_providers {
    wireguard = {
      source  = "eyebrowkang/wireguard"
      version = "~> 0.2"
    }
  }
}

resource "wireguard_private_key" "server" {}
resource "wireguard_private_key" "laptop" {}
resource "wireguard_preshared_key" "laptop" {}

# The server's side of the tunnel to the laptop.
locals {
  server_conf = <<-EOT
    [Interface]
    PrivateKey = ${wireguard_private_key.server.private_key}
    ListenPort = 51820

    [Peer]
    PublicKey    = ${wireguard_private_key.laptop.public_key}
    PresharedKey = ${wireguard_preshared_key.laptop.preshared_key}
    AllowedIPs   = 10.0.0.2/32
  EOT
}
```

密钥只在资源创建时生成一次，保存在 state 里。私钥和预共享密钥是敏感值，plan 和 output 会隐藏
它们，但 state 里是明文：state 要加密保存。

`provider::wireguard::public_key(private_key)` 返回不是 Terraform 生成的私钥的公钥，和
`wg pubkey` 一样。

### 轮换密钥

替换资源就会生成新密钥。修改 `keepers` 来轮换：

```terraform
resource "wireguard_private_key" "server" {
  keepers = {
    rotation = "2026-12"
  }
}
```

只有从一个 map 改成另一个 map 才会轮换密钥：给没有 `keepers` 的资源加上它，或者删掉它，密钥都
不变。`lifecycle { replace_triggered_by = [...] }` 和
`terraform apply -replace=wireguard_private_key.server` 也会轮换密钥。

### 已有的密钥

用 `terraform import` 把已有的密钥（例如主机 `wg0.conf` 里的密钥）交给 Terraform 管理。import ID
就是密钥本身，Terraform 会在输出里显示它，所以从文件读取，不要直接写在命令里：

```sh
terraform import wireguard_private_key.server "$(cat server.key)"
terraform import wireguard_preshared_key.laptop "$(cat laptop.psk)"
```

### 从 0.1.0 升级

0.2.0 会迁移 state，保留所有密钥。`rotation` 已删除：把 `rotation = "x"` 改成
`keepers = { rotation = "x" }`，和其他 keepers 合并，plan 就没有变更。`keepers = {}` 不再允许，
删掉它。[changelog](CHANGELOG.md) 列出了所有变更。

## 开发

- `make build`、`make test`：构建，运行单元测试。安装了 wireguard-tools 时会运行和 `wg` 的兼容性
  测试。
- `make testacc`：验收测试，使用 `PATH` 上的 Terraform。
- `make lint`：golangci-lint。
- `make docs`：根据 schema、`templates/` 和 `examples/` 重新生成 `docs/`。

发布由 GoReleaser 根据 `vX.Y.Z` tag 构建（[CHANGELOG.md](CHANGELOG.md)）。

## 许可证

[MPL-2.0](LICENSE)
