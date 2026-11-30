package logic

import (
	"context"

	"tjxt/app/learning/rpc/internal/model"
	"tjxt/app/learning/rpc/internal/svc"
	pbCourse "tjxt/rpc/course"
	pb "tjxt/rpc/learning"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type LearningServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedLearningServiceServer
}

func NewLearningServiceServer(svcCtx *svc.ServiceContext) *LearningServiceServer {
	return &LearningServiceServer{
		svcCtx: svcCtx,
	}
}

// CountLearningLessonByCourse 统计课程学习人数
func (l *LearningServiceServer) CountLearningLessonByCourse(ctx context.Context, in *pb.CourseIdReq) (*pb.CountResp, error) {
	var count int64
	if err := l.svcCtx.DB.Model(&model.LearningLesson{}).
		Where("course_id = ?", in.CourseId).
		Distinct("user_id").
		Count(&count).Error; err != nil {
		return nil, status.Error(codes.Internal, "统计学习人数失败: "+err.Error())
	}
	return &pb.CountResp{Count: int32(count)}, nil
}

// IsLessonValid 检查课时是否有效（返回对应的课程学习记录ID）
func (l *LearningServiceServer) IsLessonValid(ctx context.Context, in *pb.CourseIdReq) (*pb.ValidResp, error) {
	var lesson model.LearningLesson
	err := l.svcCtx.DB.Where("course_id = ?", in.CourseId).
		Order("learned_sections DESC").
		First(&lesson).Error
	if err != nil {
		return &pb.ValidResp{LessonId: 0}, nil
	}
	return &pb.ValidResp{LessonId: lesson.ID}, nil
}

// QueryLearningRecordByCourse 查询课程学习记录
func (l *LearningServiceServer) QueryLearningRecordByCourse(ctx context.Context, in *pb.CourseIdReq) (*pb.LearningLessonResp, error) {
	var lesson model.LearningLesson
	err := l.svcCtx.DB.Where("course_id = ?", in.CourseId).
		Order("learned_sections DESC").
		First(&lesson).Error
	if err != nil {
		return &pb.LearningLessonResp{CourseId: in.CourseId}, nil
	}

	total := l.totalSections(ctx, in.CourseId)
	progress := int32(0)
	if total > 0 {
		progress = int32(lesson.LearnedSections) * 100 / total
	}

	return &pb.LearningLessonResp{
		CourseId:        in.CourseId,
		LearnedSections: int32(lesson.LearnedSections),
		TotalSections:   total,
		Progress:        progress,
	}, nil
}

// totalSections 查询课程总节数：优先调用 Course RPC，未配置时降级查库
func (l *LearningServiceServer) totalSections(ctx context.Context, courseId int64) int32 {
	if l.svcCtx.CourseRpc != nil {
		resp, err := l.svcCtx.CourseRpc.BaseInfo(ctx, &pbCourse.CourseBaseReq{Id: courseId})
		if err == nil {
			return resp.Sections
		}
	}

	type row struct {
		SectionNum int32 `gorm:"column:section_num"`
	}
	var r row
	l.svcCtx.DB.Table("tj_course.course").Select("section_num").Where("id = ?", courseId).Scan(&r)
	return r.SectionNum
}
