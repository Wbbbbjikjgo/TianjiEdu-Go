package constants

// Redis key 前缀常量（对齐Java项目各模块RedisConstants）

// 用户模块
const (
	UserVerifyCodeKey = "sms:user:code:phone:" // 用户验证码key前缀
)

// 课程模块
const (
	CategoryThirdNumberKey    = "CATEGORY:THIRD_NUMBER"                  // 一级二级分类拥有的三级分类数量
	CourseSubjectAnswerProcess = "COURSE:SUBJECT:ANSWER_PROCESS_#{id}"  // 考试答题进度
	CourseNumCategoryKey      = "COURSE:COURSE_NUM_CATEGORY"            // 课程分类统计
	CategoryIdWithCourseKey   = "COURSE:CATEGORY_ID_WITH_COURSE"       // 有课程的分类ID列表
)

// 评论/点赞模块
const (
	LikesBizKeyPrefix   = "likes:set:biz:"   // 点赞业务key前缀
	LikesTimesKeyPrefix = "likes:times:type:" // 点赞次数key前缀
)

// 学习模块
const (
	SignRecordKeyPrefix    = "sign:uid:"  // 签到记录key前缀：sign:uid:{uid}:{yyyyMM}
	PointsBoardKeyPrefix   = "boards:"    // 积分排行榜key前缀：boards:{yyyyMM}
)

// 数据看板模块
const (
	DataBoardKey = "DATA:BORAD:"  // 数据看板key
	DataTop10Key = "DATA:TOP10:"  // TOP10数据key
	DataTodayKey = "DATA:TODAY:"  // 今日数据key
)

// 促销模块
const (
	CouponCacheKeyPrefix      = "prs:coupon:"       // 优惠券缓存key
	UserCouponCacheKeyPrefix  = "prs:user:coupon:"  // 用户优惠券缓存key
)

// 通用模块
const (
	LoginTokenKey = "token:login:"  // 登录token key前缀
)
