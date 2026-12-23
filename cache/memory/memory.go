// Package memory 提供基于标准库的进程内 TTL 缓存
//
// 用于替代停止维护的 github.com/patrickmn/go-cache，API 与其保持兼容：
// 仅依赖标准库，无第三方依赖；基于 RWMutex 实现，支持按 key 独立过期、
// 后台周期性清理过期项。
package memory

import (
	"runtime"
	"sync"
	"time"
)

const (
	// NoExpiration 表示缓存项永不过期（与 go-cache 语义一致）
	NoExpiration time.Duration = -1
	// DefaultExpiration 表示使用 Cache 创建时的默认过期时间
	DefaultExpiration time.Duration = 0
)

// Item 缓存项
type Item struct {
	Object     any
	Expiration int64 // Unix 纳秒时间戳，0 表示永不过期
}

// cache 内部实现
type cache struct {
	mu              sync.RWMutex
	defaultExpire   time.Duration
	items           map[string]Item
	stopCleaner     chan struct{}
	stopCleanerOnce sync.Once
}

// Cache 进程内 TTL 缓存（包装层，持有内部实现以支持 GC 停止后台清理）
type Cache struct{ *cache }

// New 创建缓存实例
// defaultExpire: 默认过期时间（取 DefaultExpiration 或 NoExpiration 时按永不过期处理）
// cleanupInterval: 后台过期清理间隔（<=0 时禁用后台清理）
func New(defaultExpire, cleanupInterval time.Duration) *Cache {
	c := &cache{
		defaultExpire: defaultExpire,
		items:         make(map[string]Item),
		stopCleaner:   make(chan struct{}),
	}
	C := &Cache{c}
	if cleanupInterval > 0 {
		go c.janitor(cleanupInterval)
		// 外层包装失去引用时，通过 finalizer 停止后台清理协程，避免泄漏
		runtime.SetFinalizer(C, func(cc *Cache) { cc.cache.Stop() })
	}
	return C
}

// Set 写入缓存项
// d: 过期时间，取值语义见 DefaultExpiration / NoExpiration
func (c *cache) Set(k string, v any, d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if d == DefaultExpiration {
		d = c.defaultExpire
	}

	var exp int64
	if d > 0 {
		exp = time.Now().Add(d).UnixNano()
	}

	c.items[k] = Item{Object: v, Expiration: exp}
}

// SetDefault 以默认过期时间写入缓存项
func (c *cache) SetDefault(k string, v any) {
	c.Set(k, v, DefaultExpiration)
}

// Get 读取缓存项，不存在或已过期返回 false
func (c *cache) Get(k string) (any, bool) {
	c.mu.RLock()
	item, ok := c.items[k]
	c.mu.RUnlock()

	if !ok || item.expired() {
		return nil, false
	}
	return item.Object, true
}

// Delete 删除缓存项
func (c *cache) Delete(k string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, k)
}

// Items 返回所有未过期缓存项的副本
func (c *cache) Items() map[string]Item {
	c.mu.RLock()
	defer c.mu.RUnlock()

	now := time.Now().UnixNano()
	out := make(map[string]Item, len(c.items))
	for k, item := range c.items {
		if item.Expiration > 0 && now > item.Expiration {
			continue
		}
		out[k] = item
	}
	return out
}

// ItemCount 返回未过期缓存项数量
func (c *cache) ItemCount() int {
	return len(c.Items())
}

// Flush 清空全部缓存项
func (c *cache) Flush() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]Item)
}

// DeleteExpired 立即清理已过期的缓存项
func (c *cache) DeleteExpired() {
	now := time.Now().UnixNano()

	c.mu.Lock()
	defer c.mu.Unlock()
	for k, item := range c.items {
		if item.Expiration > 0 && now > item.Expiration {
			delete(c.items, k)
		}
	}
}

// Stop 停止后台清理协程
func (c *cache) Stop() {
	c.stopCleanerOnce.Do(func() {
		close(c.stopCleaner)
	})
}

func (c *cache) janitor(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-c.stopCleaner:
			return
		case <-ticker.C:
			c.DeleteExpired()
		}
	}
}

func (it Item) expired() bool {
	return it.Expiration > 0 && time.Now().UnixNano() > it.Expiration
}
