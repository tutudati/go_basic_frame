package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
	"tcloud_server/pkg/httpclient"
	"tcloud_server/pkg/logger"
)

// HTTPClientExample 示例服务结构体
type HTTPClientExample struct{}

// NewHTTPClientExample 创建示例服务实例
func NewHTTPClientExample() *HTTPClientExample {
	return &HTTPClientExample{}
}

// 示例响应结构体
type ExampleResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
	Status  int         `json:"status"`
}

// GetExampleData 示例：发送GET请求
func (s *HTTPClientExample) GetExampleData() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 获取resty客户端实例
	client := httpclient.GetClient()

	// 准备请求
	req := client.R().SetContext(ctx)

	// 设置头部
	req.SetHeaders(map[string]string{
		"X-Custom-Header": "tcloud-server",
	})

	// 设置查询参数
	req.SetQueryParams(map[string]string{
		"page":  "1",
		"limit": "10",
		"sort":  "created_at",
	})

	// 发送GET请求
	resp, err := req.Get("https://jsonplaceholder.typicode.com/posts")
	if err != nil {
		logger.Error("GET请求失败", zap.Error(err))
		return fmt.Errorf("GET请求失败: %w", err)
	}

	// 检查响应状态码
	if resp.StatusCode() != 200 {
		logger.Error("GET请求返回非200状态码",
			zap.Int("status_code", resp.StatusCode()),
			zap.String("response", string(resp.Body())))
		return fmt.Errorf("GET请求返回非200状态码: %d", resp.StatusCode())
	}

	// 处理响应数据
	logger.Info("GET请求成功", zap.Int("status_code", resp.StatusCode()))
	logger.Debug("响应内容", zap.String("body", string(resp.Body())))

	return nil
}

// CreateExampleData 示例：发送POST请求
func (s *HTTPClientExample) CreateExampleData() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 获取resty客户端实例
	client := httpclient.GetClient()

	// 准备请求
	req := client.R().SetContext(ctx)

	// 设置头部
	req.SetHeaders(map[string]string{
		"X-API-Key": "example-route-key",
	})

	// 请求体
	requestBody := map[string]interface{}{
		"title":  "测试标题",
		"body":   "测试内容",
		"userId": 1,
	}

	// 设置请求体
	req.SetBody(requestBody)

	// 发送POST请求
	resp, err := req.Post("https://jsonplaceholder.typicode.com/posts")
	if err != nil {
		logger.Error("POST请求失败", zap.Error(err))
		return fmt.Errorf("POST请求失败: %w", err)
	}

	// 检查响应状态码
	if resp.StatusCode() != 201 {
		logger.Error("POST请求返回非201状态码",
			zap.Int("status_code", resp.StatusCode()),
			zap.String("response", string(resp.Body())))
		return fmt.Errorf("POST请求返回非201状态码: %d", resp.StatusCode())
	}

	// 解析响应JSON
	var exampleResp ExampleResponse
	if err := json.Unmarshal(resp.Body(), &exampleResp); err != nil {
		logger.Error("解析响应JSON失败", zap.Error(err))
		return fmt.Errorf("解析响应JSON失败: %w", err)
	}

	logger.Info("POST请求成功", zap.Int("status_code", resp.StatusCode()))
	logger.Debug("创建成功的数据", zap.Any("data", exampleResp))

	return nil
}

// UpdateExampleData 示例：发送PUT请求
func (s *HTTPClientExample) UpdateExampleData(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 获取resty客户端实例
	client := httpclient.GetClient()

	url := fmt.Sprintf("https://jsonplaceholder.typicode.com/posts/%d", id)

	// 准备请求
	req := client.R().SetContext(ctx)

	// 准备请求体
	requestBody := map[string]interface{}{
		"title":  "更新后的标题",
		"body":   "更新后的内容",
		"userId": 1,
	}

	// 设置请求体
	req.SetBody(requestBody)

	// 发送PUT请求
	resp, err := req.Put(url)
	if err != nil {
		logger.Error("PUT请求失败", zap.Error(err))
		return fmt.Errorf("PUT请求失败: %w", err)
	}

	logger.Info("PUT请求成功",
		zap.Int("status_code", resp.StatusCode()),
		zap.Int("id", id))

	return nil
}

// DeleteExampleData 示例：发送DELETE请求
func (s *HTTPClientExample) DeleteExampleData(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 获取resty客户端实例
	client := httpclient.GetClient()

	url := fmt.Sprintf("https://jsonplaceholder.typicode.com/posts/%d", id)

	// 准备请求
	req := client.R().SetContext(ctx)

	// 发送DELETE请求
	resp, err := req.Delete(url)
	if err != nil {
		logger.Error("DELETE请求失败", zap.Error(err))
		return fmt.Errorf("DELETE请求失败: %w", err)
	}

	logger.Info("DELETE请求成功",
		zap.Int("status_code", resp.StatusCode()),
		zap.Int("id", id))

	return nil
}

// SubmitForm 示例：提交表单数据
func (s *HTTPClientExample) SubmitForm() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 获取resty客户端实例
	client := httpclient.GetClient()

	// 准备请求
	req := client.R().SetContext(ctx)

	// 设置Content-Type为表单类型
	req.SetHeader("Content-Type", "application/x-www-form-urlencoded")

	// 表单数据
	formData := map[string]string{
		"username": "testuser",
		"password": "password123",
		"email":    "test@example.com",
	}

	// 设置表单数据
	req.SetFormData(formData)

	// 发送POST请求
	resp, err := req.Post("https://httpbin.org/post")
	if err != nil {
		logger.Error("表单提交失败", zap.Error(err))
		return fmt.Errorf("表单提交失败: %w", err)
	}

	logger.Info("表单提交成功", zap.Int("status_code", resp.StatusCode()))

	return nil
}

// DownloadSampleFile 示例：下载文件
func (s *HTTPClientExample) DownloadSampleFile(filePath string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 获取resty客户端实例
	client := httpclient.GetClient()

	// 准备请求
	req := client.R().SetContext(ctx)

	// 设置输出文件路径
	req.SetOutput(filePath)

	// 发送GET请求下载文件
	resp, err := req.Get("https://httpbin.org/image/jpeg")
	if err != nil {
		logger.Error("文件下载失败", zap.Error(err))
		return fmt.Errorf("文件下载失败: %w", err)
	}

	if resp.StatusCode() != 200 {
		logger.Error("文件下载失败",
			zap.Int("status_code", resp.StatusCode()),
			zap.String("file_path", filePath))
		return fmt.Errorf("文件下载失败，状态码: %d", resp.StatusCode())
	}

	logger.Info("文件下载成功", zap.String("file_path", filePath))

	return nil
}
