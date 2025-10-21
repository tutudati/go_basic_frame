package mongodb

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Config MongoDB配置结构体
type Config struct {
	URI      string `json:"uri" yaml:"uri"`              // MongoDB连接URI
	Host     string `json:"host" yaml:"host"`            // MongoDB主机地址
	Port     int    `json:"port" yaml:"port"`            // MongoDB端口
	Username string `json:"username" yaml:"username"`    // 用户名
	Password string `json:"password" yaml:"password"`    // 密码
	Database string `json:"database" yaml:"database"`    // 数据库名称
	Timeout  int    `json:"timeout" yaml:"timeout"`      // 连接超时时间（秒）
	PoolSize int    `json:"pool_size" yaml:"pool_size"`  // 连接池大小
}

// Client MongoDB客户端结构体
type Client struct {
	client     *mongo.Client
	db         *mongo.Database
	config     Config
	ctx        context.Context
	cancelFunc context.CancelFunc
}

// NewClient 创建新的MongoDB客户端
func NewClient(config Config) (*Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(config.Timeout)*time.Second)
	defer cancel()

	// 如果提供了URI，则使用URI连接
	uri := config.URI
	if uri == "" {
		// 构建连接URI
		uri = fmt.Sprintf("mongodb://%s:%d/%s", config.Host, config.Port, config.Database)
		// 如果提供了用户名和密码，则添加认证信息
		if config.Username != "" && config.Password != "" {
			uri = fmt.Sprintf("mongodb://%s:%s@%s:%d/%s", 
				config.Username, config.Password, config.Host, config.Port, config.Database)
		}
	}

	// 设置连接选项
	clientOptions := options.Client().ApplyURI(uri)
	if config.PoolSize > 0 {
		clientOptions.SetMaxPoolSize(uint64(config.PoolSize))
	}

	// 连接MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// 验证连接
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	// 获取数据库实例
	db := client.Database(config.Database)

	// 创建客户端实例
	clientCtx, clientCancel := context.WithCancel(context.Background())

	return &Client{
		client:     client,
		db:         db,
		config:     config,
		ctx:        clientCtx,
		cancelFunc: clientCancel,
	}, nil
}

// Close 关闭MongoDB连接
func (c *Client) Close() error {
	c.cancelFunc()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.client.Disconnect(ctx)
}

// GetClient 获取原始的mongo.Client实例
func (c *Client) GetClient() *mongo.Client {
	return c.client
}

// GetDB 获取mongo.Database实例
func (c *Client) GetDB() *mongo.Database {
	return c.db
}

// GetCollection 获取集合
func (c *Client) GetCollection(collectionName string) *mongo.Collection {
	return c.db.Collection(collectionName)
}

// InsertOne 插入单个文档
func (c *Client) InsertOne(collectionName string, document interface{}) (*mongo.InsertOneResult, error) {
	collection := c.GetCollection(collectionName)
	return collection.InsertOne(c.ctx, document)
}

// InsertMany 插入多个文档
func (c *Client) InsertMany(collectionName string, documents []interface{}) (*mongo.InsertManyResult, error) {
	collection := c.GetCollection(collectionName)
	return collection.InsertMany(c.ctx, documents)
}

// FindOne 查找单个文档
func (c *Client) FindOne(collectionName string, filter interface{}, result interface{}) error {
	collection := c.GetCollection(collectionName)
	return collection.FindOne(c.ctx, filter).Decode(result)
}

// FindByID 通过ID查找单个文档
func (c *Client) FindByID(collectionName string, id interface{}, result interface{}) error {
	collection := c.GetCollection(collectionName)
	filter := bson.M{"_id": id}
	return collection.FindOne(c.ctx, filter).Decode(result)
}

// Find 查找多个文档
func (c *Client) Find(collectionName string, filter interface{}, results interface{}) error {
	collection := c.GetCollection(collectionName)
	cursor, err := collection.Find(c.ctx, filter)
	if err != nil {
		return err
	}
	defer cursor.Close(c.ctx)
	return cursor.All(c.ctx, results)
}

// FindWithOptions 带选项的查找
func (c *Client) FindWithOptions(collectionName string, filter interface{}, opts *options.FindOptions, results interface{}) error {
	collection := c.GetCollection(collectionName)
	cursor, err := collection.Find(c.ctx, filter, opts)
	if err != nil {
		return err
	}
	defer cursor.Close(c.ctx)
	return cursor.All(c.ctx, results)
}

// UpdateOne 更新单个文档
func (c *Client) UpdateOne(collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	collection := c.GetCollection(collectionName)
	return collection.UpdateOne(c.ctx, filter, update)
}

// UpdateMany 更新多个文档
func (c *Client) UpdateMany(collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	collection := c.GetCollection(collectionName)
	return collection.UpdateMany(c.ctx, filter, update)
}

// DeleteOne 删除单个文档
func (c *Client) DeleteOne(collectionName string, filter interface{}) (*mongo.DeleteResult, error) {
	collection := c.GetCollection(collectionName)
	return collection.DeleteOne(c.ctx, filter)
}

// DeleteMany 删除多个文档
func (c *Client) DeleteMany(collectionName string, filter interface{}) (*mongo.DeleteResult, error) {
	collection := c.GetCollection(collectionName)
	return collection.DeleteMany(c.ctx, filter)
}

// Count 统计文档数量
func (c *Client) Count(collectionName string, filter interface{}) (int64, error) {
	collection := c.GetCollection(collectionName)
	return collection.CountDocuments(c.ctx, filter)
}

// Aggregate 聚合查询
func (c *Client) Aggregate(collectionName string, pipeline interface{}, results interface{}) error {
	collection := c.GetCollection(collectionName)
	cursor, err := collection.Aggregate(c.ctx, pipeline)
	if err != nil {
		return err
	}
	defer cursor.Close(c.ctx)
	return cursor.All(c.ctx, results)
}

// CreateIndex 创建索引
func (c *Client) CreateIndex(collectionName string, keys interface{}, options *options.IndexOptions) (string, error) {
	collection := c.GetCollection(collectionName)
	indexModel := mongo.IndexModel{
		Keys:    keys,
		Options: options,
	}
	return collection.Indexes().CreateOne(c.ctx, indexModel)
}

// CreateIndexes 创建多个索引
func (c *Client) CreateIndexes(collectionName string, indexes []mongo.IndexModel) ([]string, error) {
	collection := c.GetCollection(collectionName)
	return collection.Indexes().CreateMany(c.ctx, indexes)
}

// DropCollection 删除集合
func (c *Client) DropCollection(collectionName string) error {
	collection := c.GetCollection(collectionName)
	return collection.Drop(c.ctx)
}

// ListCollections 列出所有集合
func (c *Client) ListCollections() ([]string, error) {
	collections, err := c.db.ListCollectionNames(c.ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	return collections, nil
}