# 首次启动初始化代码改造实施计划

> **文档版本**：v1.0  
> **适用仓库**：`kumo-group/kadmin`  
> **依据文档**：
> - `requirements-prd.md`
> - `technical-design.md`
>
> **实施目标**：按照最小改造原则，为 KAdmin 增加 Bootstrap 首次启动初始化流程，支持 MySQL 和 PostgreSQL。

---

## 1. 实施原则

### 1.1 基本原则

1. 先拆分启动流程，再开发初始化接口。
2. Bootstrap 模式不执行依赖业务数据库的初始化逻辑。
3. 尽量复用现有 GoFrame 数据库驱动和配置体系。
4. 不重构现有业务模块。
5. 保留现有 HotGo SQL 文件及其数据内容。
6. 不引入 SQLite 支持。
7. 初始化成功后进入现有正常启动流程。
8. 每个阶段完成后进行独立测试，避免多个问题叠加。

### 1.2 本次支持范围

| 项目 | 本次处理 |
|---|---|
| MySQL | 支持 |
| PostgreSQL | 支持 |
| SQLite | 不支持 |
| HotGo SQL | 保留现有内容 |
| Examples 数据拆分 | 暂不处理 |
| 后台 JWT 认证 | 不修改 |
| 现有业务模块 | 不重构 |

### 1.3 Bootstrap 状态规则

以持久化的 `bootstrap.initialized` 作为初始化状态的权威依据。

| 场景 | 行为 |
|---|---|
| 首次启动，未初始化 | 生成 UUID，写入 `token.txt` |
| 未初始化状态下再次启动 | 重新生成 UUID，覆盖 `token.txt` |
| UUID 验证成功 | 建立初始化授权 |
| 管理员修改 UUID | 更新当前 UUID 和本地文件 |
| 数据库初始化成功 | 持久化 UUID 和 `initialized=true` |
| 后续启动 | 识别已初始化状态，走正常启动流程 |

`token.txt` 只负责首次初始化凭证的交付，不作为初始化状态的判断依据。

---

## 2. 当前源码改造入口

以下文件是本次改造需要重点修改或复用的现有文件。

| 文件 | 当前职责 | 改造目的 |
|---|---|---|
| `server/main.go` | 后端程序入口 | 调整基础初始化和业务初始化的调用顺序 |
| `server/internal/global/init.go` | 全局初始化 | 拆分基础初始化和业务初始化 |
| `server/internal/cmd/cmd.go` | 命令入口及 All 服务启动 | 根据 Bootstrap 状态控制启动服务 |
| `server/internal/cmd/http.go` | HTTP 服务启动 | 支持 Bootstrap HTTP 模式 |
| `server/internal/router/admin.go` | 后台管理路由 | 保持现有后台路由和认证逻辑 |
| `server/internal/router/api.go` | API 路由 | 保持现有 API 路由 |
| `server/internal/service/sys.go` | 系统服务接口 | 仅在采用现有 service/logic 模式时调整 |
| `server/manifest/config/config.example.yaml` | 配置示例 | 增加 Bootstrap 配置说明 |
| `server/storage/data/hotgo.sql` | MySQL 初始化 SQL | 作为 MySQL 导入源 |
| `server/storage/data/hotgo-pg.sql` | PostgreSQL 初始化 SQL | 作为 PostgreSQL 导入源 |
| `web/src/main.ts` | 前端入口 | 调整前端初始化流程 |
| `web/src/router/index.ts` | 前端路由入口 | 增加 Setup 常驻路由 |
| `web/src/router/router-guards.ts` | 前端路由守卫 | 优先判断初始化状态 |
| `web/src/enums/pageEnum.ts` | 页面路径常量 | 增加 Setup 路由常量 |

新增文件按后续章节实施。

---

## 3. 第一阶段：后端启动链路拆分

**目标：在数据库尚未初始化的情况下，后端能够正常启动 Bootstrap HTTP 服务。**

这是整个改造的前置阶段。

### 3.1 调整 `server/internal/global/init.go`

当前 `global.Init(ctx)` 同时执行基础初始化和业务初始化。

其中以下调用依赖业务数据库：

