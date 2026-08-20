# Observatory Notebook

## 项目目标
Observatory Notebook 是一个本地运行的观测记录服务，用于把野外观测员提交的天象记录、分类标签和审核结论组织成可追踪的观测笔记。系统强调记录状态流转、事件通知和跨模块汇总，不依赖外部服务。

## 用户角色
- 观测员：提交和检索观测记录。
- 审核员：复核记录、添加审核意见。
- 值班协调员：从已审核记录生成观测简报。

## 核心实体
- Observation：一次观测，包含目标、时间、地点和描述。
- Review：对观测的审核结论与备注。
- Briefing：按时间范围汇总的一份值班简报。
- JournalEvent：记录状态变化，供审计与统计使用。

## 业务流程
### record-observation
角色为观测员。通过 HTTP POST 提交观测，服务校验必填字段、规范化标签并写入存储，再发布记录创建事件。成功结果是状态为 pending 的观测可被查询；失败场景包括时间无效、描述为空或重复 ID。验证方式是 API 集成测试。
### review-observation
角色为审核员。先读取 pending 观测，再提交 accepted 或 rejected 结论，服务检查状态并写入审核记录，最后发布状态事件。成功结果是观测状态可查询；失败场景包括未知观测、非法结论和重复审核。验证方式是状态流转测试。
### compose-briefing
角色为值班协调员。按时间窗口读取已审核观测，使用标签与状态聚合器生成简报，保存简报并返回摘要。成功结果是简报包含匹配观测和统计信息；失败场景包括无效时间窗口或没有可用记录。验证方式是 HTTP API 和工作流测试。

## 状态与规则
观测初始状态为 pending，只能从 pending 进入 accepted 或 rejected。只有 accepted 记录可以进入简报。标签去重并按小写排序。所有状态变化生成带序号的事件。

## 接口与验证
- `GET /healthz` 返回服务状态。
- `POST /observations` 创建观测。
- `GET /observations` 查询观测，可按状态筛选。
- `POST /observations/{id}/review` 提交审核。
- `POST /briefings` 生成时间范围简报。
- `GET /briefings/{id}` 读取简报。

## 运行
`go build ./...`、`go test ./...`，然后运行 `go run ./cmd/server`。默认监听 `127.0.0.1:18080`。
