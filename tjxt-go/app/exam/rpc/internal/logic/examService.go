package logic

import (
	"context"

	"tjxt/app/exam/rpc/internal/model"
	"tjxt/app/exam/rpc/internal/svc"
	pb "tjxt/rpc/exam"
	pbUser "tjxt/rpc/user"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ExamServiceServer struct {
	svcCtx *svc.ServiceContext
	pb.UnimplementedExamServiceServer
}

func NewExamServiceServer(svcCtx *svc.ServiceContext) *ExamServiceServer {
	return &ExamServiceServer{
		svcCtx: svcCtx,
	}
}

// SaveQuestionBizInfoBatch 批量保存题目业务信息
func (l *ExamServiceServer) SaveQuestionBizInfoBatch(ctx context.Context, in *pb.QuestionBizBatchReq) (*pb.Empty, error) {
	for _, item := range in.Items {
		biz := model.QuestionBiz{
			BizID:      item.BizId,
			QuestionID: item.QuestionId,
		}
		if err := l.svcCtx.DB.Create(&biz).Error; err != nil {
			return nil, status.Error(codes.Internal, "保存题目业务信息失败: "+err.Error())
		}
	}
	return &pb.Empty{}, nil
}

// QueryQuestionIdsByBizIds 根据业务ID查询题目ID
func (l *ExamServiceServer) QueryQuestionIdsByBizIds(ctx context.Context, in *pb.BizIdsReq) (*pb.QuestionBizListResp, error) {
	var rows []model.QuestionBiz
	if err := l.svcCtx.DB.Where("biz_id IN ?", in.Ids).Find(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询题目关联失败: "+err.Error())
	}

	resp := &pb.QuestionBizListResp{Items: make([]*pb.QuestionBizResp, 0, len(rows))}
	for _, r := range rows {
		resp.Items = append(resp.Items, &pb.QuestionBizResp{
			BizId:      r.BizID,
			QuestionId: r.QuestionID,
		})
	}
	return resp, nil
}

// QueryQuestionScoresByBizIds 根据业务ID查询题目分数
func (l *ExamServiceServer) QueryQuestionScoresByBizIds(ctx context.Context, in *pb.BizIdsReq) (*pb.ScoreMapResp, error) {
	type row struct {
		BizID int64 `gorm:"column:biz_id"`
		Score int32 `gorm:"column:score"`
	}

	var rows []row
	if err := l.svcCtx.DB.Table("question_biz qb").
		Select("qb.biz_id AS biz_id, COALESCE(SUM(q.score), 0) AS score").
		Joins("JOIN question q ON q.id = qb.question_id").
		Where("qb.biz_id IN ?", in.Ids).
		Group("qb.biz_id").
		Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, "统计题目分数失败: "+err.Error())
	}

	resp := &pb.ScoreMapResp{Scores: make(map[int64]int32, len(rows))}
	for _, r := range rows {
		resp.Scores[r.BizID] = r.Score
	}
	return resp, nil
}

// QueryQuestionByIds 根据ID查询题目列表
func (l *ExamServiceServer) QueryQuestionByIds(ctx context.Context, in *pb.QuestionIdsReq) (*pb.QuestionListResp, error) {
	type row struct {
		ID      int64  `gorm:"column:id"`
		Name    string `gorm:"column:name"`
		Score   int32  `gorm:"column:score"`
		Type    int32  `gorm:"column:type"`
		Answer  string `gorm:"column:answer"`
		Creater int64  `gorm:"column:creater"`
	}

	var rows []row
	if err := l.svcCtx.DB.Table("question q").
		Select("q.id, q.name, q.score, q.type, COALESCE(qd.answer, '') AS answer, q.creater").
		Joins("LEFT JOIN question_detail qd ON qd.id = q.id").
		Where("q.id IN ?", in.Ids).
		Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询题目失败: "+err.Error())
	}

	// 出题人姓名（User RPC）
	createrIds := make([]int64, 0, len(rows))
	for _, r := range rows {
		if r.Creater > 0 {
			createrIds = append(createrIds, r.Creater)
		}
	}
	nameMap := make(map[int64]string)
	if l.svcCtx.UserRpc != nil && len(createrIds) > 0 {
		if resp, err := l.svcCtx.UserRpc.QueryUserByIds(ctx, &pbUser.UserIdsReq{Ids: createrIds}); err == nil {
			for _, u := range resp.Users {
				nameMap[u.Id] = u.Username
			}
		}
	}

	resp := &pb.QuestionListResp{Items: make([]*pb.QuestionResp, 0, len(rows))}
	for _, r := range rows {
		resp.Items = append(resp.Items, &pb.QuestionResp{
			Id:          r.ID,
			Name:        r.Name,
			Score:       r.Score,
			Type:        r.Type,
			Answer:      r.Answer,
			Creater:     r.Creater,
			CreaterName: nameMap[r.Creater],
		})
	}
	return resp, nil
}

// CountSubjectNumOfTeacher 统计教师出题数量
func (l *ExamServiceServer) CountSubjectNumOfTeacher(ctx context.Context, in *pb.CreaterIdsReq) (*pb.CountMapResp, error) {
	type row struct {
		Creater int64 `gorm:"column:creater"`
		Num     int32 `gorm:"column:num"`
	}

	var rows []row
	l.svcCtx.DB.Model(&model.Question{}).
		Select("creater, COUNT(*) AS num").
		Where("creater IN ?", in.Ids).
		Group("creater").
		Scan(&rows)

	resp := &pb.CountMapResp{Counts: make(map[int64]int32, len(rows))}
	for _, r := range rows {
		resp.Counts[r.Creater] = r.Num
	}
	return resp, nil
}

// QueryQuestionScores 查询题目分数
func (l *ExamServiceServer) QueryQuestionScores(ctx context.Context, in *pb.QuestionIdsReq) (*pb.ScoreMapResp, error) {
	var questions []model.Question
	if err := l.svcCtx.DB.Where("id IN ?", in.Ids).Find(&questions).Error; err != nil {
		return nil, status.Error(codes.Internal, "查询题目分数失败: "+err.Error())
	}

	resp := &pb.ScoreMapResp{Scores: make(map[int64]int32, len(questions))}
	for _, q := range questions {
		resp.Scores[q.ID] = int32(q.Score)
	}
	return resp, nil
}
