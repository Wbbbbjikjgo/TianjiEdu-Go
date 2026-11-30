package logic

import (
	"context"
	"time"

	"tjxt/app/promotion/rpc/internal/model"
	"tjxt/app/promotion/rpc/internal/svc"
	pb "tjxt/rpc/promotion"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PromotionServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedPromotionServiceServer
}

func NewPromotionServiceServer(svcCtx *svc.ServiceContext) *PromotionServiceServer {
	return &PromotionServiceServer{
		svcCtx: svcCtx,
	}
}

// FindDiscountSolution 查询可用优惠方案
func (l *PromotionServiceServer) FindDiscountSolution(ctx context.Context, in *pb.OrderCoursesReq) (*pb.DiscountListResp, error) {
	total := sumCourses(in.Courses)

	var coupons []model.Coupon
	err := l.svcCtx.DB.Where("status IN (2, 3) AND threshold_amount <= ?", total).Find(&coupons).Error
	if err != nil {
		return nil, status.Error(codes.Internal, "查询优惠券失败: "+err.Error())
	}

	resp := &pb.DiscountListResp{Items: make([]*pb.DiscountResp, 0, len(coupons))}
	for i := range coupons {
		c := &coupons[i]
		discount := calcDiscount(c, total)
		if discount <= 0 {
			continue
		}
		resp.Items = append(resp.Items, &pb.DiscountResp{
			CouponId:       c.ID,
			DiscountAmount: discount,
			Description:    c.Name,
		})
	}
	return resp, nil
}

// QueryDiscountDetailByOrder 查询订单优惠详情
func (l *PromotionServiceServer) QueryDiscountDetailByOrder(ctx context.Context, in *pb.OrderCouponReq) (*pb.DiscountResp, error) {
	var coupon model.Coupon
	if err := l.svcCtx.DB.Where("id = ?", in.CouponId).First(&coupon).Error; err != nil {
		return nil, status.Error(codes.NotFound, "优惠券不存在")
	}

	total := sumCourses(in.Courses)
	return &pb.DiscountResp{
		CouponId:       coupon.ID,
		DiscountAmount: calcDiscount(&coupon, total),
		Description:    coupon.Name,
	}, nil
}

// WriteOffCoupon 核销优惠券
func (l *PromotionServiceServer) WriteOffCoupon(ctx context.Context, in *pb.CouponIdsReq) (*pb.Empty, error) {
	now := time.Now()
	if err := l.svcCtx.DB.Model(&model.UserCoupon{}).
		Where("id IN ?", in.CouponIds).
		Updates(map[string]interface{}{"status": 2, "used_time": now}).Error; err != nil {
		return nil, status.Error(codes.Internal, "核销优惠券失败: "+err.Error())
	}
	return &pb.Empty{}, nil
}

// RefundCoupon 退还优惠券
func (l *PromotionServiceServer) RefundCoupon(ctx context.Context, in *pb.CouponIdsReq) (*pb.Empty, error) {
	if err := l.svcCtx.DB.Model(&model.UserCoupon{}).
		Where("id IN ?", in.CouponIds).
		Updates(map[string]interface{}{"status": 1, "used_time": nil}).Error; err != nil {
		return nil, status.Error(codes.Internal, "退还优惠券失败: "+err.Error())
	}
	return &pb.Empty{}, nil
}

// QueryDiscountRules 查询优惠规则
func (l *PromotionServiceServer) QueryDiscountRules(ctx context.Context, in *pb.CouponIdsReq) (*pb.RuleListResp, error) {
	if len(in.CouponIds) == 0 {
		return &pb.RuleListResp{Rules: []string{}}, nil
	}

	var coupons []model.Coupon
	if err := l.svcCtx.DB.Where("id IN ?", in.CouponIds).Find(&coupons).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询优惠规则失败: "+err.Error())
	}

	rules := make([]string, 0, len(coupons))
	for _, c := range coupons {
		rules = append(rules, c.Name)
	}
	return &pb.RuleListResp{Rules: rules}, nil
}

// ===== 辅助方法 =====

// sumCourses 汇总课程总价
func sumCourses(courses []*pb.OrderCourseItem) int32 {
	total := int32(0)
	for _, c := range courses {
		total += c.Price
	}
	return total
}

// calcDiscount 根据优惠券规则计算优惠金额
func calcDiscount(c *model.Coupon, total int32) int32 {
	if c.ThresholdAmount > 0 && int(total) < c.ThresholdAmount {
		return 0
	}

	var discount int32
	switch c.DiscountType {
	case 1: // 满减
		discount = int32(c.DiscountValue)
	case 2: // 每满减
		if c.ThresholdAmount > 0 {
			times := int32(int(total) / c.ThresholdAmount)
			discount = times * int32(c.DiscountValue)
		}
	case 3: // 折扣（discount_value 表示需支付的百分比，如 90 表示 9 折）
		if c.DiscountValue > 0 && c.DiscountValue < 100 {
			discount = total * int32(100-c.DiscountValue) / 100
		}
	case 4: // 无门槛
		discount = int32(c.DiscountValue)
	}

	if discount < 0 {
		discount = 0
	}
	if discount > total {
		discount = total
	}
	if c.MaxDiscountAmount > 0 && int(discount) > c.MaxDiscountAmount {
		discount = int32(c.MaxDiscountAmount)
	}
	return discount
}
