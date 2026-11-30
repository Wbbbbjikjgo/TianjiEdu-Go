package logic

import (
	"context"

	"tjxt/app/course/rpc/internal/model"
	"tjxt/app/course/rpc/internal/svc"
	pb "tjxt/rpc/course"
	pbExam "tjxt/rpc/exam"
	pbLearning "tjxt/rpc/learning"
	pbTrade "tjxt/rpc/trade"
	pbUser "tjxt/rpc/user"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CourseServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedCourseServiceServer
}

func NewCourseServiceServer(svcCtx *svc.ServiceContext) *CourseServiceServer {
	return &CourseServiceServer{
		svcCtx: svcCtx,
	}
}

// InfoByTeacherIds 根据教师ID查询课程数量和课时数量
func (l *CourseServiceServer) InfoByTeacherIds(ctx context.Context, in *pb.TeacherIdsReq) (*pb.SubNumAndCourseNumListResp, error) {
	type row struct {
		TeacherID int64 `gorm:"column:teacher_id"`
		CourseNum int32 `gorm:"column:course_num"`
		SubNum    int32 `gorm:"column:sub_num"`
	}

	var rows []row
	l.svcCtx.DB.Table("course_teacher ct").
		Select("ct.teacher_id AS teacher_id, COUNT(DISTINCT ct.course_id) AS course_num, COALESCE(SUM(c.section_num), 0) AS sub_num").
		Joins("JOIN course c ON c.id = ct.course_id AND c.deleted = 0").
		Where("ct.deleted = 0 AND ct.teacher_id IN ?", in.TeacherIds).
		Group("ct.teacher_id").
		Scan(&rows)

	resp := &pb.SubNumAndCourseNumListResp{Items: make([]*pb.SubNumAndCourseNumResp, 0, len(rows))}
	for _, r := range rows {
		resp.Items = append(resp.Items, &pb.SubNumAndCourseNumResp{
			TeacherId: r.TeacherID,
			CourseNum: r.CourseNum,
			SubNum:    r.SubNum,
		})
	}
	return resp, nil
}

// SectionInfo 查询课时信息
func (l *CourseServiceServer) SectionInfo(ctx context.Context, in *pb.SectionIdReq) (*pb.SectionInfoResp, error) {
	var c model.Catalogue
	if err := l.svcCtx.DB.Where("id = ? AND deleted = 0", in.Id).First(&c).Error; err != nil {
		return nil, status.Error(codes.NotFound, "课时不存在")
	}
	var mediaId int64
	if c.MediaID != nil {
		mediaId = *c.MediaID
	}
	return &pb.SectionInfoResp{
		Id:           c.ID,
		Name:         c.Name,
		Type:         int32(c.Type),
		Duration:     int32(c.MediaDuration),
		CourseId:     c.CourseID,
		MediaId:      mediaId,
		Trailer:      c.Trailer == 1,
		FreeDuration: 300,
	}, nil
}

// MediaUserInfo 查询媒体引用数量
func (l *CourseServiceServer) MediaUserInfo(ctx context.Context, in *pb.MediaIdsReq) (*pb.MediaQuoteListResp, error) {
	type row struct {
		MediaID  int64 `gorm:"column:media_id"`
		QuoteNum int32 `gorm:"column:quote_num"`
	}

	var rows []row
	l.svcCtx.DB.Table("course_catalogue").
		Select("media_id, COUNT(*) AS quote_num").
		Where("deleted = 0 AND media_id IN ?", in.MediaIds).
		Group("media_id").
		Scan(&rows)

	resp := &pb.MediaQuoteListResp{Items: make([]*pb.MediaQuoteResp, 0, len(rows))}
	for _, r := range rows {
		resp.Items = append(resp.Items, &pb.MediaQuoteResp{
			MediaId:  r.MediaID,
			QuoteNum: r.QuoteNum,
		})
	}
	return resp, nil
}

