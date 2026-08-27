package model

// Session 会话信息
type Session struct {
	ID             string `json:"id" bson:"_id,omitempty"`
	ConversationId string `json:"conversationId" bson:"conversationId"`
	UserID         int64  `json:"userId" bson:"userId"`
	Title          string `json:"title" bson:"title"`
	CreateTime     int64  `json:"createTime" bson:"createTime"`
	UpdateTime     int64  `json:"updateTime" bson:"updateTime"`
}

// SessionListResponse 会话列表响应
type SessionListResponse struct {
	Sessions []Session `json:"sessions"`
	Total    int       `json:"total"`
}

// HotQuestion 热门问题
type HotQuestion struct {
	ID       int64  `json:"id"`
	Question string `json:"question"`
	Category string `json:"category"`
	Sort     int    `json:"sort"`
}

// DefaultHotQuestions 默认热门问题
var DefaultHotQuestions = []HotQuestion{
	{ID: 1, Question: "有什么适合初学者的课程推荐吗？", Category: "推荐", Sort: 1},
	{ID: 2, Question: "最新的Java课程有哪些？", Category: "课程", Sort: 2},
	{ID: 3, Question: "如何学习Go语言？", Category: "学习", Sort: 3},
	{ID: 4, Question: "有没有免费课程？", Category: "免费", Sort: 4},
	{ID: 5, Question: "前端开发需要学哪些课程？", Category: "前端", Sort: 5},
	{ID: 6, Question: "数据库课程推荐", Category: "数据库", Sort: 6},
}
