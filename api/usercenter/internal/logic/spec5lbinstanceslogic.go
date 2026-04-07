package logic

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"
	"gozerosample/rpc/ordercenter/pb/ordercenter"

	"github.com/zeromicro/go-zero/core/logx"
)

type Spec5LbInstancesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Spec5LbInstances 执行负载均衡采样测试。
// 主要逻辑思路：
// 1. 参数校验与限制：读取请求中的采样次数 (Times)，将其限制在 20 到 200 次之间，防止接口被滥用进行高成本压测。
// 2. 并发任务分发：根据采样次数启动固定数量（默认 8 个）的 Worker 协程。通过带缓冲的 channel 分发任务，实现并发调用下游 RPC 服务。
// 3. 独立超时控制：每次 RPC 调用都使用独立的 Context 超时设置（1500ms），避免单次调用异常阻塞整体统计流程。
// 4. 结果收集与聚合：通过带缓冲的 channel 收集所有协程的返回结果（实例信息或错误）。遍历结果集，统计每个实例地址的命中次数，并记录原始命中顺序。
// 5. 错误处理：若采样过程中出现任何 RPC 调用错误，直接中断并返回错误信息。
// 6. 排序与响应：将统计结果按命中次数降序排列（次数相同则按实例名升序），组装包含总次数、唯一实例数、详细命中统计及顺序轨迹的响应对象返回。

func NewSpec5LbInstancesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec5LbInstancesLogic {
	return &Spec5LbInstancesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Spec5LbInstancesLogic) Spec5LbInstances(req *types.Spec5LbInstancesReq) (*types.Spec5LbInstancesResp, error) {
	times := req.Times
	// 控制采样次数，避免演示接口被误用成高成本压测接口。
	if times <= 0 {
		times = 20
	}
	if times > 200 {
		times = 200
	}

	type hit struct {
		instance string
		listenOn string
		err      error
	}
	// 创建带缓冲的 channel 用于收集并发采样结果，缓冲大小等于采样次数以防
	results := make(chan hit, times)
	workers := 8
	// 并发采样比串行更容易观察到 P2C 在多实例间的分流结果。
	if times < int64(workers) {
		workers = int(times)
	}
	if workers <= 0 {
		workers = 1
	}

	jobs := make(chan struct{}, times)
	for range times {
		jobs <- struct{}{}
	}
	close(jobs)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				// 每次采样单独设置超时，避免某次异常拖慢整批统计。
				callCtx, cancel := context.WithTimeout(l.ctx, 1500*time.Millisecond)
				rpcResp, err := l.svcCtx.OrderCenterRpc.GetInstance(callCtx, &ordercenter.GetInstanceReq{})
				cancel()
				if err != nil {
					results <- hit{err: err}
					continue
				}
				results <- hit{
					instance: strings.TrimSpace(rpcResp.GetInstance()),
					listenOn: strings.TrimSpace(rpcResp.GetListenOn()),
				}
			}
		}()
	}
	wg.Wait()
	close(results)

	counts := make(map[string]*types.Spec5LbHit)
	sequence := make([]string, 0, times)
	for item := range results {
		if item.err != nil {
			return nil, fmt.Errorf("lb sample rpc call failed: %w", item.err)
		}
		key := item.instance + "|" + item.listenOn
		if _, ok := counts[key]; !ok {
			counts[key] = &types.Spec5LbHit{
				Instance: item.instance,
				ListenOn: item.listenOn,
				Count:    0,
			}
		}
		counts[key].Count++
		// 记录原始命中顺序，便于手工观察请求“落点轨迹”。
		sequence = append(sequence, item.instance)
	}

	hits := make([]types.Spec5LbHit, 0, len(counts))
	for _, v := range counts {
		hits = append(hits, *v)
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Count == hits[j].Count {
			return hits[i].Instance < hits[j].Instance
		}
		return hits[i].Count > hits[j].Count
	})

	return &types.Spec5LbInstancesResp{
		Total:    times,            // 总采样次数
		Unique:   int64(len(hits)), // 唯一实例数，意思是总共有几个实例
		Hits:     hits,             // 命中统计，命中了具体哪几个实例
		Sequence: sequence,         //命中实例顺序
	}, nil
}
