# React 公域数据分析 API 文档

## 1. 定位

本文档面向 React 前端项目，用于调用当前 `xiaohongshu-mcp` 服务完成小红书数据采集。

当前 MCP 服务只负责封装小红书能力为 HTTP API：

- 检查登录状态
- 获取扫码登录二维码
- 搜索帖子列表
- 获取帖子详情、评论、二级评论
- 获取用户主页信息

React 项目负责：

- 页面展示
- 查询条件管理
- 批量队列和进度展示
- 数据库存储
- 大模型打标分析
- 导出

## 2. Base URL

本地默认地址：

```text
http://127.0.0.1:18060
```

如果部署到服务器，把 `127.0.0.1` 替换为服务器域名或 IP。

## 3. 通用响应

### 3.1 成功响应

```json
{
  "success": true,
  "data": {},
  "message": "操作成功"
}
```

### 3.2 失败响应

```json
{
  "error": "错误说明",
  "code": "ERROR_CODE",
  "details": "详细错误"
}
```

## 4. 前端推荐调用流程

```text
1. React 启动或执行查询前，调用检查登录状态 API
2. 如果未登录，调用二维码 API，并在页面展示二维码
3. 用户扫码后，React 轮询检查登录状态 API
4. 登录成功后，调用搜索帖子 API
5. React 过滤 modelType !== "note" 的结果
6. React 按小并发逐条调用帖子详情 API
7. 如需补充作者或评论用户资料，再调用用户主页 API
8. React 自行保存数据、展示进度、调用大模型、入库和导出
```

建议详情抓取并发控制在 `1-2`，每条间隔 `1-3` 秒。

## 5. API 列表

| MCP 工具 | HTTP API | 用途 |
| --- | --- | --- |
| `check_login_status` | `GET /api/v1/login/status` | 检查登录状态 |
| `get_login_qrcode` | `GET /api/v1/login/qrcode` | 获取扫码登录二维码 |
| `search_feeds` | `POST /api/v1/analysis/search` | 搜索帖子列表 |
| `get_feed_detail` | `POST /api/v1/analysis/feed-detail` | 获取帖子详情、评论、二级评论 |
| `user_profile` | `POST /api/v1/user/profile` | 获取用户主页信息 |

## 6. 登录状态

### 6.1 检查登录状态

```http
GET /api/v1/login/status
```

### 响应示例

```json
{
  "success": true,
  "data": {
    "is_logged_in": true,
    "username": ""
  },
  "message": "检查登录状态成功"
}
```

### 前端使用

- 每次开始搜索前调用。
- `is_logged_in=true` 才允许执行搜索。
- `is_logged_in=false` 时调用二维码接口。

## 7. 扫码登录

### 7.1 获取登录二维码

```http
GET /api/v1/login/qrcode
```

### 响应示例

```json
{
  "success": true,
  "data": {
    "timeout": "300",
    "is_logged_in": false,
    "img": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAA..."
  },
  "message": "获取登录二维码成功"
}
```

### 前端使用

- 如果 `is_logged_in=true`，说明当前已经登录，不需要展示二维码。
- 如果 `is_logged_in=false`，把 `img` 放到 `<img />` 中展示。
- 用户扫码后，每 `2-3` 秒调用一次 `/api/v1/login/status`。
- 二维码过期后重新调用本接口。

## 8. 搜索帖子

### 8.1 搜索接口

```http
POST /api/v1/analysis/search
Content-Type: application/json
```

### 请求示例：无筛选

```json
{
  "keyword": "小米汽车",
  "limit": 20
}
```

### 请求示例：带筛选

```json
{
  "keyword": "小米汽车",
  "limit": 20,
  "filters": {
    "sort_by": "最新",
    "note_type": "图文",
    "publish_time": "一周内",
    "search_scope": "不限",
    "location": "同城"
  }
}
```

### 请求字段说明

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `keyword` | string | 是 | 搜索关键词 |
| `limit` | number | 否 | 限制返回的搜索结果数量。不传或小于等于 `0` 表示返回当前搜索页全部结果，最大 `100` |
| `filters` | object | 否 | 小红书搜索筛选项 |

### filters 可选值

| 字段 | 可选值 |
| --- | --- |
| `sort_by` | `综合` / `最新` / `最多点赞` / `最多评论` / `最多收藏` |
| `note_type` | `不限` / `视频` / `图文` |
| `publish_time` | `不限` / `一天内` / `一周内` / `半年内` |
| `search_scope` | `不限` / `已看过` / `未看过` / `已关注` |
| `location` | `不限` / `同城` / `附近` |

