package matching

import (
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
)

type LockManager struct {
	m sync.Map
}

// MakeKey  userID, asset 制作锁的key
func (lm *LockManager) MakeKey(userID, asset string) string {
	key := fmt.Sprintf("%s|%s", userID, asset)
	return key
}

// Get 获取锁
func (lm *LockManager) Get(key string) *sync.Mutex {
	actual, _ := lm.m.LoadOrStore(key, &sync.Mutex{})
	return actual.(*sync.Mutex)
}

// Lock 根据key加锁
func (lm *LockManager) Lock(key string) {
	actual, _ := lm.m.LoadOrStore(key, &sync.Mutex{})
	actual.(*sync.Mutex).Lock()
}

// Unlock 根据key解锁
func (lm *LockManager) Unlock(key string) {
	actual, _ := lm.m.LoadOrStore(key, &sync.Mutex{})
	actual.(*sync.Mutex).Unlock()
}

// WithLocks 多所获取,执行fn函数
func (lm *LockManager) WithLocks(keys []string, fn func()) {
	keySet := map[string]struct{}{}
	uniqKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		if _, ok := keySet[k]; !ok {
			keySet[k] = struct{}{}
			uniqKeys = append(uniqKeys, k)
		}
	}
	sort.Strings(uniqKeys)
	keys = uniqKeys

	//1.排序keys
	sort.Strings(keys)
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Keys: gid:%d[", getGID()))
	// 2. 获取所有锁
	locks := make([]*sync.Mutex, len(keys))
	for i, key := range keys {
		sb.WriteString(fmt.Sprintf("%s, ", key))
		actual, _ := lm.m.LoadOrStore(key, &sync.Mutex{})
		locks[i] = actual.(*sync.Mutex)
	}
	sb.WriteString("]")
	fmt.Println(sb.String())

	// 3. 加锁
	for _, l := range locks {
		l.Lock()
	}
	//for _, key := range keys {
	//	lm.Lock(key)
	//}

	// 4. 执行业务逻辑
	fn()

	//5. 释放锁
	for i := len(locks) - 1; i >= 0; i-- {
		locks[i].Unlock()
	}
	//for i := len(keys) - 1; i >= 0; i-- {
	//	lm.Unlock(keys[i])
	//}
}

func getGID() uint64 {
	b := make([]byte, 64)
	n := runtime.Stack(b, false)
	// Stack 返回的前几行包含类似 "goroutine 123 [running]:"
	// 解析出来的 123 就是 goid
	var gid uint64
	fmt.Sscanf(string(b[:n]), "goroutine %d ", &gid)
	return gid
}