```go
service.SysConfig().InitConfig(ctx)
service.AdminMember().LoadSuperAdmin(ctx)
SubscribeClusterSync(ctx)
```

需要将初始化过程拆分为两个入口。

建议调整为：

```go
func InitBase(ctx context.Context)

func InitBusiness(ctx context.Context)
```

职责划分：

**InitBase**

保留不依赖业务数据库的初始化：

- GoFrame 运行模式设置
- 日志处理
- 时区设置
- 基础启动信息
- 链路追踪（需确认配置读取不依赖业务数据库）
- Bootstrap 状态初始化

**InitBusiness**

保留正常业务初始化：

- `service.SysConfig().InitConfig(ctx)`
- `service.AdminMember().LoadSuperAdmin(ctx)`
- `SubscribeClusterSync(ctx)`

注意：

- 不改变原有业务初始化的具体逻辑。
- 不重复初始化已经执行过的基础组件。
- 日志处理函数中存在数据库日志写入逻辑，必须确认 Bootstrap 模式下不会因数据库不可用而产生递归错误。
- `cache.SetAdapter(ctx)` 的数据库依赖需要检查，确认其能否在 Bootstrap 模式使用。

### 3.2 调整 `server/main.go`

当前入口：

```go
func main() {
    var ctx = gctx.GetInitCtx()
    global.Init(ctx)
    cmd.Main.Run(ctx)
}
```

改造后由启动流程决定执行哪种模式。

目标逻辑：

```text
main
  |
  v
InitBase
  |
  v
读取 Bootstrap 状态
  |
  +-- 已初始化
  |      |
  |      v
  |   InitBusiness
  |      |
  |      v
  |   正常启动
  |
  +-- 未初始化
         |
         v
      初始化 Bootstrap
         |
         v
      仅启动 HTTP 服务
```

这里需要注意：

`cmd.Main.Run(ctx)` 默认会进入 `All` 命令，而 `All` 会同时启动：

- `Http`
- `Queue`
- `Cron`

Bootstrap 模式不能直接执行完整的 `All` 服务启动流程。

### 3.3 调整 `server/internal/cmd/cmd.go`

现有 `All.Func` 会并发启动 HTTP、Queue 和 Cron。

改造要求：

- Normal 模式：保持现有启动行为。
- Bootstrap 模式：只启动 HTTP 服务。
- 不启动 Queue。
- 不启动 Cron。
- 不启动依赖业务数据库的后台任务。

不要修改正常模式下原有服务的启动顺序和生命周期管理。

### 3.4 调整 `server/internal/cmd/http.go`

当前 HTTP 启动除了注册路由，还会执行：

- `addons.StartModules`
- `casbin.InitEnforcer`
- `hggen.InIt`
- TCP 服务启动
- 服务监控启动
- 黑名单加载
- 支付回调注册

这些操作不能直接全部放入 Bootstrap 模式。

需要区分：

**Bootstrap HTTP**

- 创建 HTTP Server。
- 注册初始化所需的基础中间件。
- 注册 Setup API。
- 提供初始化页面所需的静态资源。
- 启动 HTTP 服务。

**Normal HTTP**

保留现有完整 HTTP 启动逻辑。

另外，现有全局中间件包括：

- `Ctx`
- `CORS`
- `Blacklist`
- `DemoLimit`
- `PreFilter`
- `ResponseHandler`

需要逐个确认数据库依赖。Bootstrap 路由必须能够在业务数据库不可用时正常工作。

### 3.5 阶段验收

- [ ] 未配置数据库时，后端可以启动。
- [ ] 未初始化状态下只启动 HTTP。
- [ ] Bootstrap 模式不启动 Queue。
- [ ] Bootstrap 模式不启动 Cron。
- [ ] Bootstrap 模式不执行超级管理员加载。
- [ ] Bootstrap 模式不执行系统配置数据库加载。
- [ ] 已初始化状态下，原有正常启动流程保持可用。
- [ ] 原有 `http`、`queue`、`cron` 命令的行为得到验证。

---

## 4. 第二阶段：Bootstrap 状态与 Token 管理

**目标：完成初始化状态管理、UUID 生成、验证和修改。**

