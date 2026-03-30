package mock

// Scenario defines a predefined conversation exchange.
type Scenario struct {
	Name      string
	User      string
	ToolCalls []MockToolCall
	Reply     string
}

// MockToolCall defines a tool invocation and its result.
type MockToolCall struct {
	Name   string
	Input  string
	Result string
}

var scenarios = []Scenario{
	{
		Name:      "attendance_check",
		User:      "帮我查下本月考勤",
		ToolCalls: []MockToolCall{{Name: "feishu_get_attendance", Input: `{"month":"2026-03"}`, Result: "22天正常, 1天请假(3月15日事假)"}},
		Reply:     "本月您的考勤情况如下：\n• 正常出勤：22 天\n• 请假：1 天（3月15日，事假）",
	},
	{
		Name:      "schedule_query",
		User:      "今天下午有什么会议？",
		ToolCalls: []MockToolCall{{Name: "feishu_calendar_list", Input: `{"date":"2026-03-29"}`, Result: "14:00 产品评审会, 16:00 周报"}},
		Reply:     "今天下午有两个会议：\n• 14:00 产品评审会\n• 16:00 周报",
	},
	{
		Name:      "task_create",
		User:      "帮我创建一个任务：修复登录页面的样式问题",
		ToolCalls: []MockToolCall{{Name: "feishu_task_create", Input: `{"title":"修复登录页面样式问题","assignee":"ou_user001"}`, Result: "任务已创建，ID: task_001"}},
		Reply:     "已为您创建任务：\n• 标题：修复登录页面样式问题\n• 状态：待处理",
	},
	{
		Name:      "data_query",
		User:      "查一下上周的销售数据",
		ToolCalls: []MockToolCall{{Name: "bitable_query", Input: `{"table":"sales","range":"last_week"}`, Result: "总销售额: ¥128,500, 订单数: 342"}},
		Reply:     "上周销售数据：\n• 总销售额：¥128,500\n• 订单数：342\n• 日均销售额：¥18,357",
	},
	{
		Name:  "simple_question",
		User:  "公司的报销流程是什么？",
		Reply: "公司报销流程如下：\n1. 在OA系统提交报销申请\n2. 直属领导审批\n3. 财务审核\n4. 款项打入工资账户（通常3-5个工作日）",
	},
	{
		Name:      "web_search",
		User:      "Go 1.23 有什么新特性？",
		ToolCalls: []MockToolCall{{Name: "web_search", Input: `{"query":"Go 1.23 new features"}`, Result: "Go 1.23 新增了 range over func, improved iterators..."}},
		Reply:     "Go 1.23 主要新特性：\n• range over func（函数迭代器）\n• 改进的标准库迭代器支持\n• 性能优化（编译速度提升约 5%）",
	},
	{
		Name:  "translation",
		User:  "帮我把这段话翻译成英文：我们的产品已经准备好发布了",
		Reply: "翻译结果：\n\"Our product is ready for release.\"",
	},
	{
		Name:  "code_review",
		User:  "帮我看下这段代码有什么问题：for i := 0; i < len(users); i++ { go process(users[i]) }",
		Reply: "这段代码有一个常见的并发问题：\n\n循环变量 `i` 在 goroutine 中被共享，可能导致竞态条件。建议改为：\n```go\nfor i := 0; i < len(users); i++ {\n    u := users[i]\n    go process(u)\n}\n```",
	},
	{
		Name:      "doc_search",
		User:      "帮我查下项目文档里关于部署流程的说明",
		ToolCalls: []MockToolCall{{Name: "doc_search", Input: `{"query":"部署流程"}`, Result: "找到3篇相关文档：部署手册v2.1, CI/CD配置说明, 生产环境checklist"}},
		Reply:     "找到以下相关文档：\n1. 部署手册 v2.1 - 完整的部署步骤\n2. CI/CD 配置说明 - 自动化流水线配置\n3. 生产环境 Checklist - 上线前检查清单",
	},
	{
		Name:      "approval_status",
		User:      "我上周提交的采购申请审批到哪了？",
		ToolCalls: []MockToolCall{{Name: "feishu_approval_get", Input: `{"type":"purchase","status":"pending"}`, Result: "采购申请#2026-0322: 部门经理已审批, 等待财务审核"}},
		Reply:     "您的采购申请 #2026-0322 当前状态：\n• 部门经理：已审批 ✓\n• 财务审核：待审批（当前节点）\n• 预计完成：1-2个工作日",
	},
}

var mockUsers = []struct {
	ID   string
	Name string
}{
	{"ou_zhangsan", "张三"},
	{"ou_lisi", "李四"},
	{"ou_wangwu", "王五"},
	{"ou_zhaoliu", "赵六"},
	{"ou_qianqi", "钱七"},
}

var mockChannels = []struct {
	KeyPrefix string
	IsGroup   bool
}{
	{"feishu:dm", false},
	{"feishu:grp:chat_dev", true},
	{"feishu:grp:chat_ops", true},
}

var mockModels = []string{
	"claude-sonnet-4-20250514",
	"gpt-4o",
	"deepseek-v3",
}
