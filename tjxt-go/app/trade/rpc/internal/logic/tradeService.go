package logic

import (
	"context"

	"tjxt/app/trade/rpc/internal/model"
	"tjxt/app/trade/rpc/internal/svc"
	pbCourse "tjxt/rpc/course"
	pbPromotion "tjxt/rpc/promotion"
	pb "tjxt/rpc/trade"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TradeServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedTradeServiceServer
}

func NewTradeServiceServer(svcCtx *svc.ServiceContext) *TradeServiceServer {
	return &TradeServiceServer{
		svcCtx: svcCtx,
	}
}

// CountEnrollNumOfCourse 统计课程报名人数
func (l *TradeServiceServer) CountEnrollNumOfCourse(ctx context.Context, in *pb.CourseIdsReq) (*pb.EnrollNumMapResp, error) {
	type row struct {
		CourseID int64 `gorm:"column:course_id"`
		Num      int32 `gorm:"column:num"`
	}

	var rows []row
	l.svcCtx.DB.Table("order_detail od").
		Select("od.course_id AS course_id, COUNT(*) AS num").
		Joins("JOIN `order` o ON o.id = od.order_id AND o.deleted = 0").
		Where("o.status IN (2, 4, 5) AND od.course_id IN ?", in.CourseIds).
		Group("od.course_id").
		Scan(&rows)

	resp := &pb.EnrollNumMapResp{EnrollMap: make(map[int64]int32, len(rows))}
	for _, r := range rows {
		resp.EnrollMap[r.CourseID] = r.Num
	}
	return resp, nil
}

// CountEnrollCourseOfStudent 统计学生报名课程数
func (l *TradeServiceServer) CountEnrollCourseOfStudent(ctx context.Context, in *pb.StudentIdsReq) (*pb.EnrollCourseMapResp, error) {
	type row struct {
		UserID int64 `gorm:"column:user_id"`
		Num    int32 `gorm:"column:num"`
	}

	var rows []row
	l.svcCtx.DB.Table("order_detail od").
		Select("o.user_id AS user_id, COUNT(DISTINCT od.course_id) AS num").
		Joins("JOIN `order` o ON o.id = od.order_id AND o.deleted = 0").
		Where("o.status IN (2, 4, 5) AND o.user_id IN ?", in.StudentIds).
		Group("o.user_id").
		Scan(&rows)

	resp := &pb.EnrollCourseMapResp{CourseMap: make(map[int64]int32, len(rows))}
	for _, r := range rows {
		resp.CourseMap[r.UserID] = r.Num
	}
	return resp, nil
}

// CheckMyLesson 检查课程是否已被购买（当前请求仅携带课程ID）
func (l *TradeServiceServer) CheckMyLesson(ctx context.Context, in *pb.CourseIdReq) (*pb.BoolResp, error) {
	var count int64
	l.svcCtx.DB.Table("order_detail od").
		Joins("JOIN `order` o ON o.id = od.order_id AND o.deleted = 0").
		Where("od.course_id = ? AND o.status IN (2, 4, 5)", in.Id).
		Count(&count)

	return &pb.BoolResp{Value: count > 0}, nil
}

// GetPurchaseInfoOfCourse 获取课程购买信息
func (l *TradeServiceServer) GetPurchaseInfoOfCourse(ctx context.Context, in *pb.CourseIdReq) (*pb.PurchaseInfoResp, error) {
	var count int64
	if err := l.svcCtx.DB.Table("order_detail od").
		Joins("JOIN `order` o ON o.id = od.order_id AND o.deleted = 0").
		Where("od.course_id = ? AND o.status IN (2, 4, 5)", in.Id).
		Count(&count).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询购买信息失败: "+err.Error())
	}

	return &pb.PurchaseInfoResp{
		CourseId:    in.Id,
		TotalBought: int32(count),
		HasBought:   count > 0,
	}, nil
}