// GetSearchInfo 获取课程搜索信息
func (l *CourseServiceServer) GetSearchInfo(ctx context.Context, in *pb.CourseIdReq) (*pb.CourseSearchResp, error) {
	var c model.Course
	if err := l.svcCtx.DB.Where("id = ? AND deleted = 0", in.Id).First(&c).Error; err != nil {
		return nil, status.Error(codes.NotFound, "课程不存在")
	}

	teacher := l.firstTeachers([]int64{c.ID})[c.ID]

	return &pb.CourseSearchResp{
		Id:            c.ID,
		Name:          c.Name,
		CategoryIdLv1: c.FirstCateId,
		CategoryIdLv2: c.SecondCateId,
		CategoryIdLv3: c.ThirdCateId,
		Free:          c.Free == 1,
		Type:          int32(c.CourseType),
		Sold:          l.soldCount(ctx, c.ID),
		Price:         int32(c.Price),
		Score:         int32(c.Score),
		Teacher:       teacher,
		Sections:      int32(c.SectionNum),
		CoverUrl:      c.CoverUrl,
	}, nil
}

// GetSimpleInfoList 批量获取课程简要信息
func (l *CourseServiceServer) GetSimpleInfoList(ctx context.Context, in *pb.CourseIdsReq) (*pb.CourseSimpleInfoListResp, error) {
	var courses []model.Course
	if err := l.svcCtx.DB.Where("id IN ? AND deleted = 0", in.Ids).Find(&courses).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询课程失败: "+err.Error())
	}

	teachers := l.firstTeachers(in.Ids)

	resp := &pb.CourseSimpleInfoListResp{Items: make([]*pb.CourseSimpleInfoResp, 0, len(courses))}
	for _, c := range courses {
		resp.Items = append(resp.Items, &pb.CourseSimpleInfoResp{
			Id:        c.ID,
			Name:      c.Name,
			CoverUrl:  c.CoverUrl,
			Price:     int32(c.Price),
			TeacherId: teachers[c.ID],
		})
	}
	return resp, nil
}

// GetCourseInfoById 获取课程完整信息
func (l *CourseServiceServer) GetCourseInfoById(ctx context.Context, in *pb.CourseFullReq) (*pb.CourseFullInfoResp, error) {
	var c model.Course
	if err := l.svcCtx.DB.Where("id = ? AND deleted = 0", in.Id).First(&c).Error; err != nil {
		return nil, status.Error(codes.NotFound, "课程不存在")
	}

	teacher := l.firstTeachers([]int64{c.ID})[c.ID]

	resp := &pb.CourseFullInfoResp{
		Id:          c.ID,
		Name:        c.Name,
		Type:        int32(c.CourseType),
		Price:       int32(c.Price),
		CoverUrl:    c.CoverUrl,
		Intro:       l.courseIntro(c.ID),
		TeacherId:   teacher,
		TeacherName: l.teacherName(ctx, teacher),
		Sold:        l.soldCount(ctx, c.ID),
		Sections:    int32(c.SectionNum),
		LearnNum:    l.learnNum(ctx, c.ID),
	}

	if in.WithTeachers {
		resp.Teachers = l.teacherInfos(ctx, c.ID)
	}
	if in.WithCatalogue {
		resp.Catalogues = l.catalogueNodes(ctx, c.ID)
	}
	return resp, nil
}

// teacherInfos 查询课程教师信息（优先调用 User RPC）
func (l *CourseServiceServer) teacherInfos(ctx context.Context, courseId int64) []*pb.CourseTeacherInfo {
	type ctRow struct {
		TeacherID int64 `gorm:"column:teacher_id"`
	}
	var cts []ctRow
	l.svcCtx.DB.Table("course_teacher").
		Select("teacher_id").
		Where("course_id = ? AND deleted = 0", courseId).
		Order("c_index ASC").
		Find(&cts)
	if len(cts) == 0 {
		return nil
	}

	ids := make([]int64, 0, len(cts))
	for _, ct := range cts {
		ids = append(ids, ct.TeacherID)
	}

	result := make([]*pb.CourseTeacherInfo, 0, len(ids))
	if l.svcCtx.UserRpc != nil {
		if resp, err := l.svcCtx.UserRpc.QueryTeachersByIds(ctx, &pbUser.UserIdsReq{Ids: ids}); err == nil {
			for _, t := range resp.Teachers {
				result = append(result, &pb.CourseTeacherInfo{
					Id: t.Id, Name: t.Name, Icon: t.Icon, Intro: t.Intro, Job: t.Job, UserId: t.UserId,
				})
			}
			return result
		}
	}

	for _, id := range ids {
		result = append(result, &pb.CourseTeacherInfo{Id: id, UserId: id})
	}
	return result
}

