package idgen

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// Config is the config for etcd-based workerId allocation and snowflake id generation.
type Config struct {
	Enabled       bool   // 是否启用该生成器
	Endpoints     []string // Etcd 集群地址列表
	DialTimeoutMs int64  // 连接超时时间（毫秒）
	LeaseTTL      int64  // 租约存活时间（秒），用于自动释放 workerID
	Prefix        string // Etcd 中存储 workerID 的前缀路径
	WorkerIDBits  uint8  // WorkerID 占用的位数，默认 10 位
	SequenceBits  uint8  // 序列号占用的位数，默认 12 位
	EpochMs       int64  // 起始时间戳（毫秒）
}

// Result carries one generated id and parse-friendly parts for demo/learning.
type Result struct {
	ID        int64 // 生成的完整雪花 ID
	WorkerID  int64 // 生成该 ID 的 WorkerID
	Timestamp int64 // 生成时的时间戳（毫秒）
	Sequence  int64 // 该毫秒内的序列号
}

// EtcdSnowflake allocates workerId from etcd, then generates ids in-memory.
// 通过 Etcd 分布式锁机制分配唯一的 WorkerID，然后在内存中基于雪花算法生成全局唯一 ID。
type EtcdSnowflake struct {
	cli          *clientv3.Client    // Etcd 客户端
	leaseID      clientv3.LeaseID    // 当前持有的租约 ID
	cancelKeep   context.CancelFunc  // 用于取消租约续期的上下文取消函数
	workerID     int64               // 分配到的 WorkerID
	workerIDMask int64               // WorkerID 的掩码，用于限制位数
	seqMask      int64               // 序列号的掩码，用于限制位数
	epochMs      int64               // 起始时间戳
	workerBits   uint8               // WorkerID 位数
	seqBits      uint8               // 序列号位数

	mu       sync.Mutex // 并发锁，保证同一时刻只有一个线程生成 ID
	lastMs   int64      // 上次生成 ID 的时间戳
	sequence int64      // 当前毫秒内的序列号
}

// NewEtcdSnowflake 创建并初始化一个基于 Etcd 的雪花 ID 生成器。
// 主要流程：
// 1. 校验配置参数，设置默认值。
// 2. 连接 Etcd 集群。
// 3. 申请租约，用于绑定临时节点（WorkerID）。
// 4. 遍历可能的 WorkerID，利用 Etcd 事务原子性抢占未被占用的 ID。
// 5. 启动后台协程持续续期租约，防止节点过期被删除。
func NewEtcdSnowflake(cfg Config) (*EtcdSnowflake, error) {
	// 检查是否启用
	if !cfg.Enabled {
		return nil, errors.New("idgen etcd snowflake disabled")
	}
	// 检查端点配置
	if len(cfg.Endpoints) == 0 {
		return nil, errors.New("idgen endpoints empty")
	}
	// 设置默认连接超时时间
	if cfg.DialTimeoutMs <= 0 {
		cfg.DialTimeoutMs = 3000
	}
	// 设置默认租约过期时间
	if cfg.LeaseTTL <= 0 {
		cfg.LeaseTTL = 30
	}
	// 设置默认前缀
	if cfg.Prefix == "" {
		cfg.Prefix = "/gozerosample/idgen/snowflake/workers"
	}
	// 设置默认 WorkerID 位数
	if cfg.WorkerIDBits == 0 {
		cfg.WorkerIDBits = 10
	}
	// 设置默认序列号位数
	if cfg.SequenceBits == 0 {
		cfg.SequenceBits = 12
	}
	// 校验位数总和，确保不超过 63 位（保留符号位）
	if cfg.WorkerIDBits+cfg.SequenceBits >= 63 {
		return nil, errors.New("worker bits + sequence bits must be < 63")
	}
	// 设置默认纪元时间戳 (2024-01-01 00:00:00 UTC)
	if cfg.EpochMs <= 0 {
		cfg.EpochMs = 1704067200000
	}

	// 创建 Etcd 客户端
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   cfg.Endpoints,
		DialTimeout: time.Duration(cfg.DialTimeoutMs) * time.Millisecond,
	})
	if err != nil {
		return nil, fmt.Errorf("new etcd client error: %w", err)
	}

	// 申请租约
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.DialTimeoutMs)*time.Millisecond)
	defer cancel()
	leaseResp, err := cli.Grant(ctx, cfg.LeaseTTL)
	if err != nil {
		_ = cli.Close()
		return nil, fmt.Errorf("grant lease error: %w", err)
	}

	// 计算 WorkerID 最大值
	workerIDMax := int64((1 << cfg.WorkerIDBits) - 1)
	// 生成本次实例的唯一标识符，用于占据节点
	owner := instanceOwner()
	var allocated int64 = -1

	// 尝试抢占一个可用的 WorkerID
	for wid := int64(0); wid <= workerIDMax; wid++ {
		key := fmt.Sprintf("%s/%d", cfg.Prefix, wid)
		// 使用事务：如果节点版本为 0（不存在），则创建该节点并绑定租约
		txnResp, err := cli.Txn(ctx).
			If(clientv3.Compare(clientv3.Version(key), "=", 0)).
			Then(clientv3.OpPut(key, owner, clientv3.WithLease(leaseResp.ID))).
			Commit()
		if err != nil {
			_ = cli.Close()
			return nil, fmt.Errorf("allocate worker id txn error: %w", err)
		}
		// 如果事务成功，说明抢占了该 ID
		if txnResp.Succeeded {
			allocated = wid
			break
		}
	}

	// 如果没有分配到 ID，关闭客户端并返回错误
	if allocated < 0 {
		_ = cli.Close()
		return nil, fmt.Errorf("no worker id available under prefix %s", cfg.Prefix)
	}

	// 启动租约续期
	keepCtx, keepCancel := context.WithCancel(context.Background())
	keepCh, err := cli.KeepAlive(keepCtx, leaseResp.ID)
	if err != nil {
		keepCancel()
		_ = cli.Close()
		return nil, fmt.Errorf("keepalive error: %w", err)
	}
	// 后台协程消费续期响应，防止通道阻塞
	go drainKeepAlive(keepCh)

	// 构造并返回生成器实例
	return &EtcdSnowflake{
		cli:          cli,
		leaseID:      leaseResp.ID,
		cancelKeep:   keepCancel,
		workerID:     allocated,
		workerIDMask: workerIDMax,
		seqMask:      int64((1 << cfg.SequenceBits) - 1),
		epochMs:      cfg.EpochMs,
		workerBits:   cfg.WorkerIDBits,
		seqBits:      cfg.SequenceBits,
	}, nil
}