// PrePlaceOrder 预下单
func (l *TradeServiceServer) PrePlaceOrder(ctx context.Context, in *pb.CourseIdsReq) (*pb.OrderConfirmResp, error) {
	courses := l.loadCourses(ctx, in.CourseIds)

	resp := &pb.OrderConfirmResp{Courses: make([]*pb.OrderCourseInfo, 0, len(courses))}
	total := int32(0)
	for _, c := range courses {
		total += c.Price
		resp.Courses = append(resp.Courses, &pb.OrderCourseInfo{
			CourseId: c.ID,
			Name:     c.Name,
			Price:    c.Price,
			CoverUrl: c.CoverUrl,
		})
	}
	discount := l.calcDiscount(ctx, courses)
	actual := total - discount
	if actual < 0 {
		actual = 0
	}
	resp.TotalPrice = total
	resp.DiscountPrice = discount
	resp.ActualPrice = actual
	return resp, nil
}

// calcDiscount 通过 Promotion RPC 计算最优优惠（对齐 Java 交易调用优惠服务）
func (l *TradeServiceServer) calcDiscount(ctx context.Context, courses []courseInfo) int32 {
	if l.svcCtx.PromotionRpc == nil || len(courses) == 0 {
		return 0
	}
	items := make([]*pbPromotion.OrderCourseItem, 0, len(courses))
	for _, c := range courses {
		items = append(items, &pbPromotion.OrderCourseItem{CourseId: c.ID, Price: c.Price})
	}
	resp, err := l.svcCtx.PromotionRpc.FindDiscountSolution(ctx, &pbPromotion.OrderCoursesReq{Courses: items})
	if err != nil {
		return 0
	}
	var max int32
	for _, d := range resp.Items {
		if d.DiscountAmount > max {
			max = d.DiscountAmount
		}
	}
	return max
}

// AddCourse2Cart 添加课程到购物车
func (l *TradeServiceServer) AddCourse2Cart(ctx context.Context, in *pb.CartAddReq) (*pb.Empty, error) {
	var count int64
	if err := l.svcCtx.DB.Model(&model.Cart{}).
		Where("user_id = ? AND course_id = ?", in.UserId, in.CourseId).
		Count(&count).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询购物车失败: "+err.Error())
	}
	if count > 0 {
		return &pb.Empty{}, nil
	}

	courses := l.loadCourses(ctx, []int64{in.CourseId})
	if len(courses) == 0 {
		return nil, status.Error(codes.NotFound, "课程不存在")
	}
	c := courses[0]

	cart := model.Cart{
		UserID:     in.UserId,
		CourseID:   in.CourseId,
		CourseName: c.Name,
		Price:      int(c.Price),
		CoverUrl:   c.CoverUrl,
	}
	if err := l.svcCtx.DB.Create(&cart).Error; err != nil {
		return nil, status.Error(codes.Internal, "加入购物车失败: "+err.Error())
	}
	return &pb.Empty{}, nil
}

// ===== 辅助方法 =====

type courseInfo struct {
	ID       int64
	Name     string
	Price    int32
	CoverUrl string
}

// loadCourses 获取课程信息：优先调用 Course RPC，未配置时降级查库
func (l *TradeServiceServer) loadCourses(ctx context.Context, ids []int64) []courseInfo {
	if len(ids) == 0 {
		return nil
	}

	if l.svcCtx.CourseRpc != nil {
		resp, err := l.svcCtx.CourseRpc.GetSimpleInfoList(ctx, &pbCourse.CourseIdsReq{Ids: ids})
		if err == nil {
			result := make([]courseInfo, 0, len(resp.Items))
			for _, c := range resp.Items {
				result = append(result, courseInfo{
					ID:       c.Id,
					Name:     c.Name,
					Price:    c.Price,
					CoverUrl: c.CoverUrl,
				})
			}
			return result
		}
	}

	type courseRow struct {
		ID       int64  `gorm:"column:id"`
		Name     string `gorm:"column:name"`
		Price    int    `gorm:"column:price"`
		CoverUrl string `gorm:"column:cover_url"`
	}
	var rows []courseRow
	l.svcCtx.DB.Table("tj_course.course").
		Select("id, name, price, cover_url").
		Where("id IN ? AND deleted = 0", ids).
		Find(&rows)

	result := make([]courseInfo, 0, len(rows))
	for _, c := range rows {
		result = append(result, courseInfo{
			ID:       c.ID,
			Name:     c.Name,
			Price:    int32(c.Price),
			CoverUrl: c.CoverUrl,
		})
	}
	return result
}
