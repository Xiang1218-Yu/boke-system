# 节目库检索工作台：分享链接参数说明与验证记录

节目库（`/episodes`）是内容运营的协作检索工作台：筛选条件、排序、页码和视图模式全部保存在 URL 中，链接可直接分享给同事；编辑可保存个人常用检索（视图），从节目详情可返回原列表与滚动位置。未发布内容按所有权隔离，列表、详情与分享链接看到的数据不互相矛盾。

## 一、分享链接参数逐项说明

链接形如：

```
/episodes?channel=1&due=this_week&sort=created_at&order=asc&view=cards&page=2&page_size=10
```

| 参数 | 取值 | 默认 | 含义 | 可见性规则 |
|---|---|---|---|---|
| `channel` | 频道 ID | 无 | 目标栏目。未选择时页面提示先选频道 | 非所有者打开时标注"（来自分享）"，且仅能看到已发布内容 |
| `keyword` | 任意文本，≤100 字 | 无 | 标题 / 简介模糊搜索 | 对所有人生效，但非所有者仍只在已发布范围内匹配 |
| `status` | `draft`（草稿/未完成审核）、`scheduled`（待发布）、`published`（已发布）、`archived`（归档） | 全部 | 状态筛选，与 `due` 互斥 | 仅频道所有者与管理员生效；其他人打开时从链接中剥离 |
| `due` | `this_week`（本周待发布，服务器本地时区周一 00:00 起算）、`overdue`（逾期未发布） | 无 | 排期筛选，隐含 `status=scheduled` 并覆盖 `status` | 同上，仅所有者与管理员生效 |
| `sort` | `published_at`、`created_at`、`updated_at`、`play_count`、`duration`、`episode_number`、`title` | `published_at` | 排序字段，服务端白名单校验，非法值回退默认 | 对所有人生效 |
| `order` | `desc` / `asc` | `desc` | 排序方向 | 对所有人生效 |
| `view` | `table` / `cards` | `table` | 列表展示模式（表格 / 卡片） | 对所有人生效 |
| `page` | ≥1 整数 | 1 | 页码，超出范围自动收敛到末页 | 对所有人生效 |
| `page_size` | `10` / `20` / `50` | `20` | 每页条数 | 对所有人生效 |

补充规则：

- **规范化**：参数按固定顺序输出，默认值省略；同一检索状态永远生成同一条链接。
- **互斥**：`due` 与 `status` 不允许同时出现在最终链接中，避免参数自相矛盾。
- **身份识别**：列表（`GET /api/v1/channels/:id/episodes`）与详情（`GET /api/v1/episodes/:id`）走可选鉴权——已发布内容公开可读；未发布内容仅频道所有者与管理员可见，其他人访问未发布详情返回 403。
- **个人视图**：`GET/POST/DELETE /api/v1/views`（需登录），按 `(user_id, name)` 隔离，同名保存即覆盖；保存内容为上述参数的净化形式（白名单 + 排序键），他人不可见、不可删。
- **返回位置**：从列表进入详情时记录当前链接与滚动位置（sessionStorage），详情页"← 返回节目库"按原链接返回并恢复滚动。

## 二、验证记录（2026-08-25，本机 8081 端口）

测试账号：所有者 `admin`（管理员，频道 1"运营栏目"的所有者）、同事 `editor2`（普通用户，无频道）。
测试数据：频道 1 下 5 条节目——id1 本周三上线（scheduled 08-26）、id2 本周六上线（scheduled 08-29）、id3 下周三上线（scheduled 09-02）、id4 上周已过期未发（scheduled 08-20）、id5 已发布节目（published）。

### 场景一：所有者筛选返回 → 分享 → 存为视图

操作：

1. admin 登录后直接打开链接 `/episodes?channel=1&due=this_week&sort=created_at&order=asc`。
2. 点"🔗 复制链接"，再点"☆ 存为视图"，接受建议名"运营栏目 · 本周待发布"。

结果：

- 控件全部从链接恢复：频道=运营栏目、排期=本周待发布、排序=创建时间、方向=↑ 升序。
- 列表与 API 一致，共 2 条：id1、id2（均 scheduled，按创建时间升序）；`due=this_week` 接口返回 `total: 2`。
- "我的视图"新增 1 条；再次同名保存为覆盖更新（视图 id 不变）。

### 场景二：同事打开分享链接（权限隔离）

操作：

1. 退出 admin，改用 editor2 登录，打开同一条链接 `/episodes?channel=1&due=this_week&sort=created_at&order=asc`。
2. 再直接访问未发布详情 `/player?id=1` 与已发布详情 `/player?id=5`。

结果：

- URL 被规范化为 `/episodes?channel=1&sort=created_at&order=asc`——`due=this_week` 被自动剥离。
- 频道下拉显示"频道 #1（来自分享）"；状态、排期下拉被禁用，并提示"该频道非你所有，仅显示已发布内容"。
- 列表只显示 1 条：id5 已发布节目（共 1 条），排序参数保留生效。
- `/player?id=1`（未发布）显示"该节目未发布，仅频道所有者和管理员可见"（接口 403）；`/player?id=5`（已发布）正常打开。
- editor2 的"我的视图"列表为空，看不到也删不掉 admin 的视图（接口 404）。

### API 级验证矩阵（同批数据）

| 请求 | 所有者 admin | 同事 editor2 | 匿名 |
|---|---|---|---|
| 列表 `status=scheduled` | total 4（id1–4） | total 1（仅 id5 published） | total 1（仅 id5） |
| 列表 `due=this_week` | total 2（id1、id2） | total 1（due 被忽略） | total 1 |
| 列表 `due=overdue` | total 1（id4） | total 1（due 被忽略） | total 1 |
| 详情 未发布 id1 | 200 | 403 no permission | 403 no permission |
| 详情 已发布 id5 | 200 | 200 | 200 |
| 视图 `GET /views` | 本人列表 | 空列表 | 401 |
| 视图 `DELETE /views/:id`（他人） | — | 404 | 401 |

一致性确认：RSS（`GET /api/v1/channels/1/rss`）仍只输出已发布节目且要求频道审核通过（当前频道未审核返回 403，为既有规则）；`/episodes/published`、全平台搜索均只含已发布内容，与列表、详情、分享链接不矛盾。
