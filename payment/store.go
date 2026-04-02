package payment

import (
	"fmt"
	"sync"
	"time"
)

// OrderStore 订单存储接口
type OrderStore interface {
	Create(order *Order) error
	Get(orderID string) (*Order, error)
	UpdateStatus(orderID string, status string) error
}

// MemoryOrderStore 内存订单存储实现
type MemoryOrderStore struct {
	orders map[string]*Order
	mu     sync.RWMutex
}

// NewMemoryOrderStore 创建内存订单存储
func NewMemoryOrderStore() *MemoryOrderStore {
	return &MemoryOrderStore{
		orders: make(map[string]*Order),
	}
}

// Create 创建订单
func (s *MemoryOrderStore) Create(order *Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.orders[order.OrderID]; exists {
		return fmt.Errorf("订单已存在")
	}

	s.orders[order.OrderID] = order
	return nil
}

// Get 获取订单
func (s *MemoryOrderStore) Get(orderID string) (*Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	order, exists := s.orders[orderID]
	if !exists {
		return nil, fmt.Errorf("订单不存在")
	}

	return order, nil
}

// UpdateStatus 更新订单状态
func (s *MemoryOrderStore) UpdateStatus(orderID string, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	order, exists := s.orders[orderID]
	if !exists {
		return fmt.Errorf("订单不存在")
	}

	order.Status = status
	order.UpdatedAt = time.Now().Unix()
	return nil
}
