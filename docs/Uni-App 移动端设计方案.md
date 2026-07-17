# Uni-App 移动端设计方案

## 1. 文档概述

- 项目名称：`WeKnora Uni-App`
- 文档类型：产品需求文档（PRD）+ 页面结构方案 + 接口清单
- 目标：基于现有 `miniprogram` 能力，构建一个可打包为 Android App 的 `uni-app` 客户端，支持知识库选择、URL 导入、会话管理和多轮对话。
- 复用基础：
  - [app.json](file:///d:/WeKnora-main/miniprogram/app.json#L1-L33)
  - [chat.js](file:///d:/WeKnora-main/miniprogram/pages/chat/chat.js#L18-L54)
  - [request.js](file:///d:/WeKnora-main/miniprogram/utils/request.js#L37-L68)
  - [config.js](file:///d:/WeKnora-main/miniprogram/utils/config.js#L13-L17)

## 2. 背景与目标

### 2.1 背景

当前仓库内已存在一个 `miniprogram` 版本客户端，具备基础知识库选择、URL 导入、聊天和设置能力，已经打通了与后端的最小可用链路。但该版本主要面向微信小程序场景，在以下方面存在限制：

- 无法直接作为 Android App 分发
- 页面组织偏轻量，缺少更适合移动 App 的会话管理能力
- 状态管理仍以页面 `data` 与本地存储为主，扩展性有限
- 对多轮会话、历史会话与移动端体验的支持不够完整

因此需要设计一套 `uni-app` 版本方案，在尽量复用现有接口和业务逻辑的基础上，实现适用于 Android 的移动客户端。

### 2.2 产品目标

- 支持配置 `baseUrl` 与 `apiKey`
- 支持拉取并选择知识库
- 支持基于知识库发起多轮对话
- 支持 URL 导入知识内容
- 支持 Android 打包与真机运行
- 保持与现有后端接口兼容，尽量不改动后端

### 2.3 非目标

- 首版不做复杂权限体系
- 首版不做完整桌面端适配
- 首版不强依赖真正逐 token 流式输出
- 首版不做复杂文件管理器和离线全文缓存

## 3. 用户与场景

### 3.1 目标用户

- 已部署 WeKnora 的个人用户
- 需要在移动端访问知识库并提问的团队成员
- 希望将现有小程序能力扩展到 Android App 的项目使用者

### 3.2 核心使用场景

- 用户首次安装 App 后配置服务地址和 API Key
- 用户进入知识库页选择一个知识库作为当前工作空间
- 用户新建会话，对知识库持续追问，实现多轮对话
- 用户在移动端快速导入一个网页 URL 到当前知识库
- 用户切换历史会话，继续既有上下文问答

## 4. MVP 范围

首版建议以稳定闭环为核心，范围如下：

- 服务连接配置
- 知识库列表与默认知识库选择
- 新建会话与历史会话列表
- 多轮聊天
- URL 导入
- 安卓打包

## 5. 现有能力复用分析

### 5.1 页面结构

现有小程序已经具备 3 个核心页面：

- 知识库页：[index.js](file:///d:/WeKnora-main/miniprogram/pages/index/index.js#L17-L130)
- 聊天页：[chat.js](file:///d:/WeKnora-main/miniprogram/pages/chat/chat.js#L5-L55)
- 设置页：[settings.js](file:///d:/WeKnora-main/miniprogram/pages/settings/settings.js#L3-L32)

页面注册见：

- [app.json](file:///d:/WeKnora-main/miniprogram/app.json#L1-L33)

### 5.2 聊天链路

当前小程序的核心聊天链路为：

1. 读取本地设置
2. 调用 `POST /api/v1/sessions` 创建会话
3. 调用 `POST /api/v1/knowledge-chat/{sessionId}` 发起问答
4. 本地解析 SSE 文本并提取 `answer`

对应实现参考：

- [chat.js](file:///d:/WeKnora-main/miniprogram/pages/chat/chat.js#L18-L54)
- [request.js](file:///d:/WeKnora-main/miniprogram/utils/request.js#L51-L68)
- [sse.js](file:///d:/WeKnora-main/miniprogram/utils/sse.js#L1-L42)

### 5.3 配置能力

当前配置项为：

- `baseUrl`
- `apiKey`
- `selectedKnowledgeBaseId`

对应实现：

- [config.js](file:///d:/WeKnora-main/miniprogram/utils/config.js#L13-L17)

## 6. 总体方案

### 6.1 技术栈

- 框架：`uni-app`
- UI 框架：`Vue 3`
- 语言：`TypeScript`
- 状态管理：`Pinia`
- 组件库：`uni-ui`
- 打包目标：`Android App`

### 6.2 设计原则

- 尽量复用现有小程序接口与后端协议
- 前端从“页面脚本式”升级为“模块化 + 状态管理”
- 优先保证 Android 可用性和多轮对话闭环
- 将“强流式输出”作为增强项，不阻塞首版上线

### 6.3 平台策略

- 第一优先级：Android App
- 第二优先级：H5 预览与调试
- 保留未来迁移到微信小程序的可行性

## 7. 功能需求

### 7.1 连接配置

#### 功能说明

用户可配置服务端地址和 API Key，并进行连通性校验。

#### 功能点

- 配置项：
  - `baseUrl`
  - `apiKey`
- 支持测试连接
- 支持保存并持久化
- 支持展示最近一次成功连接状态

#### 交互要求

- `baseUrl` 自动去掉尾部多余 `/`
- `apiKey` 支持明文输入与可选隐藏显示
- 测试连接时显示加载态
- 测试失败时展示明确错误信息

### 7.2 知识库管理

#### 功能说明

用户进入知识库页后，拉取知识库列表，选择当前默认知识库，并从这里进入聊天。

#### 功能点

- 拉取知识库列表
- 展示知识库名称、描述、更新时间
- 选择默认知识库
- 从当前页直接跳转到会话页或聊天页

#### 交互要求

- 当前选中的知识库要有明显选中态
- 若未配置服务，需提示先去设置
- 加载失败时支持重试

### 7.3 URL 导入

#### 功能说明

用户可输入一个网页 URL，并导入到当前知识库。

#### 功能点

- 输入 URL
- 提交导入
- 展示成功/失败结果

#### 约束

- 必须先存在当前选中的知识库
- URL 为空时不可提交

### 7.4 会话管理

#### 功能说明

新增会话列表页，用于展示、继续和管理历史会话。

#### 功能点

- 新建会话
- 展示历史会话列表
- 切换会话继续对话
- 删除本地会话摘要

#### 设计说明

现有小程序未显式提供会话列表页。该页是面向移动 App 的新增能力，适合承载更清晰的多轮会话体验。

### 7.5 多轮对话

#### 功能说明

用户可以在同一个 `sessionId` 下连续追问，形成完整的多轮会话。

#### 功能点

- 首次提问前自动创建会话
- 后续消息复用同一 `sessionId`
- 每轮请求附带当前知识库 ID
- 展示消息状态：
  - 发送中
  - 成功
  - 失败
- 支持失败重试

#### 设计原则

- 客户端不自行拼上下文历史
- 后续上下文保持依赖后端 `sessionId`
- 客户端本地只管理消息展示与状态

### 7.6 设置页

#### 功能说明

用于编辑服务配置、查看版本、进行缓存清理和网络诊断。

#### 功能点

- 编辑 `baseUrl`
- 编辑 `apiKey`
- 清空本地缓存
- 查看版本信息
- 查看网络状态

## 8. 业务规则

- 一个会话默认绑定一个主知识库
- 会话创建后，所有后续追问默认使用该会话的 `sessionId`
- 用户切换知识库时：
  - 若在新会话前切换，则新会话使用新知识库
  - 若在已有会话中切换，弹出确认，避免上下文混乱
- API Key 与服务地址仅保存在本地
- 导入 URL 时必须先存在当前选中的知识库

## 9. 核心用户流程

### 9.1 首次使用流程

1. 打开 App
2. 进入连接配置页
3. 填写 `baseUrl` 和 `apiKey`
4. 点击测试连接
5. 成功后进入知识库页

### 9.2 聊天流程

1. 选择知识库
2. 点击“开始对话”
3. 自动创建会话
4. 输入问题
5. 接收回答
6. 连续追问，形成多轮会话

### 9.3 URL 导入流程

1. 进入知识库页
2. 输入 URL
3. 提交导入
4. 返回成功/失败提示

## 10. 页面结构图

```text
App
├─ 启动页 / Splash
│  └─ 检查本地配置是否存在
│
├─ 连接配置页 Connect
│  ├─ baseUrl 输入框
│  ├─ apiKey 输入框
│  ├─ 测试连接
│  └─ 保存配置
│
├─ 知识库页 Knowledge
│  ├─ 当前服务状态
│  ├─ 知识库列表
│  ├─ 选择默认知识库
│  ├─ URL 导入弹层
│  └─ 开始对话
│
├─ 会话列表页 Sessions
│  ├─ 最近会话列表
│  ├─ 新建会话
│  ├─ 继续会话
│  └─ 删除本地摘要
│
├─ 聊天页 Chat
│  ├─ 顶部：当前知识库/会话标题
│  ├─ 中部：消息流
│  ├─ 底部：输入框/发送按钮
│  ├─ 消息重试
│  └─ 会话内切换知识库确认
│
└─ 设置页 Settings
   ├─ 编辑服务配置
   ├─ 清空缓存
   ├─ 网络诊断
   └─ 版本信息
```

## 11. 页面说明

### 11.1 Connect

#### 目标

解决首次接入和配置修改问题。

#### 主要元素

- `baseUrl` 输入框
- `apiKey` 输入框
- 测试连接按钮
- 保存按钮
- 最近成功连接状态展示

### 11.2 Knowledge

#### 目标

作为 App 主入口，负责知识库选择与 URL 导入。

#### 主要元素

- 当前服务连接状态
- 知识库卡片列表
- 当前默认知识库展示
- URL 导入弹层
- 开始对话按钮

### 11.3 Sessions

#### 目标

集中展示历史会话，支持继续聊天和新建会话。

#### 主要元素

- 最近会话列表
- 会话标题
- 最近更新时间
- 新建会话按钮
- 删除本地摘要操作

### 11.4 Chat

#### 目标

承载多轮对话主链路。

#### 主要元素

- 顶部栏：当前知识库、会话标题
- 消息列表
- 输入框
- 发送按钮
- 错误重试入口

### 11.5 Settings

#### 目标

承载服务配置与系统管理项。

#### 主要元素

- 服务地址编辑
- API Key 编辑
- 缓存清理
- 网络诊断
- 版本信息

## 12. 数据模型设计

### 12.1 ServiceConfig

```ts
type ServiceConfig = {
  baseUrl: string
  apiKey: string
  lastConnectedAt?: string
}
```

### 12.2 KnowledgeBase

```ts
type KnowledgeBase = {
  id: string
  name: string
  description?: string
  updated_at?: string
}
```

### 12.3 ChatMessage

```ts
type ChatMessage = {
  id: string
  role: 'user' | 'assistant' | 'system'
  content: string
  status: 'pending' | 'success' | 'error'
  createdAt: string
}
```

### 12.4 SessionSummary

```ts
type SessionSummary = {
  sessionId: string
  title: string
  knowledgeBaseId: string
  updatedAt: string
  lastMessage?: string
}
```

## 13. 接口清单

现有 `miniprogram` 已定义核心请求逻辑，参考：

- [request.js](file:///d:/WeKnora-main/miniprogram/utils/request.js#L37-L68)

### 13.1 获取知识库列表

- 方法：`GET`
- 路径：`/api/v1/knowledge-bases`
- 用途：知识库页拉取知识库列表
- Header：
  - `X-API-Key`
  - `X-Request-ID`
- 成功响应：兼容数组或包裹结构
- 前端处理：
  - 复用小程序 `normalizeKnowledgeBases()` 思路
  - 参考 [index.js](file:///d:/WeKnora-main/miniprogram/pages/index/index.js#L4-L15)

### 13.2 创建会话

- 方法：`POST`
- 路径：`/api/v1/sessions`
- 用途：聊天前创建新会话
- Header：
  - `X-API-Key`
  - `Content-Type: application/json`
- Body：

```json
{}
```

- 返回示意：

```json
{
  "id": "session-id"
}
```

- 前端处理：
  - 成功后缓存 `sessionId`
  - 写入会话摘要列表

### 13.3 知识库聊天

- 方法：`POST`
- 路径：`/api/v1/knowledge-chat/{sessionId}`
- 用途：发起问答与多轮追问
- Header：
  - `X-API-Key`
  - `Content-Type: application/json`
- Body：

```json
{
  "query": "问题内容",
  "knowledge_base_ids": ["kb-id"]
}
```

- 当前响应特点：
  - 小程序按 SSE 文本处理
  - 前端本地解析并抽取 `answer`
- 参考：
  - [chat.js](file:///d:/WeKnora-main/miniprogram/pages/chat/chat.js#L38-L44)
  - [sse.js](file:///d:/WeKnora-main/miniprogram/utils/sse.js#L25-L37)

### 13.4 URL 导入知识

- 方法：`POST`
- 路径：`/api/v1/knowledge-bases/{id}/knowledge/url`
- 用途：知识库页导入网页内容
- Header：
  - `X-API-Key`
  - `Content-Type: application/json`
- Body：

```json
{
  "url": "https://example.com"
}
```

- 前端处理：
  - 成功弹出成功提示
  - 失败展示错误信息

### 13.5 服务健康检查

- 推荐方式：直接请求 `GET /api/v1/knowledge-bases`
- 用途：
  - 测试 `baseUrl + apiKey` 是否有效
- 成功条件：
  - 返回 200 且内容可解析

## 14. 前端模块设计

### 14.1 API 层

- `api/request.ts`
  - 请求封装
  - 自动注入 `X-API-Key`
  - 统一错误处理
- `api/knowledge.ts`
  - `getKnowledgeBases()`
  - `importUrlToKnowledgeBase()`
- `api/session.ts`
  - `createSession()`
- `api/chat.ts`
  - `knowledgeChat()`

### 14.2 Store 层

- `stores/app.ts`
  - 服务配置
  - 启动状态
  - 网络状态
- `stores/knowledge.ts`
  - 知识库列表
  - 当前知识库
- `stores/session.ts`
  - 会话摘要列表
  - 当前会话
- `stores/chat.ts`
  - 当前消息列表
  - 发送状态

### 14.3 Utils 层

- `utils/sse.ts`
  - 迁移现有 [sse.js](file:///d:/WeKnora-main/miniprogram/utils/sse.js#L1-L42) 逻辑
- `utils/storage.ts`
  - 本地缓存读写
- `utils/normalize.ts`
  - 结果结构归一化

## 15. 本地存储设计

- `service_config`
  - `baseUrl`
  - `apiKey`
- `selected_kb_id`
  - 默认知识库 ID
- `session_summaries`
  - 最近会话摘要列表
- `chat_draft_{sessionId}`
  - 当前草稿
- `chat_messages_{sessionId}`
  - 当前会话消息缓存，可选

## 16. 交互细节

### 16.1 消息发送

- 点击发送后立即插入一条本地 `user` 消息
- 同时插入一条 `assistant` 占位消息
- 请求成功后替换 `assistant` 内容
- 请求失败后将该条消息状态改为 `error`

### 16.2 会话标题生成

- 默认取第一条用户消息前 20 字作为标题

### 16.3 错误提示

- 网络错误：显示“服务不可达”
- 认证错误：显示“API Key 无效”
- 业务错误：显示后端返回的 `message`

### 16.4 空状态

- 未配置服务
- 未选择知识库
- 无历史会话
- 无消息记录

## 17. UI 设计建议

- 风格：轻量、信息密度适中、偏知识工具型
- 首页优先突出“当前知识库”和“开始对话”
- 聊天页采用标准 IM 布局
- 颜色策略：
  - 主色建议使用品牌绿或蓝绿色
  - 用户消息与助手消息要明显区分
  - 发送中、错误状态要易于识别

### Android 适配要求

- 输入框需避让系统键盘
- 长文本自动折行
- 顶部状态栏适配安卓机型
- 适配暗色模式为增强项

## 18. Android 打包要求

- 支持调试包和正式包
- 若服务使用 `http`，需评估 Android 明文流量策略
- 若服务使用自签名证书，需额外处理证书信任问题
- 推荐尽早切换到 `https + 域名`

## 19. 验收标准

- 用户可保存 `baseUrl` 与 `apiKey`
- 用户可成功获取知识库列表
- 用户可选择知识库并开始会话
- 用户可在同一 `sessionId` 下连续发送 3 轮以上问题
- 用户可导入 URL 到指定知识库
- 项目可成功打包 Android 并在真机上运行
- 核心接口错误能给出明确提示

## 20. 里程碑

### M1：基础骨架

- 初始化 `uni-app` 项目
- 配置页面路由
- 完成请求封装与本地配置存储

### M2：知识库能力

- 完成知识库页
- 完成知识库列表拉取
- 完成 URL 导入

### M3：会话与聊天

- 完成会话列表页
- 打通新建会话
- 完成多轮聊天能力

### M4：Android 打包

- 完成 Android 真机联调
- 完成打包配置与基础发布能力

### M5：增强能力

- 更优流式输出
- 文件上传
- 历史搜索
- 多知识库会话

## 21. 开发优先级

### P0

- 配置页
- 请求封装
- 知识库列表
- 创建会话
- 多轮聊天
- 安卓打包

### P1

- 会话列表
- URL 导入
- 错误重试
- 草稿缓存

### P2

- 真流式输出
- 文件上传
- 搜索与会话分组

## 22. 建议的项目结构

```text
uniapp/
  src/
    pages/
      connect/index.vue
      knowledge/index.vue
      sessions/index.vue
      chat/index.vue
      settings/index.vue
    api/
      request.ts
      knowledge.ts
      session.ts
      chat.ts
    stores/
      app.ts
      knowledge.ts
      session.ts
      chat.ts
    utils/
      sse.ts
      storage.ts
      normalize.ts
    components/
      ChatMessage.vue
      ChatComposer.vue
      SessionCard.vue
      KnowledgeCard.vue
    types/
      index.ts
    App.vue
    main.ts
    pages.json
    manifest.json
```

## 23. 结论

该 `uni-app` 方案可以在最大限度复用现有 `miniprogram` 接口和业务逻辑的前提下，较快落地 Android 版本移动客户端。首版建议聚焦以下能力：

- 连接配置
- 知识库选择
- 会话列表
- 多轮聊天
- URL 导入
- Android 打包

这一路径改动成本可控，工程风险较低，也最适合快速形成一个稳定可用的移动端 MVP。