### 响应示例

```json
{
  "success": true,
  "data": {
    "feeds": [
      {
        "xsecToken": "ABWyqUbnVq5TyO87tUMDLuNPaVsjnsnojlfE_HlfJ0Quo=",
        "id": "6a26c9af0000000006023488",
        "modelType": "note",
        "noteCard": {
          "type": "normal",
          "displayTitle": "小米YU7五个配置，分别适合哪些人？",
          "user": {
            "userId": "6770084f0000000018016e8a",
            "nickname": "阿尔法车库",
            "nickName": "阿尔法车库",
            "avatar": "https://..."
          },
          "interactInfo": {
            "liked": false,
            "likedCount": "13",
            "sharedCount": "6",
            "commentCount": "2",
            "collectedCount": "9",
            "collected": false
          },
          "cover": {
            "width": 1080,
            "height": 1440,
            "urlPre": "http://...",
            "urlDefault": "http://..."
          }
        },
        "index": 0
      }
    ],
    "count": 1
  },
  "message": "搜索Feeds成功"
}
```

### 前端使用

后续调用详情接口时使用：

```text
feed_id = feeds[i].id
xsec_token = feeds[i].xsecToken
```

必须过滤非帖子数据：

```ts
const notes = feeds.filter((item) => item.modelType === "note")
```

## 9. 获取帖子详情、评论、二级评论

### 9.1 详情接口

```http
POST /api/v1/analysis/feed-detail
Content-Type: application/json
```

### 请求示例：只取默认评论

```json
{
  "feed_id": "6a26c9af0000000006023488",
  "xsec_token": "ABWyqUbnVq5TyO87tUMDLuNPaVsjnsnojlfE_HlfJ0Quo=",
  "load_all_comments": false
}
```

### 请求示例：加载更多评论和二级评论

```json
{
  "feed_id": "6a26c9af0000000006023488",
  "xsec_token": "ABWyqUbnVq5TyO87tUMDLuNPaVsjnsnojlfE_HlfJ0Quo=",
  "load_all_comments": true,
  "comment_config": {
    "max_comment_items": 20,
    "click_more_replies": true,
    "max_replies_threshold": 10,
    "scroll_speed": "normal"
  }
}
```

### 请求字段说明

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `feed_id` | string | 是 | 搜索结果里的 `id` |
| `xsec_token` | string | 是 | 搜索结果里的 `xsecToken` |
| `load_all_comments` | boolean | 否 | 是否滚动加载更多一级评论 |
| `comment_config.max_comment_items` | number | 否 | 最多加载一级评论数量，建议先用 `20-50` |
| `comment_config.click_more_replies` | boolean | 否 | 是否展开二级评论 |
| `comment_config.max_replies_threshold` | number | 否 | 二级评论超过该数量时跳过，降低耗时和风控风险 |
| `comment_config.scroll_speed` | string | 否 | `slow` / `normal` / `fast` |

### 响应示例

```json
{
  "success": true,
  "data": {
    "feed_id": "6a26c9af0000000006023488",
    "data": {
      "note": {
        "noteId": "6a26c9af0000000006023488",
        "xsecToken": "ABWyqUbnVq5TyO87tUMDLuNPaVsjnsnojlfE_HlfJ0Quo=",
        "title": "小米YU7五个配置，分别适合哪些人？",
        "desc": "正文内容...",
        "type": "normal",
        "time": 1780926895000,
        "ipLocation": "上海",
        "user": {
          "userId": "6770084f0000000018016e8a",
          "nickname": "阿尔法车库",
          "avatar": "https://..."
        },
        "interactInfo": {
          "likedCount": "13",
          "commentCount": "2",
          "collectedCount": "9"
        },
        "imageList": [
          {
            "width": 1080,
            "height": 1440,
            "urlDefault": "http://...",
            "urlPre": "http://..."
          }
        ]
      },
      "comments": {
        "list": [
          {
            "id": "6a26ceba000000002701dff2",
            "noteId": "6a26c9af0000000006023488",
            "content": "城里办事就开yu7",
            "likeCount": "0",
            "createTime": 1780928186000,
            "ipLocation": "上海",
            "userInfo": {
              "userId": "6342880c000000001901edad",
              "nickname": "1Ran"
            },
            "subCommentCount": "1",
            "subComments": [
              {
                "id": "6a2815d7000000002a02dc40",
                "content": "可以，过年回村再换特斯拉",
                "createTime": 1781011927000,
                "ipLocation": "上海",
                "showTags": ["is_author"]
              }
            ]
          }
        ],
        "cursor": "6a26ceba000000002701dff2",
        "hasMore": false
      }
    }
  },
  "message": "获取Feed详情成功"
}
```

