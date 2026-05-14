# 画师日历排期 API 接口设计

## 基础信息

- Base URL: `/api/v1`
- 认证方式: JWT Bearer Token (请求头: `Authorization: Bearer <token>`)
- Content-Type: `application/json`

---

## 1. 获取某月所有事件列表

### 请求信息
```
GET /api/v1/schedules
```

### Query 参数
| 参数名 | 类型   | 必填 | 说明                  |
|--------|--------|------|-----------------------|
| year   | int    | 是   | 年份，如 2024         |
| month  | int    | 是   | 月份，1-12            |

### 请求示例
```http
GET /api/v1/schedules?year=2024&month=3 HTTP/1.1
Host: api.example.com
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

### 成功响应 (200 OK)
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "title": "Q版头像稿 - 客户A",
        "content": "粉色系可爱风格，需要加急",
        "start_time": "2024-03-15T00:00:00Z",
        "end_time": null,
        "type": 2,
        "color": "#FFB6C1",
        "is_all_day": true,
        "created_at": "2024-03-10T08:30:00Z"
      },
      {
        "id": 2,
        "title": "周末休息",
        "content": "处理个人事务",
        "start_time": "2024-03-23T00:00:00Z",
        "end_time": "2024-03-24T23:59:59Z",
        "type": 3,
        "color": "#999999",
        "is_all_day": true,
        "created_at": "2024-03-01T10:00:00Z"
      }
    ],
    "total": 2
  }
}
```

### 错误响应
```json
{
  "code": 40001,
  "message": "参数错误：month必须在1-12之间",
  "data": null
}
```

---

## 2. 新增日历事件

### 请求信息
```
POST /api/v1/schedules
```

### 请求体 (Request Body)
| 字段名    | 类型     | 必填 | 说明                           |
|-----------|----------|------|--------------------------------|
| title     | string   | 是   | 事件标题，最多128字符          |
| content   | string   | 否   | 详情内容                       |
| start_time| string   | 是   | 开始时间，ISO8601格式          |
| end_time  | string   | 否   | 结束时间(跨天事件)，ISO8601    |
| type      | int8     | 否   | 类型：1=普通,2=接稿单,3=请假   |
| color     | string   | 否   | 显示颜色，HEX格式，默认#6B8E6B |
| is_all_day| bool     | 否   | 是否全天事件，默认true         |

### 请求示例
```http
POST /api/v1/schedules HTTP/1.1
Host: api.example.com
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
Content-Type: application/json

{
  "title": "日系立绘 - 客户B",
  "content": "需要精细背景，预计3天完成",
  "start_time": "2024-03-20T00:00:00Z",
  "type": 2,
  "color": "#98D8C8"
}
```

### 成功响应 (201 Created)
```json
{
  "code": 0,
  "message": "创建成功",
  "data": {
    "id": 3,
    "title": "日系立绘 - 客户B",
    "content": "需要精细背景，预计3天完成",
    "start_time": "2024-03-20T00:00:00Z",
    "end_time": null,
    "type": 2,
    "color": "#98D8C8",
    "is_all_day": true,
    "created_at": "2024-03-10T14:22:00Z"
  }
}
```

### 错误响应
```json
{
  "code": 40002,
  "message": "标题不能为空",
  "data": null
}
```

---

## 3. 更新日历事件 (额外补充)

### 请求信息
```
PUT /api/v1/schedules/:id
```

### 请求体
同 POST，所有字段可选

### 成功响应 (200 OK)
```json
{
  "code": 0,
  "message": "更新成功",
  "data": { ...updated schedule... }
}
```

---

## 4. 删除日历事件 (额外补充)

### 请求信息
```
DELETE /api/v1/schedules/:id
```

### 成功响应 (200 OK)
```json
{
  "code": 0,
  "message": "删除成功",
  "data": null
}
```

---

## 类型定义参考

### ScheduleType 枚举
| 值 | 含义       | 推荐颜色   |
|----|------------|------------|
| 1  | 普通标记   | #6B8E6B    |
| 2  | 接稿单     | #FFB6C1    |
| 3  | 请假休息   | #999999    |
