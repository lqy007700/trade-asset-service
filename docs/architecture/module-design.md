# 账户资产核心项目模块设计

## 1. 设计目标

这份文档用于定义当前项目的模块边界、推荐目录结构、核心接口和模块之间的协作方式。

目标不是一次性覆盖整个交易所，而是为第一版可落地的账户资产核心服务提供实现蓝图。

设计原则：

- 先保证边界清晰，再考虑功能扩展
- 先实现资金主链路，再补外围能力
- 先保证账务一致性，再追求分布式复杂度
- 对外系统尽量通过接口解耦

## 2. 模块划分

当前项目建议拆成 7 个核心模块。

### 2.1 Account 模块

职责：

- 管理用户资金账户
- 管理币种账户
- 维护可用余额和冻结余额
- 提供余额查询能力

核心对象：

- UserAccount
- AssetAccount
- Balance

说明：

这是项目的基础模块，所有资金动作最终都会落到这里。

### 2.2 Permission 模块

职责：

- 校验用户是否具备交易权限
- 校验是否允许提币
- 校验是否允许划转
- 对接外部风控结果

核心对象：

- PermissionProfile
- RiskCheckResult

说明：

当前项目只实现权限消费和基础开关，不实现完整风控引擎。

### 2.3 Order Funds 模块

职责：

- 下单前验资
- 冻结下单资金
- 撤单解冻
- 成交后的资金扣减或释放

核心对象：

- OrderHold
- FreezeRecord
- TradeSettlementRequest

说明：

这个模块负责订单链路中的资金动作，不负责订单撮合。

### 2.4 Funds Operation 模块

职责：

- 账户间划转
- 充值入账
- 提币申请
- 提币审核状态流转

核心对象：

- TransferOrder
- DepositRecord
- WithdrawOrder

说明：

这个模块主要处理非撮合场景下的资金操作。

### 2.5 Ledger 模块

职责：

- 记录资金流水
- 建立账本条目
- 提供审计和对账基础数据

核心对象：

- LedgerEntry
- Journal
- AssetChangeLog

说明：

任何资产变化都必须先定义账务动作，再考虑业务动作。

### 2.6 Airdrop 模块

职责：

- 创建空投任务
- 批量发放资产
- 记录发放进度
- 失败重试与补偿

核心对象：

- AirdropTask
- AirdropExecution
- AirdropRecipient

说明：

这个模块是运营资金能力的第一版落点。

### 2.7 Transaction Coordinator 模块

职责：

- 幂等控制
- 防重
- 事务日志
- TCC 或补偿任务
- Outbox 事件投递

核心对象：

- IdempotencyRecord
- TxLog
- OutboxEvent
- CompensationTask

说明：

这是资金系统的稳定性核心模块，不直接承载业务，但所有关键流程都会依赖它。

## 3. 模块关系

推荐按下面的关系理解：

```text
Permission
    |
    v
Application Service
    |
    +----> Account
    +----> Order Funds
    +----> Funds Operation
    +----> Airdrop
    +----> Ledger
    +----> Transaction Coordinator
```

约束关系：

- Account 是资金状态的唯一真实来源
- Ledger 是资产变化的唯一审计来源
- Transaction Coordinator 是关键链路的一致性控制入口
- Permission 只提供判断结果，不直接修改资产

## 4. 推荐 Go 目录结构

第一版建议使用下面的目录结构：

```text
bybit/
├── cmd/
│   └── api/
│       └── main.go
├── docs/
│   └── architecture/
│       ├── project-boundary.md
│       └── module-design.md
├── internal/
│   ├── app/
│   │   ├── command/
│   │   ├── query/
│   │   └── service/
│   ├── domain/
│   │   ├── account/
│   │   ├── permission/
│   │   ├── orderfunds/
│   │   ├── funds/
│   │   ├── ledger/
│   │   ├── airdrop/
│   │   └── txcoord/
│   ├── port/
│   │   ├── repository/
│   │   ├── risk/
│   │   ├── wallet/
│   │   ├── oms/
│   │   └── eventbus/
│   ├── infra/
│   │   ├── persistence/
│   │   ├── cache/
│   │   ├── mq/
│   │   ├── scheduler/
│   │   └── idgen/
│   └── transport/
│       ├── http/
│       └── dto/
└── go.mod
```

### 4.1 目录说明

`cmd/api`

- 程序入口
- 启动 HTTP 服务
- 装配依赖

`internal/app`

- 应用服务层
- 编排业务流程
- 不直接持久化数据

`internal/domain`

- 放领域模型、领域服务、聚合根和业务规则
- 不依赖具体基础设施

`internal/port`

- 放外部依赖接口
- 用于隔离 OMS、钱包、风控、MQ、仓储实现

`internal/infra`

- 放数据库、缓存、MQ、调度任务等基础设施实现

`internal/transport`

- 放 HTTP handler、请求响应 DTO、参数校验转换

## 5. 第一版建议实现的应用服务

建议先定义下面这些应用服务。

### 5.1 AccountAppService

接口建议：

- CreateAccount
- GetAccount
- GetBalance

### 5.2 OrderFundsAppService

接口建议：