### 前端使用

- `data.note.time` 是毫秒时间戳。
- `data.comments.list[].createTime` 是毫秒时间戳。
- 帖子正文用于大模型分析：`data.note.desc`。
- 评论分析使用：`data.comments.list` 和 `subComments`。
- 作者 ID：`data.note.user.userId`。
- 评论用户 ID：`data.comments.list[].userInfo.userId`。

## 10. 获取用户主页信息

### 10.1 用户主页接口

```http
POST /api/v1/user/profile
Content-Type: application/json
```

### 请求示例

```json
{
  "user_id": "6770084f0000000018016e8a",
  "xsec_token": "ABWyqUbnVq5TyO87tUMDLuNPaVsjnsnojlfE_HlfJ0Quo="
}
```

### 请求字段说明

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `user_id` | string | 是 | 作者或评论用户 ID |
| `xsec_token` | string | 是 | 通常来自搜索结果或详情结果中的 token |

### 响应示例

```json
{
  "success": true,
  "data": {
    "data": {
      "userBasicInfo": {
        "gender": 0,
        "ipLocation": "上海",
        "desc": "用户简介",
        "nickname": "阿尔法车库",
        "redId": "用户小红书号"
      },
      "interactions": [
        {
          "type": "fans",
          "name": "粉丝",
          "count": "1000"
        }
      ],
      "feeds": []
    }
  },
  "message": "result.Message"
}
```

### 前端使用

- 该接口适合补充用户画像。
- 不建议阻塞主采集流程。
- 如果失败，可以记录失败并跳过，后续重试。

## 11. React 批量采集建议

React 侧建议自行维护队列：

```text
1. searchFeeds(keyword, filters, limit)
2. filter modelType === "note"
3. queue feed items
4. 以 1-2 并发调用 getFeedDetail
5. 每条请求间隔 1-3 秒
6. 把完成数量 / 总数量展示为进度
7. 将详情和评论保存到 React 项目的数据库
8. 数据保存完成后再调用大模型打标
```

建议默认参数：

```json
{
  "load_all_comments": true,
  "comment_config": {
    "max_comment_items": 20,
    "click_more_replies": false,
    "max_replies_threshold": 10,
    "scroll_speed": "normal"
  }
}
```

当用户明确需要二级评论时，再把 `click_more_replies` 改为 `true`。

## 12. 风险和限制

### 12.1 搜索不是全量

`search_feeds` 返回的是当前搜索页可获取到的一批结果，不是小红书全量搜索结果。
如果传入 `limit`，服务端会在返回前截断 `feeds`，并同步更新 `count`。

### 12.2 地区和时间筛选受小红书页面限制

当前可用筛选来自小红书网页：

- 时间：`一天内` / `一周内` / `半年内`
- 地区：`同城` / `附近`

如果 React 需要任意时间范围或任意地区，应在拿到详情后用：

- `note.time`
- `note.ipLocation`
- `comments.list[].ipLocation`

做二次过滤。

### 12.3 不建议高并发

详情和评论抓取会打开浏览器页面。并发过高会导致：

- 页面卡死
- 请求超时
- 账号风控
- 登录状态异常

建议：

```text
详情并发: 1-2
每条间隔: 1-3 秒
评论数量: 先限制 20-50
二级评论: 默认关闭
```

### 12.4 user_profile 稳定性较低

`user_profile` 对 `xsec_token` 更敏感，失败率可能高于搜索和详情。建议作为补充接口，不作为主流程必需步骤。

## 13. TypeScript 类型建议

```ts
export interface ApiResponse<T> {
  success: boolean
  data: T
  message?: string
}

export interface ApiError {
  error: string
  code: string
  details?: unknown
}

export interface SearchRequest {
  keyword: string
  limit?: number
  filters?: {
    sort_by?: "综合" | "最新" | "最多点赞" | "最多评论" | "最多收藏"
    note_type?: "不限" | "视频" | "图文"
    publish_time?: "不限" | "一天内" | "一周内" | "半年内"
    search_scope?: "不限" | "已看过" | "未看过" | "已关注"
    location?: "不限" | "同城" | "附近"
  }
}

export interface FeedDetailRequest {
  feed_id: string
  xsec_token: string
  load_all_comments?: boolean
  comment_config?: {
    max_comment_items?: number
    click_more_replies?: boolean
    max_replies_threshold?: number
    scroll_speed?: "slow" | "normal" | "fast"
  }
}
```