// catalogueNodes 查询课程目录，并通过 Exam RPC 填充题目总分
func (l *CourseServiceServer) catalogueNodes(ctx context.Context, courseId int64) []*pb.CatalogueNode {
	var catalogues []model.Catalogue
	l.svcCtx.DB.Where("course_id = ? AND deleted = 0", courseId).Order("c_index ASC").Find(&catalogues)
	if len(catalogues) == 0 {
		return nil
	}

	ids := make([]int64, 0, len(catalogues))
	for _, c := range catalogues {
		ids = append(ids, c.ID)
	}

	scoreMap := make(map[int64]int32)
	if l.svcCtx.ExamRpc != nil {
		if resp, err := l.svcCtx.ExamRpc.QueryQuestionScoresByBizIds(ctx, &pbExam.BizIdsReq{Ids: ids}); err == nil {
			scoreMap = resp.Scores
		}
	}

	result := make([]*pb.CatalogueNode, 0, len(catalogues))
	for _, c := range catalogues {
		result = append(result, &pb.CatalogueNode{
			Id:                c.ID,
			Name:              c.Name,
			Type:              int32(c.Type),
			ParentCatalogueId: c.ParentCatalogueID,
			CourseId:          c.CourseID,
			MediaDuration:     int32(c.MediaDuration),
			Score:             scoreMap[c.ID],
		})
	}
	return result
}

// BaseInfo 获取课程基本信息
func (l *CourseServiceServer) BaseInfo(ctx context.Context, in *pb.CourseBaseReq) (*pb.CourseBaseInfoResp, error) {
	var c model.Course
	if err := l.svcCtx.DB.Where("id = ? AND deleted = 0", in.Id).First(&c).Error; err != nil {
		return nil, status.Error(codes.NotFound, "课程不存在")
	}

	return &pb.CourseBaseInfoResp{
		Id:       c.ID,
		Name:     c.Name,
		Type:     int32(c.CourseType),
		Price:    int32(c.Price),
		CoverUrl: c.CoverUrl,
		Intro:    l.courseIntro(c.ID),
		Sold:     l.soldCount(ctx, c.ID),
		Sections: int32(c.SectionNum),
		LearnNum: l.learnNum(ctx, c.ID),
	}, nil
}

// QuerySubjectByIds 批量查询题目
func (l *CourseServiceServer) QuerySubjectByIds(ctx context.Context, in *pb.SubjectIdsReq) (*pb.SubjectListResp, error) {
	var subjects []model.Subject
	if err := l.svcCtx.DB.Where("id IN ? AND deleted = 0", in.Ids).Find(&subjects).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询题目失败: "+err.Error())
	}

	resp := &pb.SubjectListResp{Items: make([]*pb.SubjectResp, 0, len(subjects))}
	for _, s := range subjects {
		resp.Items = append(resp.Items, &pb.SubjectResp{Id: s.ID, Name: s.Name})
	}
	return resp, nil
}

// BatchQueryCatalogue 批量查询目录
func (l *CourseServiceServer) BatchQueryCatalogue(ctx context.Context, in *pb.CatalogueIdsReq) (*pb.CatalogueListResp, error) {
	var catalogues []model.Catalogue
	if err := l.svcCtx.DB.Where("id IN ? AND deleted = 0", in.Ids).Find(&catalogues).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询目录失败: "+err.Error())
	}

	resp := &pb.CatalogueListResp{Items: make([]*pb.CatalogueResp, 0, len(catalogues))}
	for _, c := range catalogues {
		resp.Items = append(resp.Items, &pb.CatalogueResp{
			Id:       c.ID,
			Name:     c.Name,
			Sort:     int32(c.CIndex),
			ParentId: c.ParentCatalogueID,
			CourseId: c.CourseID,
		})
	}
	return resp, nil
}