### 4.1 新增 Bootstrap 模块

建议新增目录：

```text
server/internal/bootstrap/
├── bootstrap.go
├── state.go
└── token.go
```

以上为本次新增目录，不是仓库现有目录。

职责：

| 文件 | 职责 |
|---|---|
| `bootstrap.go` | Bootstrap 初始化入口和运行模式 |
| `state.go` | 初始化状态读取、保存和更新 |
| `token.go` | UUID 生成、读取、验证和更新 |

### 4.2 Bootstrap 状态结构

建议定义：

```go
type State struct {
    Initialized bool   `json:"initialized"`
    Token       string `json:"token"`
}
```

逻辑结构：

```yaml
bootstrap:
  initialized: false
  token: ""
```

初始化完成后：

```yaml
bootstrap:
  initialized: true
  token: "当前 UUID"
```

具体持久化文件位置在实现时结合现有 GoFrame 配置加载方式确定。

要求：

- 状态能够跨进程重启保存。
- 状态更新具备原子性。
- 不允许只更新内存状态。
- 不允许在初始化失败时写入 `initialized=true`。

### 4.3 UUID 生成

使用 Go 标准库安全随机数生成 UUID。

要求：

- 不使用时间戳或伪随机数代替。
- 每次未初始化启动时生成新的 UUID。
- 将 UUID 写入本地 `token.txt`。
- 文件写入失败时，Bootstrap 启动应失败，不能开放无凭证的初始化入口。

### 4.4 Token 文件管理

`token.txt` 用于管理员获取首次初始化凭证。

实现要求：

1. 文件路径必须统一管理。
2. 不允许在多个模块中分别拼接路径。
3. 文件写入采用临时文件加原子替换方式。
4. 尽可能限制文件权限。
5. UUID 修改时同步更新文件。
6. 初始化完成后保留最终 UUID 的持久化记录。

文件路径应基于服务运行目录或明确配置项，不能依赖不确定的当前工作目录。

### 4.5 UUID 验证

实现：

- 获取当前有效 UUID。
- 比较管理员提交的 UUID。
- 验证失败返回统一错误。
- 验证成功建立初始化授权状态。

授权状态不能只由前端控制。

建议使用独立的初始化会话凭证，避免每个数据库操作都重复传递原始 UUID。

会话必须绑定当前进程的初始化状态，服务重启后失效。

### 4.6 UUID 修改

管理员修改 UUID 时：

1. 验证当前初始化授权。
2. 校验新 UUID 格式。
3. 更新状态。
4. 更新 `token.txt`。
5. 保证两个存储位置一致。

如果任一步骤失败，不能出现状态文件和 `token.txt` 分别保存不同有效 UUID 的情况。

### 4.7 阶段验收

- [ ] 首次启动生成 UUID。
- [ ] UUID 写入 `token.txt`。
- [ ] 服务未初始化时再次启动，重新生成 UUID。
- [ ] 错误 UUID 无法获得初始化授权。
- [ ] 正确 UUID 可以获得初始化授权。
- [ ] 未授权请求无法测试数据库或执行初始化。
- [ ] 管理员可以修改 UUID。
- [ ] 修改后状态存储与 `token.txt` 一致。
- [ ] 已初始化状态不会重新生成首次初始化 UUID。

---

## 5. 第三阶段：后端 Setup API

**目标：提供前端初始化向导需要的独立 API。**

### 5.1 新增控制器

建议新增：

```text
server/internal/controller/setup/
└── setup.go
```

控制器负责请求参数接收、结果返回和业务逻辑调用。

不要将初始化接口放入现有 `router.Admin()` 的后台管理认证路由组。

### 5.2 新增路由

建议新增：

```text
server/internal/router/setup.go
```

负责注册 Setup API。

在 `server/internal/cmd/http.go` 中，根据运行模式注册对应路由：

- Bootstrap 模式：注册 Setup API。
- Normal 模式：不开放首次初始化 API。

### 5.3 API 清单

