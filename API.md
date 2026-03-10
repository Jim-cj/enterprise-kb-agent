# 企业知识库 Agent API 文档

## 基础信息

| 项目 | 值 |
|------|-----|
| 基础 URL | `http://localhost:8080/api/v1` |
| 健康检查 | `GET /health` |
| 协议 | HTTP/1.1 |
| 数据格式 | JSON |

---

## 接口列表

### 1. 健康检查

检查服务运行状态。

**请求**

```http
GET /health
```

**响应**

```json
{
  "status": "ok"
}
```

**HTTP 状态码**

| 状态码 | 说明 |
|--------|------|
| 200 | 服务正常运行 |

---

### 2. 对话接口 (SSE 流式响应)

与知识库 Agent 进行对话，采用 Server-Sent Events 实现流式响应。

**请求**

```http
POST /api/v1/chat
Content-Type: application/json
```

**请求体参数**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| query | string | 是 | 用户提问内容 |

**请求示例**

```json
{
  "query": "什么是企业知识库？"
}
```

**响应**

- Content-Type: `text/event-stream`
- 格式: SSE (Server-Sent Events)

**响应示例**

```
event: message
data: "企业知识库是一个"

event: message
data: "集中存储和管理"

event: message
data: "企业知识的系统。"
```

**错误响应**

| HTTP 状态码 | 错误信息 | 说明 |
|-------------|----------|------|
| 400 | `{"error": "无效的请求参数"}` | 请求参数格式错误 |
| 500 | `{"error": "创建对话流失败"}` | 服务端内部错误 |

---

### 3. 文件上传

上传文档到知识库进行异步处理。

**请求**

```http
POST /api/v1/upload
Content-Type: multipart/form-data
```

**请求参数**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| file | file | 是 | 上传的文件（支持 PDF、Word、TXT 等格式） |

**响应**

| 字段 | 类型 | 说明 |
|------|------|------|
| task_id | string | 任务唯一标识符，用于查询处理状态 |

**响应示例**

```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**错误响应**

| HTTP 状态码 | 错误信息 | 说明 |
|-------------|----------|------|
| 400 | `{"error": "无法获取上传的文件"}` | 文件上传失败 |
| 500 | `{"error": "无法读取文件内容"}` | 文件读取错误 |
| 500 | `{"error": "消息序列化失败"}` | 内部处理错误 |
| 500 | `{"error": "文件处理任务创建失败"}` | Kafka 消息发送失败 |

---

### 4. 查询任务状态

查询文件上传后的处理状态。

**请求**

```http
GET /api/v1/task/{task_id}
```

**路径参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| task_id | string | 是 | 上传接口返回的任务ID |

**响应**

| 字段 | 类型 | 说明 |
|------|------|------|
| task_id | string | 任务唯一标识符 |
| status | string | 任务状态：`pending` / `processing` / `completed` / `failed` |

**响应示例**

```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "pending"
}
```

**状态说明**

| 状态值 | 说明 |
|--------|------|
| pending | 等待处理 |
| processing | 正在处理 |
| completed | 处理完成 |
| failed | 处理失败 |

---

## CORS 配置

| 配置项 | 值 |
|--------|-----|
| 允许来源 | `http://localhost:5173` |
| 允许方法 | `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS` |
| 允许头部 | `Origin`, `Content-Type`, `Accept` |
| 暴露头部 | `Content-Length` |
| 允许凭证 | `true` |
| 预检缓存 | `12小时` |

---

## 错误码汇总

| HTTP 状态码 | 说明 |
|-------------|------|
| 200 | 请求成功 |
| 400 | 请求参数错误 |
| 500 | 服务器内部错误 |

---

## 使用示例

### cURL 示例

**健康检查**

```bash
curl -X GET http://localhost:8080/health
```

**对话接口**

```bash
curl -X POST http://localhost:8080/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"query": "什么是企业知识库？"}'
```

**文件上传**

```bash
curl -X POST http://localhost:8080/api/v1/upload \
  -F "file=@/path/to/document.pdf"
```

**查询任务状态**

```bash
curl -X GET http://localhost:8080/api/v1/task/550e8400-e29b-41d4-a716-446655440000
```

---

## 技术栈

- Go 1.25
- Gin 框架
- PostgreSQL + pgvector
- Redis
- Kafka
- OpenAI API
