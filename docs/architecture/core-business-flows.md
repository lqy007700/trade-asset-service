# 账户资产核心项目的 5 条核心业务主线

## 1. 先记住这 5 条主线

这个项目如果拆开看，最核心就是下面 5 条业务主线：

- 充值入账
- 下单冻结 / 撤单解冻 / 成交落账
- 提币申请 / 审核 / 出账
- 账户间划转
- 空投 / 活动发放

你后面做项目、写简历、讲面试，基本都围绕这 5 条展开。

## 2. 充值入账主线

### 2.1 谁发起

通常是钱包系统、充值监听系统，或者链上确认服务发起。

### 2.2 这个项目做什么

- 校验这笔充值是不是已经处理过
- 找到对应用户账户
- 增加用户可用余额
- 记录充值流水
- 更新账本

### 2.3 这条主线的核心价值

它负责把“链上资金变化”映射成“平台内部账户余额变化”。

也就是说：

链上已经确认到账了，
平台内部必须准确给用户加钱，而且不能重复加。

### 2.4 面试时怎么讲

充值入账链路的重点不在链上监听本身，而在入账幂等、到账确认和账本记录。

## 3. 下单冻结 / 撤单解冻 / 成交落账主线

### 3.1 谁发起

通常是 OMS 或交易服务发起。

### 3.2 下单冻结时做什么

- 校验用户是否有交易权限
- 校验用户余额是否充足
- 扣减可用余额
- 增加冻结余额
- 生成订单资金冻结记录
- 记录账本流水

### 3.3 撤单解冻时做什么

- 根据订单冻结记录找到剩余冻结金额
- 释放冻结余额
- 恢复可用余额
- 记录解冻流水

### 3.4 成交落账时做什么

- 接收成交结果
- 扣减已冻结的支付资产
- 增加收到的目标资产
- 记录成交相关账本流水

### 3.5 这条主线的核心价值

它负责保证：

- 下单时不会超额占用资金
- 撤单时不会少退钱
- 成交后资产变化准确

### 3.6 面试时怎么讲

这是最能体现“交易所资产中台”和“撮合系统边界”的一条主线。

你可以这样理解：

OMS 负责订单动作，
资产服务负责订单对应的资金状态变化。

## 4. 提币申请 / 审核 / 出账主线

### 4.1 谁发起

通常由用户提币申请触发，也会经过审核系统或风控系统。

### 4.2 提币申请时做什么

- 校验用户是否允许提币
- 校验余额是否足够
- 冻结提币金额
- 创建提币单
- 记录提币申请流水

### 4.3 审核通过时做什么

- 将冻结金额正式扣减
- 更新提币单状态
- 调用钱包系统发起出账
- 记录审核通过流水

### 4.4 审核拒绝时做什么

- 释放冻结金额
- 恢复可用余额
- 更新提币单状态
- 记录驳回流水

### 4.5 这条主线的核心价值

提币是高风险资金动作。

这条链路的重点不是“怎么广播链上交易”，而是：

- 提币前资金有没有锁住
- 审核拒绝后钱有没有退回
- 提币请求会不会重复执行

### 4.6 面试时怎么讲

提币链路适合重点讲权限、冻结模型、审核状态机、幂等和补偿。

## 5. 账户间划转主线

### 5.1 谁发起

通常由用户操作、内部资金调拨、交易账户和资金账户之间的迁移发起。

### 5.2 这个项目做什么

- 校验用户是否允许划转
- 校验转出账户余额
- 扣减转出账户可用余额
- 增加转入账户可用余额
- 记录双边账本流水

### 5.3 这条主线的核心价值

划转本质上是一笔内部账务动作。

重点是：

- 转出和转入必须同时成立
- 不能只扣不加
- 不能重复划转

### 5.4 面试时怎么讲

划转最适合讲双边记账、事务一致性和幂等设计。

## 6. 空投 / 活动发放主线

### 6.1 谁发起

通常由运营后台、活动系统或者奖励系统发起。

### 6.2 这个项目做什么

- 创建空投任务
- 拆分收件用户列表
- 批量给用户加余额
- 记录每个用户的发放流水
- 跟踪任务执行进度
- 对失败任务做重试或补偿

### 6.3 这条主线的核心价值

它负责大批量资金发放场景。

重点不是单笔转账，而是：

- 批处理能力
- 执行效率
- 失败恢复
- 防止重复发放

### 6.4 面试时怎么讲

空投链路适合讲批量任务拆分、重试、幂等和任务状态追踪。

## 7. 这 5 条主线分别体现什么能力

你可以这样记：

- 充值入账：体现入账幂等和账本记录
- 订单资金链路：体现余额冻结模型和交易资金控制
- 提币链路：体现高风险资金动作的状态管理
- 划转链路：体现内部账务一致性
- 空投链路：体现批量资金发放和可扩展性