- ReserveForOrder
- ReleaseOrderHold
- SettleOrderTrade

### 5.3 FundsAppService

接口建议：

- Transfer
- CreditDeposit
- ApplyWithdraw
- ApproveWithdraw
- RejectWithdraw

### 5.4 AirdropAppService

接口建议：

- CreateAirdropTask
- ExecuteAirdropBatch
- RetryAirdropBatch

### 5.5 IdempotencyAppService

接口建议：

- CheckAndLockRequest
- MarkSuccess
- MarkFailure

## 6. 核心领域接口建议

下面的接口只定义职责，不绑定具体实现。

### 6.1 AccountRepository

职责：

- 保存账户
- 查询账户
- 更新余额
- 加锁读取账户资产

建议方法：

- FindUserAccount
- FindAssetAccount
- SaveAssetAccount
- LockAssetAccount

### 6.2 LedgerRepository

职责：

- 保存账本条目
- 查询流水
- 根据业务单号检索账务记录

建议方法：

- AppendEntries
- ListEntriesByAccount
- GetEntriesByBizID

### 6.3 IdempotencyRepository

职责：

- 保存幂等记录
- 锁定请求
- 更新幂等执行状态

建议方法：

- TryAcquire
- MarkDone
- MarkFailed
- GetByKey

### 6.4 RiskPort

职责：

- 获取外部风险校验结果

建议方法：

- CheckTradePermission
- CheckWithdrawPermission
- CheckTransferPermission

### 6.5 WalletPort

职责：

- 查询提币链路状态
- 向钱包域发送提币请求

建议方法：

- SubmitWithdraw
- GetWithdrawStatus

### 6.6 OmsPort

职责：

- 接收订单状态或成交结果
- 向 OMS 返回资金动作结果

建议方法：

- NotifyFundsReserved
- NotifyFundsReleased
- NotifyTradeSettled

## 7. 核心业务链路与模块归属

### 7.1 开户

参与模块：

- Account
- Ledger

说明：

开户时初始化用户资金账户和默认币种账户，必要时记录初始化账务事件。

### 7.2 下单冻结

参与模块：

- Permission
- Order Funds
- Account
- Ledger
- Transaction Coordinator

说明：

先校验交易权限，再校验可用余额，之后执行冻结和流水记录。

### 7.3 撤单解冻

参与模块：

- Order Funds
- Account
- Ledger
- Transaction Coordinator

说明：

根据订单冻结记录释放剩余冻结金额，并落账。

### 7.4 成交落账

参与模块：

- Order Funds
- Account
- Ledger
- Transaction Coordinator

说明：

消费成交结果，完成冻结扣减、资产增加或费用扣除。

### 7.5 划转

参与模块：

- Permission
- Funds Operation
- Account
- Ledger
- Transaction Coordinator

说明：

划转本质上是一笔双边记账，需要同时保证转出和转入一致。

### 7.6 充值入账

参与模块：

- Funds Operation
- Account
- Ledger
- Transaction Coordinator

说明：

充值由外部钱包系统或监听系统通知，本项目负责资金入账和流水记录。

### 7.7 提币申请

参与模块：

- Permission
- Funds Operation
- Account
- Ledger
- Transaction Coordinator
- WalletPort

说明：

提币申请通常先冻结资产，审核通过后再交给钱包系统出账。

### 7.8 空投发放

参与模块：

- Airdrop
- Account
- Ledger
- Transaction Coordinator

说明：

空投是批量资金发放任务，重点在批量执行、失败重试和进度追踪。

## 8. 哪些能力第一版先不做

为了控制范围，第一版建议先不做下面这些复杂能力：

- 多账本体系
- 多租户隔离
- 分库分表
- 复杂手续费引擎
- 完整 TCC 框架
- 通用规则引擎
- 钱包签名与广播
- 合约保证金和持仓结算

这些能力可以在第一版稳定之后继续扩展。

## 9. 实现顺序建议

推荐按下面顺序推进：

1. Account + Ledger 基础模型
2. 开户、查询余额
3. 下单冻结、撤单解冻
4. 划转、充值入账
5. 提币申请与审核流转
6. 空投任务
7. 幂等、补偿、Outbox
8. 接入 Redis、MQ、数据库

## 11. 当前代码架构图（asset-service）

> 说明：当前仓库已收敛为 asset-service，本地仅承载资产账本能力；订单资金链路已拆分到独立 `order-funds-service`。

```mermaid
flowchart TD
    A[cmd/api/main.go\n程序入口与依赖注入] --> B[internal/transport/http/server.go\nHTTP路由与协议层]
    B --> C[internal/app/service.AssetService\nasset façade]

    C --> D[internal/app/asset\n资产账本服务]
    D --> E[internal/app/permission\n风控准入适配]

    D --> F[internal/port/repository.Store]
    D --> G[internal/port/wallet.Service]
    E --> H[internal/port/risk.Service]

    F --> I[internal/infra/persistence/memory/store.go\n内存仓储实现]

    J[external: permission-service] -.通过 risk port 接入.-> H
    K[external: order-funds-service] -.与 asset-service 协作（跨服务）.-> B
```
