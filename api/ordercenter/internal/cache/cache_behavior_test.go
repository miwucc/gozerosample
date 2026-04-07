package cache

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/zeromicro/go-zero/core/collection"
	"gozerosample/model"
)

type fakeCache struct {
	mu          sync.Mutex
	data        map[string][]byte
	takeCalls   map[string]int
	queryCalls  map[string]int
	deleteCalls map[string]int
	errNotFound error
}

func newFakeCache(errNotFound error) *fakeCache {
	return &fakeCache{
		data:        make(map[string][]byte),
		takeCalls:   make(map[string]int),
		queryCalls:  make(map[string]int),
		deleteCalls: make(map[string]int),
		errNotFound: errNotFound,
	}
}

func (f *fakeCache) Del(keys ...string) error {
	return f.DelCtx(context.Background(), keys...)
}

func (f *fakeCache) DelCtx(_ context.Context, keys ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, key := range keys {
		delete(f.data, key)
		f.deleteCalls[key]++
	}
	return nil
}

func (f *fakeCache) Get(key string, val any) error {
	return f.GetCtx(context.Background(), key, val)
}

func (f *fakeCache) GetCtx(_ context.Context, key string, val any) error {
	f.mu.Lock()
	raw, ok := f.data[key]
	f.mu.Unlock()
	if !ok {
		return f.errNotFound
	}
	return json.Unmarshal(raw, val)
}

func (f *fakeCache) IsNotFound(err error) bool {
	return errors.Is(err, f.errNotFound)
}

func (f *fakeCache) Set(key string, val any) error {
	return f.SetCtx(context.Background(), key, val)
}

func (f *fakeCache) SetCtx(_ context.Context, key string, val any) error {
	return f.SetWithExpireCtx(context.Background(), key, val, time.Minute)
}

func (f *fakeCache) SetWithExpire(key string, val any, _ time.Duration) error {
	return f.SetWithExpireCtx(context.Background(), key, val, time.Minute)
}

func (f *fakeCache) SetWithExpireCtx(_ context.Context, key string, val any, _ time.Duration) error {
	raw, err := json.Marshal(val)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.data[key] = raw
	return nil
}

func (f *fakeCache) Take(val any, key string, query func(val any) error) error {
	return f.TakeCtx(context.Background(), val, key, query)
}

func (f *fakeCache) TakeCtx(_ context.Context, val any, key string, query func(val any) error) error {
	f.mu.Lock()
	f.takeCalls[key]++
	raw, ok := f.data[key]
	f.mu.Unlock()
	if ok {
		return json.Unmarshal(raw, val)
	}

	f.mu.Lock()
	f.queryCalls[key]++
	f.mu.Unlock()
	if err := query(val); err != nil {
		return err
	}

	raw, err := json.Marshal(val)
	if err != nil {
		return err
	}
	f.mu.Lock()
	f.data[key] = raw
	f.mu.Unlock()
	return nil
}

func (f *fakeCache) TakeWithExpire(val any, key string, query func(val any, expire time.Duration) error) error {
	return f.TakeWithExpireCtx(context.Background(), val, key, query)
}

func (f *fakeCache) TakeWithExpireCtx(_ context.Context, val any, key string,
	query func(val any, expire time.Duration) error) error {
	return f.TakeCtx(context.Background(), val, key, func(v any) error {
		return query(v, time.Minute)
	})
}

type fakeOrderQueryModel struct {
	countStatsCalls int
	listCalls       map[int64]int
	countStats      []*model.OrderCountStat
	lists           map[int64][]*model.Order
}

func (m *fakeOrderQueryModel) FindOrderCountStat(_ context.Context) ([]*model.OrderCountStat, error) {
	m.countStatsCalls++
	return m.countStats, nil
}

func (m *fakeOrderQueryModel) FindByUserId(_ context.Context, userId int64) ([]*model.Order, error) {
	if m.listCalls == nil {
		m.listCalls = make(map[int64]int)
	}
	m.listCalls[userId]++
	return m.lists[userId], nil
}

type fakeOrderDetailModel struct {
	calls   map[int64]int
	details map[int64]*model.OrderDetail
}

func (m *fakeOrderDetailModel) FindOne(_ context.Context, id int64) (*model.OrderDetail, error) {
	if m.calls == nil {
		m.calls = make(map[int64]int)
	}
	m.calls[id]++
	detail, ok := m.details[id]
	if !ok {
		return nil, model.ErrNotFound
	}

	copyVal := *detail
	return &copyVal, nil
}