// GetAllOfOneLevel 获取所有一级分类
func (l *CourseServiceServer) GetAllOfOneLevel(ctx context.Context, in *pb.Empty) (*pb.CategoryBasicListResp, error) {
	var categories []model.Category
	if err := l.svcCtx.DB.Where("deleted = 0 AND status = 1 AND level = 1").Order("priority ASC").Find(&categories).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询分类失败: "+err.Error())
	}

	resp := &pb.CategoryBasicListResp{Items: make([]*pb.CategoryBasicResp, 0, len(categories))}
	for _, c := range categories {
		resp.Items = append(resp.Items, &pb.CategoryBasicResp{
			Id:       c.ID,
			Name:     c.Name,
			ParentId: c.ParentID,
			Level:    int32(c.Level),
		})
	}
	return resp, nil
}

// ===== 辅助方法 =====

// firstTeachers 批量获取课程的首位教师ID
func (l *CourseServiceServer) firstTeachers(courseIds []int64) map[int64]int64 {
	result := make(map[int64]int64)
	if len(courseIds) == 0 {
		return result
	}

	type row struct {
		CourseID  int64 `gorm:"column:course_id"`
		TeacherID int64 `gorm:"column:teacher_id"`
	}
	var rows []row
	l.svcCtx.DB.Table("course_teacher").
		Select("course_id, MIN(teacher_id) AS teacher_id").
		Where("deleted = 0 AND course_id IN ?", courseIds).
		Group("course_id").
		Scan(&rows)

	for _, r := range rows {
		result[r.CourseID] = r.TeacherID
	}
	return result
}

// soldCount 统计课程销量（优先调用 Trade RPC，未配置时降级查库）
func (l *CourseServiceServer) soldCount(ctx context.Context, courseId int64) int32 {
	if l.svcCtx.TradeRpc != nil {
		resp, err := l.svcCtx.TradeRpc.CountEnrollNumOfCourse(ctx, &pbTrade.CourseIdsReq{
			CourseIds: []int64{courseId},
		})
		if err == nil {
			return resp.EnrollMap[courseId]
		}
	}

	var count int64
	l.svcCtx.DB.Table("tj_trade.order_detail").Where("course_id = ?", courseId).Count(&count)
	return int32(count)
}

// learnNum 查询课程学习人数（优先调用 Learning RPC）
func (l *CourseServiceServer) learnNum(ctx context.Context, courseId int64) int32 {
	if l.svcCtx.LearningRpc != nil {
		resp, err := l.svcCtx.LearningRpc.CountLearningLessonByCourse(ctx, &pbLearning.CourseIdReq{CourseId: courseId})
		if err == nil {
			return resp.Count
		}
	}
	return 0
}

// courseIntro 查询课程介绍
func (l *CourseServiceServer) courseIntro(courseId int64) string {
	var content model.CourseContent
	l.svcCtx.DB.Where("id = ? AND deleted = 0", courseId).First(&content)
	return content.CourseIntroduce
}

// teacherName 查询教师姓名（优先调用 User RPC，未配置时降级查库）
func (l *CourseServiceServer) teacherName(ctx context.Context, teacherId int64) string {
	if teacherId == 0 {
		return ""
	}

	if l.svcCtx.UserRpc != nil {
		resp, err := l.svcCtx.UserRpc.QueryTeachersByIds(ctx, &pbUser.UserIdsReq{
			Ids: []int64{teacherId},
		})
		if err == nil {
			for _, t := range resp.Teachers {
				if t.Id == teacherId {
					return t.Name
				}
			}
		}
	}

	type row struct {
		Name string `gorm:"column:name"`
	}
	var r row
	l.svcCtx.DB.Table("tj_user.user_detail").Select("name").Where("id = ?", teacherId).Scan(&r)
	return r.Name
}
