package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type SearchService struct {
	ESUrl      string
	ESUser     string
	ESPassword string
}

func NewSearchService(esUrl, esUser, esPassword string) *SearchService {
	return &SearchService{ESUrl: esUrl, ESUser: esUser, ESPassword: esPassword}
}

// QueryCoursesByName 根据课程名称搜索课程ID
func (s *SearchService) QueryCoursesByName() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		keyword := r.URL.Query().Get("keyword")
		if keyword == "" {
			response.OkWithData(w, r, []int64{})
			return
		}

		// ES查询
		queryBody := fmt.Sprintf(`{
			"query": {
				"multi_match": {
					"query": "%s",
					"fields": ["name", "name.keyword"]
				}
			},
			"_source": ["id"],
			"size": 100
		}`, keyword)

		req, _ := http.NewRequest("POST", s.ESUrl+"/course/_search", nil)
		req.Body = io.NopCloser(
			jsonReader(queryBody),
		)
		req.Header.Set("Content-Type", "application/json")
		if s.ESUser != "" {
			req.SetBasicAuth(s.ESUser, s.ESPassword)
		}

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			response.Fail(w, r, "ES查询失败: "+err.Error())
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		var result map[string]interface{}
		json.Unmarshal(body, &result)

		hits, ok := result["hits"].(map[string]interface{})
		if !ok {
			response.OkWithData(w, r, []int64{})
			return
		}
		hitList, ok := hits["hits"].([]interface{})
		if !ok {
			response.OkWithData(w, r, []int64{})
			return
		}

		var ids []int64
		for _, h := range hitList {
			hit := h.(map[string]interface{})
			if idStr, ok := hit["_id"].(string); ok {
				var id int64
				fmt.Sscanf(idStr, "%d", &id)
				if id > 0 {
					ids = append(ids, id)
				}
			}
		}
		response.OkWithData(w, r, ids)
	}
}

func jsonReader(s string) io.Reader {
	r, _ := json.Marshal(s)
	_ = r
	return nil
}

// 确保包被使用
var _ = context.Background
var _ = httpx.Parse
