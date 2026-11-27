# BytePlus Supabase CLI

`byteplus-supabase-cli` 是 BytePlus Supabase 的命令行工具，覆盖从开发到发布的全链路：项目管理、数据库操作、Auth/Storage 配置、Edge Function 部署、Pages 发布、Sandbox 和 AI Gateway。

## 安装登录

需要 Node.js 18+。

```bash
npx @byteplus-supabase/cli@latest install
```

### 终端登录

```bash
byteplus-supabase-cli login
byteplus-supabase-cli status
```

`login` 会打开 BytePlus Console 登录流程。

### 非 TTY / 远程登录

```bash
byteplus-supabase-cli login --remote
byteplus-supabase-cli status -o json
```

CLI 输出授权地址，在可访问浏览器的设备上完成授权即可。

## 核心概念

```text
Project（分类维度）
  ├── Workspace A
  ├── Workspace B
  └── Workspace C

Workspace（实际使用单元）
  ├── 默认 Branch
  └── Preview Branch
```

- **Workspace**：Supabase 应用后端单元，包含数据库、Auth、Storage、Functions。
- **Project**：BytePlus 侧对 Workspace 的分类和筛选维度，不影响 Workspace 内部使用。
- **Branch**：Workspace 内的隔离环境，区分开发/测试/生产。不传 `--branch-id` 时默认使用默认 Branch。

Workspace 是实际操作单元，大多数命令会自动提示选择或从配置解析所需 Project，无需手动传 `--project-id`。

## 场景一：接入已有 Workspace

团队已创建 workspace，你需要确认目标环境并开始开发。

```bash
export WORKSPACE_ID=<workspace-id>
export BRANCH_ID=<branch-id>

# 查看服务端点
byteplus-supabase-cli endpoints list \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"

# 查看 API Key（请勿提交到代码仓库）
byteplus-supabase-cli workspaces api-keys \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"

# 连通性检查
byteplus-supabase-cli db query "select now()" \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"
```

前端或移动端只使用 Supabase URL 和 anon key。`service_role` 仅限服务端使用。

## 场景二：创建开发环境

```bash
# 创建 workspace（会提示选择 Project，选 default 即可）
byteplus-supabase-cli workspaces create <workspace-name>

export WORKSPACE_ID=<workspace-id>

# 创建 preview branch 做功能开发
byteplus-supabase-cli branches create <branch-name> \
  --workspace-id "$WORKSPACE_ID"

byteplus-supabase-cli branches list \
  --workspace-id "$WORKSPACE_ID"
```

开发和测试用 preview branch，确认变更后再操作默认 branch。

## 场景三：数据库操作与类型生成

### 查询与执行

```bash
# 执行 SQL
byteplus-supabase-cli db query \
  "select id, email from public.users limit 20" \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"

# 从文件执行 SQL
byteplus-supabase-cli db query \
  --file ./sql/001_create_tables.sql \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"
```

### 常用数据库命令

| 需求 | 命令 |
| --- | --- |
| 查看数据库 | `db databases list` |
| 创建数据库 | `db databases create <name>` |
| 查看账号 | `db accounts list` |
| 重置账号密码 | `db accounts reset-password <name>` |
| 获取连接字符串 | `db connection-string` |
| 检查安全/性能 | `db advisors` |

### 生成类型

```bash
byteplus-supabase-cli gen types \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID" \
  --lang typescript
```

支持 TypeScript、Go、Swift。

## 场景四：Edge Function

```bash
# 创建函数模板
byteplus-supabase-cli functions new hello

# 编辑后发布
byteplus-supabase-cli functions deploy hello \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"

# 查看已发布函数
byteplus-supabase-cli functions list \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID"
```

发布多个函数或使用 import map：

```bash
byteplus-supabase-cli functions deploy hello another-function \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID" \
  --import-map ./import_map.json
```

默认保留 JWT 校验。仅在明确需要公开入口并自行鉴权时使用 `--no-verify-jwt`。

## 场景五：发布 Pages

```bash
byteplus-supabase-cli pages publish ./web \
  --workspace-id "$WORKSPACE_ID" \
  --branch-id "$BRANCH_ID" \
  --name my-site \
  --framework vite \
  --build-command "npm run build" \
  --output-dir dist
```

Branch 已绑定 Pages 项目时会直接部署到已有项目，首次发布才需要 `--name`。

典型发布闭环：

```text
本地修改 → preview branch → pages publish → 验证 → 默认 branch
```

## 场景六：Auth、Storage 与 AI

| 应用需求 | 命令 |
| --- | --- |
| 用户注册/登录/第三方登录 | `auth config`、`auth hooks`、`auth third-party` |
| 查看/维护 Storage 文件 | `storage ls`、`storage cp`、`storage mv`、`storage rm` |
| 管理 Storage bucket | `storage buckets` |
| 管理函数密钥 | `secrets list`、`secrets set`、`secrets unset` |
| 接入模型并验证调用 | `ai-gateway models list`、`ai-gateway test`、`ai-gateway chat` |

## AI 工具集成

BytePlus Supabase 为 AI 编程工具提供两种集成形态：

| 形态 | 用途 | 传输 | 适用场景 |
| --- | --- | --- | --- |
| MCP Server | AI 工具调用 CLI 能力 | stdio（本地） / Streamable HTTP（远程） | 工具调用 |
| Skill | AI Agent 的操作指南和命令知识包 | 文件 | 引导 Agent 正确使用 CLI |

### MCP Server

**本地 MCP**（stdio 模式，适合本地开发）：

```bash
byteplus-supabase-cli mcp serve
```

配置到 Claude、Cursor 等工具的 MCP Server 配置中即可。可以限制 workspace 范围：

```bash
byteplus-supabase-cli mcp serve --workspace-ref <workspace-id>
```

**远程 MCP**（无需本地安装 CLI）：

在支持 Remote MCP 的 AI 工具中添加地址：

```text
https://mcp.supabase.bytepluses.com/mcp
```

首次连接时按工具提示完成 BytePlus 登录和授权。

### Skill

Skill 随 npm 包分发，安装或刷新：

```bash
npx @byteplus-supabase/cli@latest install
```

仅刷新已安装的 Skill：

```bash
byteplus-supabase-cli skills install
```

Skill 安装到 `~/.agents/skills/byteplus-supabase/`，包含以下参考文档：

- 命令能力矩阵和参数参考
- 数据库、Schema、RLS、SQL 工作流
- Auth、Storage、Edge Functions、Pages
- Sandbox 和 AI Gateway
- IAM 权限、认证、路由和安全排查
- TypeScript/Python 应用接入指南

## 升级与卸载

升级：

```bash
npx @byteplus-supabase/cli@latest install
```

刷新 Skill：

```bash
npx @byteplus-supabase/cli@latest install --force
```

完整卸载：

```bash
byteplus-supabase-cli uninstall --yes
byteplus-supabase-cli logout
```
