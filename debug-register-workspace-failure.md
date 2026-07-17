# Debug Session: register-workspace-failure [OPEN]

## Symptom
- 开发环境通过 `http://192.168.31.71:5175/api/v1/auth/register` 注册账号时，前端提示 `failed creat to workspace`。

## Scope
- 仅针对“注册后创建默认工作区失败”的链路调试。
- 在收集运行时证据前，不修改业务逻辑。

## Hypotheses
1. 注册接口在创建用户成功后，创建默认工作区时返回错误，错误来自数据库约束、事务或必填字段缺失。
2. 开发环境缺少初始化工作区所需的配置或默认值，导致工作区服务在注册流程中失败。
3. 注册接口实际已经成功创建用户，但前端对后续自动登录或工作区切换响应解析失败，误显示为工作区创建失败。
4. 新增数据源相关改动间接影响启动配置、数据库迁移或容器环境，导致注册链路依赖的服务异常。
5. 后端返回的错误消息本身来自拼写或包装层，真实失败点并不在“创建工作区”，而是在其前后的用户初始化步骤。

## Evidence Log
- `docker logs WeKnora-app --tail 200` 显示注册请求命中后端后，租户创建失败的真实原因不是业务校验，而是容器内依赖解析失败：
  - `failed to connect to user=postgres database=WeKnora: hostname resolving error: lookup postgres on 127.0.0.11:53: server misbehaving`
  - 同一时间还持续出现 `lookup redis on 127.0.0.11:53: no such host`
- `docker ps` 显示当前环境是“混搭启动”：
  - 基础设施来自 `docker-compose.dev.yml`：`WeKnora-postgres-dev`、`WeKnora-redis-dev`、`WeKnora-docreader-dev`
  - 应用来自 `docker-compose.yml`：`WeKnora-app`、`WeKnora-frontend`
- `docker-compose.yml` 中 `app` 固定使用容器内主机名 `postgres`、`redis`。
- `docker-compose.dev.yml` 基础设施跑在独立网络 `WeKnora-network-dev`，而 `docker-compose.yml` 的 `app` 跑在 `WeKnora-network`。
- 结论：注册时报 `failed to create workspace` 只是表象，根因是 app 容器与数据库/Redis 不在同一 compose 网络，导致创建默认 workspace 时无法访问 `postgres` / `redis`。

## Status
- 已确认根因，待根据用户选择执行环境修复：统一使用本地开发模式，或统一使用完整 Docker Compose 模式。