| 方法 | 路径 | 作用 |
|---|---|---|
| GET | `/api/setup/status` | 查询初始化状态 |
| POST | `/api/setup/verify-token` | 验证 UUID |
| POST | `/api/setup/token` | 修改 UUID |
| POST | `/api/setup/test-connection` | 测试数据库连接 |
| POST | `/api/setup/initialize` | 执行数据库初始化 |

### 5.4 状态查询

返回：

```json
{
  "initialized": false
}
```

不返回 UUID。

### 5.5 UUID 验证

请求：

```json
{
  "token": "UUID"
}
```

验证成功后返回初始化会话凭证。

后续接口通过会话凭证验证授权。

### 5.6 数据库连接测试

接收：

- 数据库类型
- 主机
- 端口
- 用户名
- 密码
- 数据库名称

支持：

- MySQL
- PostgreSQL

连接测试不得执行 SQL 初始化，不得覆盖当前正式数据库配置。

### 5.7 初始化接口

执行顺序：

1. 校验初始化会话。
2. 检查当前仍处于未初始化状态。
3. 校验数据库参数。
4. 测试数据库连接。
5. 执行对应 SQL。
6. 验证必要的初始化结果。
7. 持久化数据库配置。
8. 持久化 Bootstrap UUID 和 `initialized=true`。
9. 更新当前进程初始化状态。
10. 切换到正常运行流程。

只有全部必要步骤成功，才允许将系统标记为已初始化。

### 5.8 阶段验收

- [ ] 所有 Setup API 可以在无数据库状态下访问。
- [ ] Setup API 不依赖后台 JWT。
- [ ] 错误 UUID 无法调用受保护接口。
- [ ] 初始化会话失效后无法继续操作。
- [ ] 已初始化状态下拒绝首次初始化接口。
- [ ] 数据库连接测试不会执行初始化 SQL。
- [ ] 初始化接口能正确返回执行结果。

---

## 6. 第四阶段：数据库连接与 SQL 导入

**目标：打通 MySQL 和 PostgreSQL 的数据库初始化流程。**

### 6.1 新增数据库初始化模块

建议新增：

```text
server/internal/bootstrap/database/
├── connection.go
├── initialize.go
└── sql.go
```

职责：

| 文件 | 职责 |
|---|---|
| `connection.go` | 根据数据库类型创建连接并测试 |
| `initialize.go` | 执行完整数据库初始化流程 |
| `sql.go` | 读取和执行 SQL 文件 |

具体是否需要拆成三个文件，以实际代码量为准，不为拆分而拆分。

### 6.2 数据库类型

支持类型：

```text
mysql
pgsql
```

不支持类型：

```text
sqlite
```

后端必须对数据库类型进行白名单校验。

### 6.3 数据库连接

优先复用项目已经引入的 GoFrame 数据库驱动：

- MySQL Driver
- PostgreSQL Driver

连接测试要求：

- 验证连接是否成功。
- 验证目标数据库是否可访问。
- 返回明确的错误信息。
- 不将密码写入日志。
- 不修改当前运行中的正式数据库连接配置。

数据库连接参数应由后端统一转换为 GoFrame 支持的连接配置。

### 6.4 SQL 文件选择

| 数据库类型 | 文件 |
|---|---|
| MySQL | `server/storage/data/hotgo.sql` |
| PostgreSQL | `server/storage/data/hotgo-pg.sql` |

不修改原有 SQL 文件内容。

### 6.5 SQL 执行

实现时重点处理：

1. SQL 文件读取。
2. SQL 语句解析。
3. 多条 SQL 顺序执行。
4. 执行错误定位。
5. 数据库类型差异。
6. 部分执行失败后的恢复。

不能直接使用简单的 `strings.Split(sql, ";")` 作为通用 SQL 解析方案，因为字符串、注释及数据库语法可能包含分号。

应先检查现有两个 SQL 文件的实际语法，再确定执行方式。

优先使用现有驱动和依赖，不为 SQL 执行额外引入大型依赖。

### 6.6 初始化失败处理

本次不要求实现完整数据库迁移系统。

但必须做到：

- SQL 执行失败时返回错误。
- 不写入 `initialized=true`。
- 不保存为正式数据库配置。
- 不将部分执行成功误判为完整初始化成功。
- 明确部分建表后的再次执行策略。

