# Debug Session: frontend-eacces-connect [OPEN]

## Symptom
- 前端出现 `AggregateError [EACCES]`，堆栈包含：
  - `internalConnectMultiple (node:net:1142:49)`
  - `afterConnectMultiple (node:net:1723:7)`

## Scope
- 聚焦前端开发/运行时连接失败问题。
- 在收集证据前，不修改业务逻辑。

## Hypotheses
1. 前端 dev server 或前端代码正在请求一个当前用户权限不允许访问的本地地址/端口，导致 Node 侧建立连接时报 `EACCES`。
2. 前端代理或 API 基础地址配置错误，指向了一个受限主机、错误协议或无权限端口。
3. Node/Vite 在启动阶段尝试同时连接多个候选地址（IPv4/IPv6），其中某条路径被系统拒绝，最终聚合为 `AggregateError`。
4. 当前开发环境代理、系统防火墙或安全软件拦截了前端到目标地址的连接。
5. 最近环境切换导致前端仍在连接旧的后端地址或容器地址，而不是当前可达地址。

## Evidence Log
- `logs/frontend.log` 显示当前前端已正常启动，但不是 `5173`，而是因为端口占用自动切到了 `5174`。
- 主机上同时存在两个 Vite 进程，分别监听 `5173` 和 `5174`。
- `vite.config.ts` 中开发代理目标默认固定为 `http://localhost:8080`，来源见 [vite.config.ts](file:///d:/WeKnora-main/frontend/vite.config.ts)。
- 直接访问 `http://localhost:8080/api/v1/auth/config`、`http://127.0.0.1:8080/api/v1/auth/config`、`http://[::1]:8080/api/v1/auth/config` 均失败，说明宿主机侧后端不可达。
- `docker logs WeKnora-app` 进一步显示该容器已因依赖网络解析异常退出，最后日志包含：
  - `Failed to run application: server error: accept tcp [::]:8080: use of closed network connection`
- 因此前端对 `/api` 的代理请求会落到不可达的 `localhost:8080`，Node 在尝试连接多个候选地址时可表现为 `AggregateError [EACCES]` / 连接聚合错误。
- 进一步用 Node 在 Windows 宿主机复现：
  - `fetch('http://localhost:8080/api/v1/auth/config')` -> `AggregateError [EACCES]`
  - `fetch('http://127.0.0.1:8080/api/v1/auth/config')` -> `ECONNREFUSED`
  - `fetch('http://[::1]:8080/api/v1/auth/config')` -> `EACCES`
- `Get-NetTCPConnection` 显示 `8080` 在 Windows 侧由 `wslrelay.exe` 占用，监听于 `::1:8080`。
- WSL 内部验证后端正常：
  - `curl http://127.0.0.1:8080/api/v1/auth/config` -> `200 {"registration_mode":"self_serve","success":true}`
- 从 Windows 直接访问 WSL 实际 IP 正常：
  - WSL IP: `172.17.142.180`
  - `fetch('http://172.17.142.180:8080/api/v1/auth/config')` -> `200`

## Status
- 已确认根因：Windows 上的 Vite 不能稳定通过 `localhost:8080` 访问 WSL 回环转发的后端；应将前端代理目标改为 WSL 实际 IP，例如 `http://172.17.142.180:8080`。
