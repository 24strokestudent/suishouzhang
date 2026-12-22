# 随手账 API 约定

这份文档给 Gin 后端用。前端只请求同源相对路径 `/api`，不包含任何服务端代码。

- 请求和响应都使用 JSON，`Content-Type: application/json`。
- 除注册、登录外，其余接口都要校验登录态。
- 登录成功后，前端把 `token` 存在浏览器 `localStorage` 的 `ledger_token` 里，之后每个请求带：

```http
Authorization: Bearer <token>
```

- 失败时统一返回：

```json
{ "error": "可读的错误说明" }
```

- 金额用 JSON 数字，单位为元，最多两位小数，例如 `32.5`。
- 日期用 `YYYY-MM-DD`，月份用 `YYYY-MM`。
- 记录类型 `type` 只能是 `income`（收入）或 `expense`（支出）。
- 分类和记录的 `id` 用整数。
- 用户只能访问自己的分类和记录。

建议状态码：

| 状态码 | 含义 |
| --- | --- |
| 200 | 成功 |
| 201 | 创建成功 |
| 204 | 删除成功，响应体为空 |
| 400 | 参数不合法 |
| 401 | 未登录、token 无效或已过期 |
| 404 | 资源不存在，或不属于当前用户 |
| 409 | 冲突，例如用户名已存在、分类仍被记录使用 |
| 500 | 服务器内部错误 |

删除接口前端也接受 `200` 且响应体为 `{ "ok": true }`。

---

## 1. 注册

`POST /api/auth/register`

不需要登录。

请求：

```json
{
  "username": "haotian",
  "password": "secret1"
}
```

建议校验：

- `username`：去掉首尾空格后 3 到 32 个字符
- `password`：6 到 72 个字符
- 用户名唯一

成功 `201`：

```json
{
  "id": 1,
  "username": "haotian"
}
```

失败示例：

- `400` `{ "error": "用户名至少 3 个字符" }`
- `409` `{ "error": "用户名已存在" }`

---

## 2. 登录

`POST /api/auth/login`

不需要登录。

请求：

```json
{
  "username": "haotian",
  "password": "secret1"
}
```

成功 `200`：

```json
{
  "token": "一段足够随机的字符串"
}
```

前端只读取 `token`。可以额外返回 `user`，前端会忽略。

失败示例：

- `400` `{ "error": "请填写用户名和密码" }`
- `401` `{ "error": "用户名或密码错误" }`

---

## 3. 退出

`POST /api/auth/logout`

需要登录。请求体可以是空对象 `{}`。

成功 `200`：

```json
{
  "ok": true
}
```

如果使用无状态 JWT，服务端可以直接返回成功；前端无论如何都会清掉本地 token。

---

## 4. 当前用户

`GET /api/auth/me`

需要登录。前端用它判断是否已登录，并在顶栏显示用户名。

成功 `200`：

```json
{
  "id": 1,
  "username": "haotian"
}
```

未登录 `401`：

```json
{ "error": "未登录或登录已过期" }
```

---

## 5. 分类列表

`GET /api/categories`

需要登录。

查询参数：

| 参数 | 必填 | 说明 |
| --- | --- | --- |
| `type` | 否 | `income` 或 `expense`。不传则返回当前用户的全部分类 |

成功 `200`：

```json
{
  "items": [
    { "id": 1, "name": "工资", "type": "income" },
    { "id": 2, "name": "餐饮", "type": "expense" }
  ]
}
```

没有数据时返回 `{ "items": [] }`。

---

## 6. 新增分类

`POST /api/categories`

需要登录。

请求：

```json
{
  "name": "餐饮",
  "type": "expense"
}
```

建议校验：

- `name` 去掉首尾空格后 1 到 20 个字符
- `type` 只能是 `income` 或 `expense`
- 同一用户、同一类型下名称不重复

成功 `201`：

```json
{
  "id": 2,
  "name": "餐饮",
  "type": "expense"
}
```

失败示例：

- `400` `{ "error": "分类名称不能为空" }`
- `409` `{ "error": "该分类已存在" }`

---

## 7. 重命名分类

`PUT /api/categories/:id`

需要登录。只改名称，不改类型。

请求：

```json
{
  "name": "餐饮美食"
}
```

成功 `200`：

```json
{
  "id": 2,
  "name": "餐饮美食",
  "type": "expense"
}
```

失败示例：

- `400` `{ "error": "分类名称不能为空" }`
- `404` `{ "error": "分类不存在" }`
- `409` `{ "error": "该分类已存在" }`

---

## 8. 删除分类

`DELETE /api/categories/:id`

需要登录。

成功 `204`，无响应体。

如果该分类下还有记账记录，建议返回：

- `409` `{ "error": "该分类下还有记录，无法删除" }`

不存在时：

- `404` `{ "error": "分类不存在" }`

---

## 9. 记录列表

`GET /api/records`