需要特别验证 MySQL 和 PostgreSQL 的 DDL 事务行为，不能假设两种数据库都能通过单一事务完整回滚。

如果现有 SQL 无法安全重复执行，应在实施中明确失败恢复策略，不能直接忽略错误后继续执行。

### 6.7 阶段验收

- [ ] MySQL 可以连接测试。
- [ ] PostgreSQL 可以连接测试。
- [ ] 不支持的数据库类型被拒绝。
- [ ] MySQL SQL 文件能够完整执行。
- [ ] PostgreSQL SQL 文件能够完整执行。
- [ ] SQL 执行错误能够定位。
- [ ] SQL 执行失败不会标记初始化完成。
- [ ] SQL 执行失败不会提交正式数据库配置。
- [ ] 原有 SQL 文件没有被意外修改。

---

## 7. 第五阶段：配置持久化与正常模式切换

**目标：初始化成功后持久化配置，并进入正常运行状态。**

### 7.1 数据库配置持久化

当前配置使用 GoFrame 配置体系，示例位于：

`server/manifest/config/config.example.yaml`

数据库配置使用：

```yaml
database:
  default:
    link: "数据库连接字符串"
```

实施要求：

1. 确认实际运行配置文件位置。
2. 确认 GoFrame 配置文件加载和覆盖优先级。
3. 将管理员提交的数据库配置写入正确的持久化位置。
4. 不修改示例配置文件作为运行时配置。
5. 保证进程重启后能够读取新配置。

需要同时检查 Docker 和部署配置，避免只在开发环境下生效。

### 7.2 Bootstrap 状态持久化

初始化成功后保存：

```yaml
bootstrap:
  initialized: true
  token: "最终 UUID"
```

状态和数据库配置必须按安全顺序提交。

不能先设置 `initialized=true`，再尝试保存数据库配置。

### 7.3 正常模式切换

初始化完成后，需要执行原有业务初始化：

```go
service.SysConfig().InitConfig(ctx)
service.AdminMember().LoadSuperAdmin(ctx)
SubscribeClusterSync(ctx)
```

同时启动正常模式需要的服务：

- HTTP
- Queue
- Cron
- 插件
- TCP
- Casbin
- 监控
- 黑名单等

具体启动顺序保持现有逻辑。

### 7.4 切换实现要求

优先验证当前进程内切换是否可行。

如果能够安全执行：

1. 更新 Bootstrap 状态。
2. 加载正式数据库配置。
3. 初始化业务模块。
4. 启动正常服务。
5. 关闭 Bootstrap 初始化入口。

如果 GoFrame 配置实例或现有服务启动结构不支持安全热切换，则采用受控进程重启。

重启方案必须保证：

- 初始化状态已经持久化。
- 数据库配置已经持久化。
- 重启后识别为已初始化。
- 不会再次生成首次 UUID。
- 不会重复执行 SQL 初始化。

不能在业务模块尚未成功初始化时，就向前端返回最终初始化成功。

### 7.5 阶段验收

- [ ] 数据库配置持久化成功。
- [ ] Bootstrap 状态持久化成功。
- [ ] 初始化完成后当前进程能够进入正常模式，或按受控方案重启。
- [ ] 正常模式能够加载系统配置。
- [ ] 正常模式能够加载超级管理员。
- [ ] 原有正常服务能够启动。
- [ ] 初始化入口关闭。
- [ ] 重启后仍然识别为已初始化。

---

## 8. 第六阶段：前端初始化页面

**目标：增加独立的首次初始化向导，不影响现有后台登录流程。**

### 8.1 前端路由调整

修改：

- `web/src/router/index.ts`
- `web/src/router/router-guards.ts`
- `web/src/enums/pageEnum.ts`

新增 Setup 常驻路由。

建议路径：

```text
/setup
```

该路由不依赖后台 Token。

### 8.2 前端 API

建议新增：

```text
web/src/api/setup.ts
```

负责调用：

- 查询初始化状态
- 验证 UUID
- 修改 UUID
- 测试数据库连接
- 执行数据库初始化

复用项目现有 Axios 请求封装和响应处理规范。