func TestOrderCacheGetOrderCountStatCachesResult(t *testing.T) {
	fc := newFakeCache(model.ErrNotFound)
	fm := &fakeOrderQueryModel{
		countStats: []*model.OrderCountStat{
			{UserId: 1, Status: "pending", Total: 3},
		},
	}
	oc := NewOrderCache(fc, fm)

	got1, err := oc.GetOrderCountStat(context.Background())
	if err != nil {
		t.Fatalf("first GetOrderCountStat() error = %v", err)
	}
	if len(got1) != 1 || got1[0].Total != 3 {
		t.Fatalf("first GetOrderCountStat() got unexpected result: %+v", got1)
	}

	got2, err := oc.GetOrderCountStat(context.Background())
	if err != nil {
		t.Fatalf("second GetOrderCountStat() error = %v", err)
	}
	if len(got2) != 1 || got2[0].Total != 3 {
		t.Fatalf("second GetOrderCountStat() got unexpected result: %+v", got2)
	}

	if fm.countStatsCalls != 1 {
		t.Fatalf("FindOrderCountStat called %d times, want 1", fm.countStatsCalls)
	}
}

func TestOrderCacheInvalidateOrderListForcesReload(t *testing.T) {
	const userID int64 = 42

	fc := newFakeCache(model.ErrNotFound)
	fm := &fakeOrderQueryModel{
		lists: map[int64][]*model.Order{
			userID: {
				{Id: 1001, UserId: userID, Quantity: 2},
			},
		},
	}
	oc := NewOrderCache(fc, fm)

	if _, err := oc.GetOrderListByUser(context.Background(), userID); err != nil {
		t.Fatalf("first GetOrderListByUser() error = %v", err)
	}
	if _, err := oc.GetOrderListByUser(context.Background(), userID); err != nil {
		t.Fatalf("second GetOrderListByUser() error = %v", err)
	}
	if fm.listCalls[userID] != 1 {
		t.Fatalf("FindByUserId before invalidation called %d times, want 1", fm.listCalls[userID])
	}

	if err := oc.InvalidateOrderList(context.Background(), userID); err != nil {
		t.Fatalf("InvalidateOrderList() error = %v", err)
	}
	if _, err := oc.GetOrderListByUser(context.Background(), userID); err != nil {
		t.Fatalf("third GetOrderListByUser() error = %v", err)
	}
	if fm.listCalls[userID] != 2 {
		t.Fatalf("FindByUserId after invalidation called %d times, want 2", fm.listCalls[userID])
	}
}

func TestOrderDetailCacheLocalHitAndInvalidate(t *testing.T) {
	localCache, err := collection.NewCache(time.Minute, collection.WithLimit(16))
	if err != nil {
		t.Fatalf("failed to create local cache: %v", err)
	}

	const detailID int64 = 9
	fc := newFakeCache(model.ErrNotFound)
	fm := &fakeOrderDetailModel{
		details: map[int64]*model.OrderDetail{
			detailID: {Id: detailID, OrderId: 7, SkuId: 99, Quantity: 2},
		},
	}
	odc := NewOrderDetailCache(fc, localCache, fm)

	if _, err := odc.GetOrderDetail(context.Background(), detailID); err != nil {
		t.Fatalf("first GetOrderDetail() error = %v", err)
	}
	if _, err := odc.GetOrderDetail(context.Background(), detailID); err != nil {
		t.Fatalf("second GetOrderDetail() error = %v", err)
	}

	cacheKey := orderDetailKey(detailID)
	if fc.takeCalls[cacheKey] != 1 {
		t.Fatalf("cache TakeCtx called %d times before invalidation, want 1", fc.takeCalls[cacheKey])
	}
	if fm.calls[detailID] != 1 {
		t.Fatalf("FindOne called %d times before invalidation, want 1", fm.calls[detailID])
	}

	if err := odc.InvalidateOrderDetail(context.Background(), detailID); err != nil {
		t.Fatalf("InvalidateOrderDetail() error = %v", err)
	}
	if _, err := odc.GetOrderDetail(context.Background(), detailID); err != nil {
		t.Fatalf("third GetOrderDetail() error = %v", err)
	}

	if fc.takeCalls[cacheKey] != 2 {
		t.Fatalf("cache TakeCtx called %d times after invalidation, want 2", fc.takeCalls[cacheKey])
	}
	if fm.calls[detailID] != 2 {
		t.Fatalf("FindOne called %d times after invalidation, want 2", fm.calls[detailID])
	}
}

func TestOrderDetailCacheNotFound(t *testing.T) {
	localCache, err := collection.NewCache(time.Minute, collection.WithLimit(16))
	if err != nil {
		t.Fatalf("failed to create local cache: %v", err)
	}

	fc := newFakeCache(model.ErrNotFound)
	fm := &fakeOrderDetailModel{
		details: map[int64]*model.OrderDetail{},
	}
	odc := NewOrderDetailCache(fc, localCache, fm)

	_, err = odc.GetOrderDetail(context.Background(), 404)
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("GetOrderDetail() error = %v, want model.ErrNotFound", err)
	}
}