## 8. 如果只做一个“最小可讲版本”，应该保留哪些

如果你后面要控制项目范围，建议优先保留这 4 条：

- 充值入账
- 下单冻结 / 撤单解冻 / 成交落账
- 提币申请 / 审核
- 划转

空投可以作为加分项。

因为前 4 条已经足够完整体现：

- 资产模型
- 冻结模型
- 账本设计
- 状态流转
- 幂等与补偿

## 9. 面试时最稳的讲法

你可以把项目按这 5 条主线来讲：

这个项目主要围绕交易所里的资金动作展开，我把它拆成充值入账、订单资金处理、提币申请与审核、账户划转和空投发放 5 条主线。
其中最核心的是订单资金链路和提币链路，因为这两类场景对余额模型、冻结逻辑、幂等、防重和账本追踪要求最高。
整个项目的核心目标不是撮合成交，而是保证每一笔资金变化都正确、一致、可追溯。

## 10. 一句话总结

这个项目不是一个抽象的“资产服务”，
而是由 5 条明确的资金业务主线组成的账户资产核心系统。

## 11. 当前交易核心时序图（asset-service 视角）

> 说明：当前仓库聚焦 asset-service。订单资金链路（下单冻结/撤单解冻/成交结算）已拆分至独立 `order-funds-service`，本仓库保留提币、充值、划转、空投等资产核心流程。

### 11.1 充值入账

```mermaid
sequenceDiagram
    participant Client as Wallet/Listener
    participant HTTP as transport/http
    participant Facade as app/service.AssetService
    participant Asset as app/asset
    participant Store as port/repository.Store

    Client->>HTTP: POST /deposits
    HTTP->>Facade: CreditDeposit(input)
    Facade->>Asset: CreditDeposit(input)
    Asset->>Store: TryStart(idempotency)
    Asset->>Store: GetAssetAccount(user, account_type, asset)
    Asset->>Store: SaveAssetAccount(available+)
    Asset->>Store: AppendLedgerEntries(deposit_credit)
    Asset->>Store: MarkSuccess(idempotency)
    HTTP-->>Client: 201
```

### 11.2 提币申请 → 审核通过 / 审核拒绝

```mermaid
sequenceDiagram
    participant Client as Client/Admin
    participant HTTP as transport/http
    participant Facade as app/service.AssetService
    participant Asset as app/asset
    participant Permission as app/permission
    participant Wallet as port/wallet.Service
    participant Store as port/repository.Store

    Client->>HTTP: POST /withdrawals (apply)
    HTTP->>Facade: ApplyWithdraw(input)
    Facade->>Asset: ApplyWithdraw(input)
    Asset->>Permission: CheckWithdrawPermission(user)
    Permission-->>Asset: ok / denied
    Asset->>Store: TryStart(idempotency)
    Asset->>Store: GetWithdrawOrder(withdraw_id)
    Asset->>Store: GetAssetAccount(user, asset)
    Asset->>Store: SaveAssetAccount(available-, frozen+)
    Asset->>Store: SaveWithdrawOrder(status=pending_review)
    Asset->>Store: AppendLedgerEntries(withdraw_apply)
    Asset->>Store: MarkSuccess(idempotency)
    HTTP-->>Client: 201

    alt 审核通过
        Client->>HTTP: POST /withdrawals/{id}/approve
        HTTP->>Facade: ApproveWithdraw(input)
        Facade->>Asset: ApproveWithdraw(input)
        Asset->>Store: TryStart(idempotency)
        Asset->>Store: GetWithdrawOrder(id)
        Asset->>Store: GetAssetAccount(user, asset)
        Asset->>Wallet: SubmitWithdraw(order)
        Wallet-->>Asset: external_ref
        Asset->>Store: SaveAssetAccount(frozen-)
        Asset->>Store: SaveWithdrawOrder(status=approved)
        Asset->>Store: AppendLedgerEntries(withdraw_approve)
        Asset->>Store: MarkSuccess(idempotency)
        HTTP-->>Client: 200
    else 审核拒绝
        Client->>HTTP: POST /withdrawals/{id}/reject
        HTTP->>Facade: RejectWithdraw(input)
        Facade->>Asset: RejectWithdraw(input)
        Asset->>Store: TryStart(idempotency)
        Asset->>Store: GetWithdrawOrder(id)
        Asset->>Store: GetAssetAccount(user, asset)
        Asset->>Store: SaveAssetAccount(available+, frozen-)
        Asset->>Store: SaveWithdrawOrder(status=rejected)
        Asset->>Store: AppendLedgerEntries(withdraw_reject)
        Asset->>Store: MarkSuccess(idempotency)
        HTTP-->>Client: 200
    end
```
