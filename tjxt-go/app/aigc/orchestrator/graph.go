package orchestrator

import (
	"context"
	"fmt"
	"sync"
	"time"

	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/core"

	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

// agentInput 编排图输入：断点被序列化到 checkpoint，因此只放基础类型。
// 具体问题/计划/槽位放在会话里，避免复杂结构参与序列化。
type agentInput struct {
	ConvID string
	UserID int64
	Token  string
}

func init() {
	// checkpoint 序列化需要注册自定义类型
	schema.Register[agentInput]()
}

// interruptPayload eino 中断（补槽/确认）解析结果。
type interruptPayload struct {
	ID   string
	Info any
}

// checkpointStore 在 eino 的 CheckPointStore 基础上增加删除能力（任务完成后清理断点）。
type checkpointStore interface {
	compose.CheckPointStore
	delete(id string)
}

// memCheckpointStore 进程内 checkpoint 存储（实现 compose.CheckPointStore）。
// 仅用于未配置 Redis 时的本地回退：进程重启会丢断点。
type memCheckpointStore struct {
	mu sync.RWMutex
	m  map[string][]byte
}

func newMemCheckpointStore() *memCheckpointStore {
	return &memCheckpointStore{m: make(map[string][]byte)}
}

func (s *memCheckpointStore) Get(_ context.Context, id string) ([]byte, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[id]
	return v, ok, nil
}

func (s *memCheckpointStore) Set(_ context.Context, id string, data []byte) error {
	s.mu.Lock()
	s.m[id] = data
	s.mu.Unlock()
	return nil
}

func (s *memCheckpointStore) delete(id string) {
	s.mu.Lock()
	delete(s.m, id)
	s.mu.Unlock()
}

// redisCheckpointStore 基于 Redis 的 checkpoint 存储：多实例共享、进程重启不丢断点。
type redisCheckpointStore struct {
	rdb    *redis.Client
	prefix string
	ttl    time.Duration
}

func newRedisCheckpointStore(rdb *redis.Client, ttl time.Duration) *redisCheckpointStore {
	if ttl <= 0 {
		ttl = 2 * time.Hour
	}
	return &redisCheckpointStore{rdb: rdb, prefix: "aigc:checkpoint:", ttl: ttl}
}

func (s *redisCheckpointStore) key(id string) string { return s.prefix + id }

func (s *redisCheckpointStore) Get(ctx context.Context, id string) ([]byte, bool, error) {
	data, err := s.rdb.Get(ctx, s.key(id)).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (s *redisCheckpointStore) Set(ctx context.Context, id string, data []byte) error {
	return s.rdb.Set(ctx, s.key(id), data, s.ttl).Err()
}

func (s *redisCheckpointStore) delete(id string) {
	_ = s.rdb.Del(context.Background(), s.key(id)).Err()
}

func checkpointID(convID string) string { return "aigc:agent:" + convID }

// buildGraph 编译「补槽/确认门(可中断) → ReAct 执行」的 eino 图。
// 使用 eino 原生 checkpoint + Interrupt/Resume，而不是自己维护暂停逻辑。
func (m *MainAgent) buildGraph(ctx context.Context) error {
	g := compose.NewGraph[*agentInput, *schema.Message]()
	if err := g.AddLambdaNode("agent", compose.InvokableLambda(m.agentNode)); err != nil {
		return err
	}
	if err := g.AddEdge(compose.START, "agent"); err != nil {
		return err
	}
	if err := g.AddEdge("agent", compose.END); err != nil {
		return err
	}
	if m.redis != nil {
		m.store = newRedisCheckpointStore(m.redis, 2*time.Hour)
		logx.Infof("[AgentGraph] checkpoint 使用 Redis 持久化（多实例/重启不丢断点）")
	} else {
		m.store = newMemCheckpointStore()
		logx.Infof("[AgentGraph] 未配置 Redis，checkpoint 使用进程内存储")
	}
	run, err := g.Compile(ctx, compose.WithCheckPointStore(m.store))
	if err != nil {
		return err
	}
	m.runGraph = run
	return nil
}

// agentNode 是编排核心：检查缺失槽位/敏感确认，必要时用 eino Interrupt 暂停；
// 恢复后合并用户补充的数据，再交给主 ReAct Agent 按真实结果执行。
func (m *MainAgent) agentNode(ctx context.Context, in *agentInput) (*schema.Message, error) {
	// 断点恢复时节点输入可能为 nil，用 StatefulInterrupt 持久化的输入还原
	if in == nil {
		if _, hasState, st := compose.GetInterruptState[*agentInput](ctx); hasState && st != nil {
			in = st
		}
	}
	if in == nil {
		return nil, fmt.Errorf("agent 节点缺少输入（无法确定会话）")
	}
	sess := m.ctxmgr.GetOrCreate(in.ConvID)
	if sess.Slots == nil {
		sess.Slots = map[string]any{}
	}

	// eino 断点恢复：读取用户补充的槽位/确认
	if isResume, hasData, data := compose.GetResumeContext[map[string]any](ctx); isResume && hasData {
		for k, v := range data {
			if k == "confirm" {
				if b, ok := v.(bool); ok && b {
					sess.Confirmed = true
				}
				continue
			}
			sess.Slots[k] = v
		}
		m.ctxmgr.Save(sess)
	}

	ctx = apitools.WithIdentity(ctx, in.UserID, in.Token)
	ctx = apitools.WithConfirmed(ctx, sess.Confirmed)

	// 用累积槽位重新校验计划
	tools := revalidateTools(sess.PendingTools, sess.Slots, m.intentAgent)
	ir := core.IntentResult{Intent: sess.Intent, Tools: tools, Slots: sess.Slots}

	if fill := buildSlotFill(ir, m.tools); fill != nil {
		sess.Missing = collectMissing(tools)
		sess.AwaitConfirm = false
		m.ctxmgr.Save(sess)
		logx.Infof("[AgentGraph] 缺少必填参数，eino Interrupt -> 前端补槽弹窗")
		return nil, compose.StatefulInterrupt(ctx, fill, in)
	}
	if c := buildConfirm(ir, m.tools, sess.Confirmed); c != nil {
		sess.AwaitConfirm = true
		m.ctxmgr.Save(sess)
		logx.Infof("[AgentGraph] 敏感操作，eino Interrupt -> 前端确认")
		return nil, compose.StatefulInterrupt(ctx, c, in)
	}

	return m.runReactNode(ctx, sess.Question, ir)
}

// invokeGraph 首次执行。
func (m *MainAgent) invokeGraph(ctx context.Context, in *agentInput) (*schema.Message, *interruptPayload, error) {
	if m.runGraph == nil {
		return nil, nil, nil
	}
	resp, err := m.runGraph.Invoke(ctx, in, compose.WithCheckPointID(checkpointID(in.ConvID)))
	return parseRun(resp, err)
}

// resumeGraph 用 eino ResumeWithData 从断点恢复（补槽/确认后）。
func (m *MainAgent) resumeGraph(ctx context.Context, in *agentInput, interruptID string, data map[string]any) (*schema.Message, *interruptPayload, error) {
	if m.runGraph == nil {
		return nil, nil, nil
	}
	rctx := compose.BatchResumeWithData(ctx, map[string]any{interruptID: data})
	resp, err := m.runGraph.Invoke(rctx, in, compose.WithCheckPointID(checkpointID(in.ConvID)))
	return parseRun(resp, err)
}

func parseRun(resp *schema.Message, err error) (*schema.Message, *interruptPayload, error) {
	if err == nil {
		return resp, nil, nil
	}
	info, ok := compose.ExtractInterruptInfo(err)
	if !ok {
		return nil, nil, err
	}
	var point *compose.InterruptCtx
	for _, c := range info.InterruptContexts {
		if c.IsRootCause {
			point = c
			break
		}
	}
	if point == nil && len(info.InterruptContexts) > 0 {
		point = info.InterruptContexts[0]
	}
	if point == nil {
		return nil, nil, err
	}
	return nil, &interruptPayload{ID: point.ID, Info: point.Info}, nil
}
