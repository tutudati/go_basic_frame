package rabbitmq

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
)

// ExampleMessage 示例消息结构体
type ExampleMessage struct {
	ID      string    `json:"id"`
	Content string    `json:"content"`
	Time    time.Time `json:"time"`
}

// ExampleUsage 展示如何使用RabbitMQ服务
func ExampleUsage() {
	// 1. 初始化RabbitMQ服务（通常在应用启动时调用一次）
	// 从全局配置初始化
	if err := InitFromGlobalConfig(); err != nil {
		log.Fatalf("Failed to initialize RabbitMQ: %v", err)
	}

	// 或者使用自定义配置初始化
	/*
	cfg := &RabbitMQConfig{
		Addr:        "localhost",
		Port:        5672,
		Username:    "guest",
		Password:    "guest",
		VirtualHost: "/",
		Timeout:     5 * time.Second,
		RetryCount:  3,
	}
	if err := Init(cfg); err != nil {
		log.Fatalf("Failed to initialize RabbitMQ: %v", err)
	}
	*/

	// 2. 获取RabbitMQ实例
	rmq := GetInstance()

	// 3. 声明交换机
	exchangeName := "example_exchange"
	if err := rmq.DeclareExchange(exchangeName, "direct", true, false, false, false, nil); err != nil {
		log.Printf("Failed to declare exchange: %v", err)
		return
	}

	// 4. 声明队列
	queueName := "example_queue"
	if _, err := rmq.DeclareQueue(queueName, true, false, false, false, nil); err != nil {
		log.Printf("Failed to declare queue: %v", err)
		return
	}

	// 5. 绑定队列到交换机
	routingKey := "example.routing.key"
	if err := rmq.BindQueue(queueName, routingKey, exchangeName, false, nil); err != nil {
		log.Printf("Failed to bind queue: %v", err)
		return
	}

	// 6. 发布消息示例
	message := ExampleMessage{
		ID:      "123",
		Content: "Hello, RabbitMQ!",
		Time:    time.Now(),
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	if err := rmq.PublishJSON(exchangeName, routingKey, messageBytes); err != nil {
		log.Printf("Failed to publish message: %v", err)
		return
	}
	log.Printf("Message published successfully")

	// 7. 消费消息示例（通常在单独的goroutine中运行）
	go func() {
		msgs, err := rmq.Consume(queueName, "example_consumer", false, false, false, false, nil)
		if err != nil {
			log.Printf("Failed to start consumer: %v", err)
			return
		}

		for msg := range msgs {
			// 解析消息
			var receivedMsg ExampleMessage
			if err := json.Unmarshal(msg.Body, &receivedMsg); err != nil {
				log.Printf("Failed to unmarshal message: %v", err)
				msg.Nack(false, false)
				continue
			}

			fmt.Printf("Received message: ID=%s, Content=%s, Time=%v\n", 
				receivedMsg.ID, receivedMsg.Content, receivedMsg.Time)

			// 确认消息处理完成
			msg.Ack(false)
		}
	}()

	// 8. 应用退出时关闭连接
	// defer CloseInstance()
}

// PublishExample 简化的发布消息示例
func PublishExample(exchange, routingKey string, data interface{}) error {
	rmq := GetInstance()

	// 序列化数据
	messageBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	// 发布消息
	return rmq.PublishJSON(exchange, routingKey, messageBytes)
}

// SubscribeExample 简化的订阅消息示例
func SubscribeExample(queue, consumer string, handler func([]byte) error) error {
	rmq := GetInstance()

	// 开始消费
	msgs, err := rmq.Consume(queue, consumer, false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to start consumer: %w", err)
	}

	// 处理消息
	go func() {
		for msg := range msgs {
			err := handler(msg.Body)
			if err != nil {
				log.Printf("Error handling message: %v", err)
				msg.Nack(false, false)
				continue
			}
			msg.Ack(false)
		}
	}()

	return nil
}