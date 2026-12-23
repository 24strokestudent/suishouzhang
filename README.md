# 随手账前端

这是一个个人记账网站的静态前端，页面是中文。版式按瑞士国际主义风格：网格、左对齐、大标题、细线和红黑配色。后端请按 [API.md](API.md) 自己用 Go Gin 实现。本仓库不包含 Go、数据库或服务端代码。

## 页面

| 文件 | 作用 |
| --- | --- |
| `web/login.html` | 登录 |
| `web/register.html` | 注册 |
| `web/index.html` | 本月收入、支出、结余，以及最近记录 |
| `web/records.html` | 按月份、类型、分类筛选流水，支持编辑和删除 |
| `web/record.html` | 新增或编辑一笔记录 |
| `web/categories.html` | 收入 / 支出分类的新增、重命名、删除 |

共用资源：

- `web/css/style.css`
- `web/js/api.js`：全部 `/api` 请求
- `web/js/common.js`：导航、登录检查、后端未连接提示

## 本地先看页面

在仓库根目录执行：

```bash
python3 -m http.server 8080 --directory web
```

浏览器打开 `http://127.0.0.1:8080/login.html`。

这时还没有 Gin 接口，页面仍会渲染，并提示“后端尚未连接”。这是预期行为，前端不会用本地假数据冒充后端。

## 接到 Gin

1. 按 `API.md` 实现 `/api` 路由。
2. 先注册 API，再把 `web/` 作为静态目录托管。
3. 登录成功后，前端会保存 token，并在后续请求里带上 `Authorization: Bearer <token>`。

## 协作开发

- **项目负责人 / 主开发者**：`24strokestudent`
- **AI 研发搭档**：哈基米（Antigravity）—— 需求梳理、代码 Review、数据库设计与测试编写协作