需要登录。

查询参数：

| 参数 | 必填 | 说明 |
| --- | --- | --- |
| `month` | 否 | `YYYY-MM`。首页和流水页默认传当前月 |
| `type` | 否 | `income` 或 `expense`。不传表示全部 |
| `category_id` | 否 | 分类 ID。不传表示全部 |
| `page` | 否 | 从 1 开始，默认 1 |
| `page_size` | 否 | 默认 20。首页最近记录传 8，流水页传 10 |

成功 `200`：

```json
{
  "items": [
    {
      "id": 10,
      "amount": 32.5,
      "type": "expense",
      "category_id": 2,
      "category_name": "餐饮",
      "occurred_on": "2026-12-19",
      "note": "午饭"
    }
  ],
  "page": 1,
  "page_size": 10,
  "total": 1
}
```

建议按 `occurred_on` 降序，同一天再按 `id` 降序。

没有数据时：

```json
{
  "items": [],
  "page": 1,
  "page_size": 10,
  "total": 0
}
```

---

## 10. 新增记录

`POST /api/records`

需要登录。

请求：

```json
{
  "amount": 32.5,
  "type": "expense",
  "category_id": 2,
  "occurred_on": "2026-12-19",
  "note": "午饭"
}
```

建议校验：

- `amount` 大于 0
- `type` 为 `income` 或 `expense`
- `category_id` 属于当前用户，且分类的 `type` 与记录一致
- `occurred_on` 为合法日期
- `note` 可选，最长 200 字；空字符串表示无备注

成功 `201`：返回完整记录对象，字段与列表项相同。

```json
{
  "id": 10,
  "amount": 32.5,
  "type": "expense",
  "category_id": 2,
  "category_name": "餐饮",
  "occurred_on": "2026-12-19",
  "note": "午饭"
}
```

失败示例：

- `400` `{ "error": "金额必须大于 0" }`
- `400` `{ "error": "分类与收支类型不一致" }`
- `404` `{ "error": "分类不存在" }`

---

## 11. 单条记录

`GET /api/records/:id`

需要登录。编辑页用它回填表单。

成功 `200`：字段与新增记录的响应相同。

不存在时：

- `404` `{ "error": "记录不存在" }`

---

## 12. 修改记录

`PUT /api/records/:id`

需要登录。请求体与新增记录相同：

```json
{
  "amount": 36,
  "type": "expense",
  "category_id": 2,
  "occurred_on": "2026-12-19",
  "note": "午饭加饮料"
}
```

成功 `200`：返回更新后的完整记录对象。

失败状态码与新增记录相同，另外记录不存在时返回 `404`。

---

## 13. 删除记录

`DELETE /api/records/:id`

需要登录。

成功 `204`，无响应体。

不存在时：

- `404` `{ "error": "记录不存在" }`

---

## 14. 月度汇总

`GET /api/summary?month=YYYY-MM`

需要登录。`month` 必填。

成功 `200`：

```json
{
  "income": 8000,
  "expense": 1234.5,
  "balance": 6765.5
}
```

计算方式：

- `income`：该月所有收入之和
- `expense`：该月所有支出之和
- `balance`：`income - expense`

该月没有记录时三个字段都返回 `0`。

`month` 缺失或格式不对：

- `400` `{ "error": "month 必须是 YYYY-MM" }`

---

## 前端页面和接口的对应关系

| 页面 | 会调用的接口 |
| --- | --- |
| `web/login.html` | `POST /api/auth/login`，以及用 `GET /api/auth/me` 检查是否已登录 |
| `web/register.html` | `POST /api/auth/register` |
| `web/index.html` | `GET /api/auth/me`，`GET /api/summary`，`GET /api/records` |
| `web/records.html` | `GET /api/auth/me`，`GET /api/categories`，`GET /api/records`，`DELETE /api/records/:id` |
| `web/record.html` | `GET /api/auth/me`，`GET /api/categories?type=`，`GET /api/records/:id`，`POST /api/records`，`PUT /api/records/:id` |
| `web/categories.html` | `GET /api/auth/me`，`GET /api/categories?type=`，`POST /api/categories`，`PUT /api/categories/:id`，`DELETE /api/categories/:id` |
| 顶栏退出 | `POST /api/auth/logout` |

所有请求都集中在 `web/js/api.js` 的 `LedgerAPI` 里。

---

## Gin 托管静态页时的注意点

1. 先注册 `/api/...` 路由，再托管 `web/` 目录，避免静态文件抢走接口。
2. 把 `web/` 当作网站根目录。页面里的 CSS、JS 使用相对路径，例如 `css/style.css`、`js/api.js`。
3. 接口必须返回 JSON。如果 `/api/auth/me` 落到静态 404 页面，前端会显示“后端尚未连接”。
4. 开发时如果前后端不同源，需要自己处理跨域；当前前端按同源 `/api` 编写。
