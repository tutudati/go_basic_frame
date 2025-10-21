package mongodb

import (
	"fmt"
	"sync"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"tcloud_server/pkg/logger"
)

var (
	instance *Client
	once     sync.Once
)

// Init 初始化MongoDB连接（单例模式）
func Init(config Config) error {
	var err error
	once.Do(func() {
		client, e := NewClient(config)
		if e != nil {
			err = e
			return
		}
		instance = client
		logger.Info("MongoDB connected successfully")
	})
	return err
}

// GetInstance 获取MongoDB客户端实例
func GetInstance() *Client {
	return instance
}

// GetInstanceOrError 获取MongoDB客户端实例，如果未初始化则返回错误
func GetInstanceOrError() (*Client, error) {
	if instance == nil {
		err := fmt.Errorf("MongoDB client not initialized")
		logger.Error("MongoDB client not initialized")
		return nil, err
	}
	return instance, nil
}

// IsInitialized 检查是否已初始化
func IsInitialized() bool {
	return instance != nil
}

// CloseInstance 关闭MongoDB连接
func CloseInstance() error {
	if instance != nil {
		err := instance.Close()
		if err != nil {
			logger.Error("Failed to close MongoDB connection")
			return err
		}
		logger.Info("MongoDB connection closed successfully")
		instance = nil
		// 重置once以允许重新初始化
		var resetOnce sync.Once
		once = resetOnce
	}
	return nil
}

// InsertOne 插入单个文档（便捷方法）
func InsertOne(collectionName string, document interface{}) (*mongo.InsertOneResult, error) {
	client, err := GetInstanceOrError()
	if err != nil {
		return nil, err
	}
	return client.InsertOne(collectionName, document)
}

// FindOne 查找单个文档（便捷方法）
func FindOne(collectionName string, filter interface{}, result interface{}) error {
	client, err := GetInstanceOrError()
	if err != nil {
		return err
	}
	return client.FindOne(collectionName, filter, result)
}

// FindByID 通过ID查找（便捷方法）
func FindByID(collectionName string, id interface{}, result interface{}) error {
	client, err := GetInstanceOrError()
	if err != nil {
		return err
	}
	return client.FindByID(collectionName, id, result)
}

// Find 查找多个文档（便捷方法）
func Find(collectionName string, filter interface{}, results interface{}) error {
	client, err := GetInstanceOrError()
	if err != nil {
		return err
	}
	return client.Find(collectionName, filter, results)
}

// UpdateOne 更新单个文档（便捷方法）
func UpdateOne(collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	client, err := GetInstanceOrError()
	if err != nil {
		return nil, err
	}
	return client.UpdateOne(collectionName, filter, update)
}

// DeleteOne 删除单个文档（便捷方法）
func DeleteOne(collectionName string, filter interface{}) (*mongo.DeleteResult, error) {
	client, err := GetInstanceOrError()
	if err != nil {
		return nil, err
	}
	return client.DeleteOne(collectionName, filter)
}

// Count 统计文档数量（便捷方法）
func Count(collectionName string, filter interface{}) (int64, error) {
	client, err := GetInstanceOrError()
	if err != nil {
		return 0, err
	}
	return client.Count(collectionName, filter)
}

// GetDB 获取MongoDB数据库实例（便捷方法）
func GetDB() (*mongo.Database, error) {
	client, err := GetInstanceOrError()
	if err != nil {
		return nil, err
	}
	return client.GetDB(), nil
}

// GetCollection 获取集合（便捷方法）
func GetCollection(collectionName string) *mongo.Collection {
	return GetInstance().GetCollection(collectionName)
}

// CreateIndex 创建索引（便捷方法）
func CreateIndex(collectionName string, keys interface{}, opts *options.IndexOptions) (string, error) {
	return GetInstance().CreateIndex(collectionName, keys, opts)
}

// ListCollections 列出所有集合（便捷方法）
func ListCollections() ([]string, error) {
	return GetInstance().ListCollections()
}