### 8.3 初始化页面

建议新增：

```text
web/src/views/setup/
└── index.vue
```

页面分为四个步骤。

**步骤一：UUID 验证**

- 输入 UUID。
- 验证 UUID。
- 验证成功进入下一步。

**步骤二：数据库配置**

- 选择 MySQL 或 PostgreSQL。
- 填写连接参数。
- 测试连接。
- 测试成功后允许继续。

**步骤三：执行初始化**

- 显示当前数据库类型。
- 确认初始化操作。
- 执行 SQL 导入。
- 展示执行结果。
- 失败时允许修正配置后重试。

**步骤四：初始化完成**

- 显示成功信息。
- 跳转正常登录页面。

### 8.4 路由守卫调整

当前 `router-guards.ts` 主要依据登录 Token 判断路由权限，白名单只有登录页面。

需要将初始化状态检查放在普通登录鉴权之前。

目标行为：

| 当前状态 | 访问页面 | 行为 |
|---|---|---|
| 未初始化 | `/setup` | 允许访问 |
| 未初始化 | `/login` | 跳转 `/setup` |
| 未初始化 | 后台业务页面 | 跳转 `/setup` |
| 已初始化 | `/setup` | 跳转 `/login` |
| 已初始化 | `/login` | 保持原有登录流程 |
| 已初始化 | 后台业务页面 | 保持原有登录鉴权 |

初始化状态必须从后端查询，不能仅依赖前端缓存。

### 8.5 阶段验收

- [ ] 无登录 Token 可以访问 Setup 页面。
- [ ] 未初始化状态自动进入 Setup 页面。
- [ ] 已初始化状态不再进入 Setup 页面。
- [ ] UUID 验证成功后进入数据库配置步骤。
- [ ] 数据库连接测试能够正确显示结果。
- [ ] 初始化过程有明确的执行状态。
- [ ] 初始化成功后跳转登录页面。
- [ ] 原有登录和动态权限路由不受影响。

---

## 9. 第七阶段：集成测试与回归

### 9.1 后端测试

重点覆盖：

- Bootstrap 状态读取。
- UUID 生成。
- UUID 文件写入。
- UUID 验证。
- UUID 修改。
- 初始化授权。
- 数据库连接。
- SQL 执行。
- 初始化状态持久化。
- 启动模式判断。

### 9.2 MySQL 测试

测试场景：

1. 空数据库首次初始化。
2. 正常连接测试。
3. SQL 全量导入。
4. SQL 中途执行失败。
5. 修正后重新初始化。
6. 初始化完成后重启。
7. 重启后正常登录。

### 9.3 PostgreSQL 测试

覆盖与 MySQL 相同的初始化流程。

需要单独验证 PostgreSQL SQL 文件的语句执行和数据导入行为，不能用 MySQL 测试结果替代。

### 9.4 前端测试

- 首次访问自动跳转 Setup。
- 错误 UUID 提示。
- 正确 UUID 进入数据库配置。
- 数据库连接失败提示。
- 数据库初始化失败提示。
- 初始化成功跳转登录。
- 正常登录流程回归。

### 9.5 正常模式回归

重点验证：

- 后台登录。
- 超级管理员识别。
- 系统配置加载。
- 后台动态权限路由。
- Queue。
- Cron。
- 插件加载。
- WebSocket。
- TCP 服务。
- 现有 API。

---

## 10. 实施阶段与交付顺序

| 阶段 | 工作内容 | 交付结果 |
|---|---|---|
| P1 | 启动链路拆分 | Bootstrap 模式可独立启动 |
| P2 | Bootstrap 状态与 UUID | 状态管理和 Token 管理可用 |
| P3 | Setup API | 初始化后端接口可用 |
| P4 | 数据库连接和 SQL 导入 | MySQL、PostgreSQL 初始化可用 |
| P5 | 配置持久化和正常模式切换 | 初始化完成后进入正常模式 |
| P6 | 前端初始化页面 | 完整初始化向导 |
| P7 | 集成与回归测试 | 完整验收 |

建议按照 P1 → P2 → P3 → P4 → P5 → P6 → P7 顺序实施。

