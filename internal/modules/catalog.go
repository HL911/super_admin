package modules

// Module 表示需求文档里的一个业务模块及其接口边界。
type Module struct {
	// Key 表示模块的稳定标识。
	Key string `json:"key"`
	// Name 表示模块展示名称。
	Name string `json:"name"`
	// Goal 表示模块要解决的业务目标。
	Goal string `json:"goal"`
	// BasePath 表示模块对应的 API 根路径。
	BasePath string `json:"basePath"`
	// Features 表示模块承载的核心功能列表。
	Features []string `json:"features"`
}

// Catalog 返回运营后台的模块清单，用于平台能力与前端导航装配。
func Catalog() []Module {
	return []Module{
		{
			Key:      "auth",
			Name:     "Login & Session",
			Goal:     "Provide a unified login entry and session lifecycle for operators.",
			BasePath: "/api/v1/auth",
			Features: []string{"password login", "password reset code", "password reset", "current user", "logout", "role detection", "module permission loading", "step-up verification"},
		},
		{
			Key:      "overview",
			Name:     "Overview",
			Goal:     "Expose system health, dashboard metrics, and operator quick actions.",
			BasePath: "/api/v1/overview",
			Features: []string{"system health", "dashboard", "recent events", "pending tasks", "module shortcuts"},
		},
		{
			Key:      "iam",
			Name:     "IAM",
			Goal:     "Manage users, roles, policies, approvals, and emergency elevation.",
			BasePath: "/api/v1/iam",
			Features: []string{"roles", "users", "user-role binding", "action policies", "approval requests", "approval decision", "break glass"},
		},
		{
			Key:      "tickets",
			Name:     "Customer Support Tickets",
			Goal:     "Support the end-to-end lifecycle of operator tickets.",
			BasePath: "/api/v1/tickets",
			Features: []string{"ticket creation", "ticket list", "ticket detail", "status transition", "timeline", "filter by priority, status, user"},
		},
		{
			Key:      "risk",
			Name:     "Risk Control",
			Goal:     "Govern risk cases, rules, actions, alerts, and approval flows.",
			BasePath: "/api/v1/risk",
			Features: []string{"risk cases", "risk actions", "risk rules", "rule versions", "shadow report", "alerts", "action approval"},
		},
		{
			Key:      "fleet",
			Name:     "Fleet Management",
			Goal:     "Manage nodes, commands, and fleet-wide operational tasks.",
			BasePath: "/api/v1/fleet",
			Features: []string{"node list", "node status", "command dispatch", "command status", "batch actions", "reconciliation tasks", "high-risk node control"},
		},
		{
			Key:      "lobster",
			Name:     "Lobster Operations",
			Goal:     "Support user, key, binding, settlement, and financial operations.",
			BasePath: "/api/v1/lobster",
			Features: []string{"user profile", "key applications", "node-key binding", "user-node binding", "binding approval", "withdrawal review", "manual adjustment", "notification replay", "orders", "settlement events", "settlement items"},
		},
		{
			Key:      "observability",
			Name:     "Observability",
			Goal:     "Provide runtime and business-event visibility across subsystems.",
			BasePath: "/api/v1/observability",
			Features: []string{"subsystems", "health snapshots", "business event stream", "database catalog", "runtime status"},
		},
		{
			Key:      "audit",
			Name:     "Audit",
			Goal:     "Capture and query critical operator actions for compliance and traceability.",
			BasePath: "/api/v1/audit",
			Features: []string{"audit events", "operation trace", "audit export", "search by trace id", "search by actor", "search by event type"},
		},
		{
			Key:      "resilience",
			Name:     "Resilience Governance",
			Goal:     "Guard high-risk operations and concurrent writes with locking and conflict control.",
			BasePath: "/api/v1/resilience",
			Features: []string{"resource locks", "conflict events", "lock release", "concurrency control", "critical operation protection"},
		},
		{
			Key:      "privacy",
			Name:     "Privacy Governance",
			Goal:     "Govern erasure workflows, subject keys, and masking policies.",
			BasePath: "/api/v1/privacy",
			Features: []string{"erasure requests", "subject keys", "masking policy", "privacy config"},
		},
		{
			Key:      "i18n",
			Name:     "Internationalization",
			Goal:     "Manage locales, messages, enum translation, and error-code mapping.",
			BasePath: "/api/v1/i18n",
			Features: []string{"locale management", "messages", "enum translations", "error mapping", "coverage report"},
		},
		{
			Key:      "platform",
			Name:     "Platform Capabilities",
			Goal:     "Provide foundational backend capabilities used by every business module.",
			BasePath: "/api/v1/platform",
			Features: []string{"restful api", "idempotency", "optimistic lock", "error model", "trace/request id", "permission checks", "static hosting"},
		},
	}
}
