package shorturl

import (
	"net/url"
)

// URLRecord 表示一条短链的热度记录
type URLRecord struct {
	LongURL    string
	ShortURL   string
	VisitCount int
}

// VisitCounter 访问统计器
type VisitCounter struct {
	global map[string]int         // shortURL -> count
	domain map[string]*DomainTopK // domain -> topK结构
	urlMap map[string]string      // shortURL -> longURL
}

// NewVisitCounter 构造函数
func NewVisitCounter() *VisitCounter {
	return &VisitCounter{
		global: make(map[string]int),
		domain: make(map[string]*DomainTopK),
		urlMap: make(map[string]string),
	}
}

// Visit 记录一次访问
func (vc *VisitCounter) Visit(shortURL string, longURL string) {
	vc.global[shortURL]++
	vc.urlMap[shortURL] = longURL

	//从url提取域名
	u, err := url.Parse(longURL)
	if err != nil {
		panic(err)
	}
	domain := u.Host

	//域名topK维护
	if _, ok := vc.domain[domain]; !ok {
		vc.domain[domain] = NewDomainTopK()
	}
	vc.domain[domain].InsertOrUpdate(shortURL, longURL, vc.global[shortURL])
}

// GetVisitCount 返回访问次数
func (vc *VisitCounter) GetVisitCount(shortURL string) int {
	return vc.global[shortURL]
}

// TopK 返回某个域名下访问最多的前 K 条记录
func (vc *VisitCounter) TopK(domain string, k int) []URLRecord {
	if d, ok := vc.domain[domain]; ok {
		return d.TopK(k)
	}
	return nil
}