P1 和 P5 是整个项目的关键风险点，必须先验证，不能等到前后端全部完成后再处理。

---

## 11. 预期文件改造清单

### 11.1 后端现有文件

```text
server/
├── main.go
├── internal/
│   ├── global/
│   │   └── init.go
│   ├── cmd/
│   │   ├── cmd.go
│   │   └── http.go
│   └── router/
│       └── ...
└── manifest/
    └── config/
        └── config.example.yaml
```

### 11.2 后端新增文件（建议路径）

```text
server/internal/
├── bootstrap/
│   ├── bootstrap.go
│   ├── state.go
│   ├── token.go
│   └── database/
│       ├── connection.go
│       ├── initialize.go
│       └── sql.go
├── controller/
│   └── setup/
│       └── setup.go
└── router/
    └── setup.go
```

如果后续确认项目现有 Controller、Logic、Service 分层要求必须统一，Setup 模块再按现有注册规范调整，不应为了本次初始化额外引入一套与现有架构冲突的模式。

### 11.3 前端现有文件

```text
web/src/
├── main.ts
├── router/
│   ├── index.ts
│   └── router-guards.ts
└── enums/
    └── pageEnum.ts
```

### 11.4 前端新增文件（建议路径）

```text
web/src/
├── api/
│   └── setup.ts
└── views/
    └── setup/
        └── index.vue
```

---

## 12. 实施风险与处理要求

| 风险 | 处理要求 |
|---|---|
| `global.Init()` 依赖数据库 | 先完成启动拆分 |
| 日志处理器访问数据库 | Bootstrap 模式隔离数据库日志写入 |
| 全局中间件访问数据库 | 逐个检查并隔离必要依赖 |
| All 命令同时启动多个服务 | Bootstrap 模式只启动 HTTP |
| GoFrame 配置动态修改限制 | 先验证配置重载能力，必要时受控重启 |
| SQL 文件多语句执行 | 验证驱动执行方式，不使用简单分号切分 |
| SQL 部分执行失败 | 不标记初始化完成，明确恢复方式 |
| Token 文件路径不稳定 | 统一使用明确的应用目录或配置路径 |
| 前端路由守卫依赖登录 Token | 初始化状态检查优先于登录鉴权 |
| 初始化接口被正常认证拦截 | Setup API 独立注册 |

---

## 13. 最终验收标准

只有以下条件全部满足，才算完成本次改造。

### 首次启动

- [ ] 未初始化时服务能够启动。
- [ ] 生成随机 UUID。
- [ ] UUID 写入 `token.txt`。
- [ ] 前端自动进入初始化页面。
- [ ] 正确 UUID 才能进入初始化向导。

### 数据库初始化

- [ ] 支持 MySQL。
- [ ] 支持 PostgreSQL。
- [ ] 数据库连接测试正常。
- [ ] 对应 SQL 文件能够导入。
- [ ] 初始化失败不会误标记为成功。

### 初始化完成

- [ ] 管理员可以修改 UUID。
- [ ] 最终 UUID 正确持久化。
- [ ] `bootstrap.initialized` 设置为 `true`。
- [ ] 数据库配置正确持久化。
- [ ] 系统进入正常运行模式。

### 后续启动

- [ ] 不再生成首次初始化 UUID。
- [ ] 不再开放首次初始化页面。
- [ ] 不再接受首次初始化授权。
- [ ] 正常业务初始化成功。
- [ ] 原有后台功能正常。

---

## 14. 实施结论

本次代码改造以启动链路为核心，按以下顺序推进：

1. 将基础启动和业务启动拆分。
2. 建立 Bootstrap 状态及 UUID 管理。
3. 增加独立 Setup API。
4. 打通 MySQL 和 PostgreSQL 的 SQL 导入。
5. 完成配置持久化和正常模式切换。
6. 增加前端初始化向导。
7. 完成数据库和正常业务回归测试。

本次不重构 HotGo 现有 SQL，不调整现有业务数据，不支持 SQLite。

**实施的首个代码任务是 P1：拆分 `global.Init()` 和 `cmd` 启动流程，并验证无数据库时 Bootstrap HTTP 服务能够独立运行。**