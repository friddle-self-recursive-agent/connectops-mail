# connectops-mail —— 邮件 connectOps（core_system）

邮件通知 connectOps 独立仓（命名规范 rule_eng.md 规则：新代码/新仓一律 `connectops-*`）。

**模块化拆分说明**：原 `common_connector` 仓已按模块逐个拆分、各自独立成仓——本仓为第一拆（邮件通知模块）；后续模块（feishu 等）各自独立 `connectops-*` 仓。依赖方向不变：本仓 → core_system_workservice 契约层（go.mod 以工作区路径 replace 解析，契约仓绝不 import 本仓）。

## 内容

| 项 | 说明 |
|---|---|
| mail（OpsConnector） | 通知邮件连接器：op=notify / send-email（op 词形=对外契约，改名会破坏 workservice 对账，恒不 renaming） |
| cmd/send-email | 部署侧直调入口（探针/装配两用 CLI；真实值全在部署侧环境/旗标） |
| objects/ | ConnectorOps + WorkService 声明面、Provider template（本仓首次补齐对象声明） |

## 契约（workservice connectors 包）

- **OpsConnector 五方法**：`Type / Version / Ops / Invoke / Probe`（Type=notify-email，Version=v0.1.0）。
- `mail` 包 init 自注册（`connectors.RegisterOpsConnector`）；注册原型零配置可查，真实实例=部署侧装配注入配置面。
- 出站信封消费面：`mail.FromEnvelope`（cored exec 出站桥 connectors.OutboundEnvelope → 调用参数）。

## 布局

```
mail/                    OpsConnector 实现（SMTP 邮件，package mail 与目录一致）
  notify.go              连接器主体（Invoke/Probe/secret 引用式解析）
  email.go               报文编码辅助（RFC 2047 主题 / base64 正文）
  register.go            契约注册（init 自注册）
  notify_test.go         假 SMTP 服务会话桩测试（8 例）
cmd/send-email/          部署侧直调入口 CLI
objects/                 connectOps 对象声明面
  connector-ops/connectops-mail.yaml      ConnectorOps + WorkService 六面体
  providers/provider-mail.template.yaml   Provider kind: email template
```

## 配置面（Provider/WorkService 声明，运行时值部署侧）

| 项 | 声明面 | 运行时实例 |
|---|---|---|
| SMTP 主机/端口 | 占位符 `<SMTP_HOST>`（465 implicit TLS） | 部署侧 Provider 配置 |
| 发件账号 | 占位符 `<SMTP_USER>` | 部署侧 Provider 配置 |
| 收件人清单 | 可配置（Provider 配置面 `to:`） | 部署侧默认值 |
| 授权码 | `secret: {source: "env:<SMTP_PASSWORD>"}` 引用式 | 部署侧 env（0600），值绝不入仓 |

## 红线

- **R-PUB-4 template/真实分离**：objects/providers 下只落 template（占位符/引用式 secret），真实 scheme（真实账号密码/主机）只存部署侧 secretstore/.env，零明文入库。
- 公开仓禁 IP/内网域名/真实路径/凭据取值/厂商选型名（core_design rule.md R-PUB-1）。
- 工作区 git 走 git@github.com（ssh.github.com:443 经代理），凭据由部署侧 .ssh/config 提供。
