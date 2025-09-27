package elasticsearch

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"netwatch/internal/config"
	"netwatch/pkg/logger"

	"github.com/elastic/go-elasticsearch/v7"
	"github.com/elastic/go-elasticsearch/v7/esapi"
)

// Client Elasticsearch客户端封装
type Client struct {
	client *elasticsearch.Client
	index  string
}

// NewClient 创建Elasticsearch客户端
func NewClient(cfg *config.ElasticsearchConfig) (*Client, error) {
	// 配置Elasticsearch客户端
	esConfig := elasticsearch.Config{
		Addresses: cfg.Addresses,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	// 如果有认证信息，添加认证
	if cfg.Username != "" && cfg.Password != "" {
		esConfig.Username = cfg.Username
		esConfig.Password = cfg.Password
	}

	// 创建客户端
	client, err := elasticsearch.NewClient(esConfig)
	if err != nil {
		return nil, fmt.Errorf("创建Elasticsearch客户端失败: %w", err)
	}

	// 测试连接
	req := esapi.InfoRequest{}
	res, err := req.Do(context.Background(), client)
	if err != nil {
		return nil, fmt.Errorf("Elasticsearch连接测试失败: %w", err)
	}
	res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("Elasticsearch连接失败: %s", res.Status())
	}

	logger.Info("Elasticsearch连接成功", logger.Any("addresses", cfg.Addresses))
	return &Client{
		client: client,
		index:  cfg.Index,
	}, nil
}

// IndexDocument 索引文档
func (c *Client) IndexDocument(ctx context.Context, docID string, body interface{}) error {
	bodyJSON, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("序列化文档失败: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      c.index,
		DocumentID: docID,
		Body:       strings.NewReader(string(bodyJSON)),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return fmt.Errorf("索引文档失败: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("索引文档失败: %s", res.Status())
	}

	return nil
}

// SearchDocuments 搜索文档
func (c *Client) SearchDocuments(ctx context.Context, query string) (*esapi.Response, error) {
	req := esapi.SearchRequest{
		Index: []string{c.index},
		Body:  strings.NewReader(query),
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return nil, fmt.Errorf("搜索文档失败: %w", err)
	}

	if res.IsError() {
		return nil, fmt.Errorf("搜索文档失败: %s", res.Status())
	}

	return res, nil
}

// GetDocument 获取文档
func (c *Client) GetDocument(ctx context.Context, docID string) (*esapi.Response, error) {
	req := esapi.GetRequest{
		Index:      c.index,
		DocumentID: docID,
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return nil, fmt.Errorf("获取文档失败: %w", err)
	}

	if res.IsError() {
		return nil, fmt.Errorf("获取文档失败: %s", res.Status())
	}

	return res, nil
}

// UpdateDocument 更新文档
func (c *Client) UpdateDocument(ctx context.Context, docID string, body interface{}) error {
	docJSON, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("序列化文档失败: %w", err)
	}

	updateBody := fmt.Sprintf(`{"doc": %s}`, string(docJSON))
	req := esapi.UpdateRequest{
		Index:      c.index,
		DocumentID: docID,
		Body:       strings.NewReader(updateBody),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return fmt.Errorf("更新文档失败: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("更新文档失败: %s", res.Status())
	}

	return nil
}

// DeleteDocument 删除文档
func (c *Client) DeleteDocument(ctx context.Context, docID string) error {
	req := esapi.DeleteRequest{
		Index:      c.index,
		DocumentID: docID,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return fmt.Errorf("删除文档失败: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("删除文档失败: %s", res.Status())
	}

	return nil
}

// BulkIndex 批量索引
func (c *Client) BulkIndex(ctx context.Context, body string) error {
	req := esapi.BulkRequest{
		Body:    strings.NewReader(body),
		Refresh: "true",
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return fmt.Errorf("批量索引失败: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("批量索引失败: %s", res.Status())
	}

	return nil
}

// Count 计数查询
func (c *Client) Count(ctx context.Context, query string) (*esapi.Response, error) {
	req := esapi.CountRequest{
		Index: []string{c.index},
		Body:  strings.NewReader(query),
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return nil, fmt.Errorf("计数查询失败: %w", err)
	}

	if res.IsError() {
		return nil, fmt.Errorf("计数查询失败: %s", res.Status())
	}

	return res, nil
}

// Aggregate 聚合查询
func (c *Client) Aggregate(ctx context.Context, query string) (*esapi.Response, error) {
	req := esapi.SearchRequest{
		Index: []string{c.index},
		Body:  strings.NewReader(query),
		Size:  esapi.IntPtr(0), // 只返回聚合结果
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return nil, fmt.Errorf("聚合查询失败: %w", err)
	}

	if res.IsError() {
		return nil, fmt.Errorf("聚合查询失败: %s", res.Status())
	}

	return res, nil
}

// CreateIndex 创建索引
func (c *Client) CreateIndex(ctx context.Context, mapping string) error {
	req := esapi.IndicesCreateRequest{
		Index: c.index,
		Body:  strings.NewReader(mapping),
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return fmt.Errorf("创建索引失败: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 400 { // 400表示索引已存在
		return fmt.Errorf("创建索引失败: %s", res.Status())
	}

	return nil
}

// DeleteIndex 删除索引
func (c *Client) DeleteIndex(ctx context.Context) error {
	req := esapi.IndicesDeleteRequest{
		Index: []string{c.index},
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return fmt.Errorf("删除索引失败: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("删除索引失败: %s", res.Status())
	}

	return nil
}

// IndexExists 检查索引是否存在
func (c *Client) IndexExists(ctx context.Context) (bool, error) {
	req := esapi.IndicesExistsRequest{
		Index: []string{c.index},
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return false, fmt.Errorf("检查索引存在性失败: %w", err)
	}
	defer res.Body.Close()

	return res.StatusCode == 200, nil
}

// GetMapping 获取索引映射
func (c *Client) GetMapping(ctx context.Context) (*esapi.Response, error) {
	req := esapi.IndicesGetMappingRequest{
		Index: []string{c.index},
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return nil, fmt.Errorf("获取索引映射失败: %w", err)
	}

	if res.IsError() {
		return nil, fmt.Errorf("获取索引映射失败: %s", res.Status())
	}

	return res, nil
}

// GetClient 获取原始Elasticsearch客户端
func (c *Client) GetClient() *elasticsearch.Client {
	return c.client
}

// GetIndex 获取索引名称
func (c *Client) GetIndex() string {
	return c.index
}

// SetIndex 设置索引名称
func (c *Client) SetIndex(index string) {
	c.index = index
}

// Close 关闭连接
func (c *Client) Close() {
	// Elasticsearch客户端没有显式的Close方法
	// 连接会在客户端被垃圾回收时自动关闭
}