// Next 生成下一个雪花 ID。
// 线程安全，通过互斥锁保证同一毫秒内序列号递增。
// 如果检测到时钟回拨，将返回错误。
// 如果当前毫秒内序列号耗尽，会阻塞等待下一毫秒。
func (g *EtcdSnowflake) Next() (Result, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	nowMs := time.Now().UnixMilli()
	// 检测时钟回拨
	if nowMs < g.lastMs {
		return Result{}, fmt.Errorf("clock moved backwards, last=%d now=%d", g.lastMs, nowMs)
	}

	if nowMs == g.lastMs {
		// 同一毫秒内，序列号递增
		g.sequence = (g.sequence + 1) & g.seqMask
		// 如果序列号溢出（归零），等待下一毫秒
		if g.sequence == 0 {
			nowMs = waitNextMs(g.lastMs)
		}
	} else {
		// 新毫秒，重置序列号
		g.sequence = 0
	}
	g.lastMs = nowMs

	// 计算相对于纪元的时间差
	delta := nowMs - g.epochMs
	if delta < 0 {
		return Result{}, fmt.Errorf("now before epoch, now=%d epoch=%d", nowMs, g.epochMs)
	}

	// 拼接 ID：时间戳部分 | WorkerID 部分 | 序列号部分
	id := (delta << (g.workerBits + g.seqBits)) |
		(g.workerID << g.seqBits) |
		g.sequence

	// 检查是否溢出 int64 范围
	if id < 0 || id > math.MaxInt64 {
		return Result{}, fmt.Errorf("generated id overflow: %d", id)
	}

	return Result{
		ID:        id,
		WorkerID:  g.workerID,
		Timestamp: nowMs,
		Sequence:  g.sequence,
	}, nil
}

// WorkerID 返回当前生成器持有的 WorkerID。
func (g *EtcdSnowflake) WorkerID() int64 {
	return g.workerID & g.workerIDMask
}

// Close 关闭生成器，取消租约续期并释放 Etcd 资源。
func (g *EtcdSnowflake) Close() error {
	if g.cancelKeep != nil {
		g.cancelKeep()
	}
	if g.cli == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// 主动撤销租约，立即释放占用的 WorkerID
	_, _ = g.cli.Revoke(ctx, g.leaseID)
	return g.cli.Close()
}

// waitNextMs 阻塞直到时间超过给定的 last 毫秒，用于处理序列号耗尽的情况。
func waitNextMs(last int64) int64 {
	now := time.Now().UnixMilli()
	for now <= last {
		time.Sleep(time.Millisecond)
		now = time.Now().UnixMilli()
	}
	return now
}

// drainKeepAlive 后台协程函数，持续消费租约续期响应通道，防止因通道满导致续期失败。
func drainKeepAlive(ch <-chan *clientv3.LeaseKeepAliveResponse) {
	for range ch {
	}
}

// instanceOwner 生成当前实例的唯一标识字符串，格式为：主机名 -PID- 纳秒时间戳。
// 用于在 Etcd 中标记哪个进程占用了某个 WorkerID。
func instanceOwner() string {
	host, err := os.Hostname()
	if err != nil {
		host = "unknown"
	}
	return fmt.Sprintf("%s-%d-%d", host, os.Getpid(), time.Now().UnixNano())
}
