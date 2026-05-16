package services

import (
	"encoding/json"
	"log"

	"provincial-eval-system/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

var MQConn *amqp.Connection
var MQChannel *amqp.Channel

func InitMQ(cfg *config.Config) {
	var err error
	MQConn, err = amqp.Dial(cfg.MQ.URL)
	if err != nil {
		log.Println("警告: RabbitMQ连接失败，消息队列功能不可用:", err)
		return
	}
	MQChannel, err = MQConn.Channel()
	if err != nil {
		log.Println("警告: 创建通道失败:", err)
		return
	}
	// 声明队列
	declareQueue("evaluation_submit")
	declareQueue("export_task")
	declareQueue("audit_notify")
	declareQueue("graduate_generate")
}

func declareQueue(name string) {
	if MQChannel == nil {
		return
	}
	MQChannel.QueueDeclare(name, true, false, false, false, nil)
}

func PublishMessage(queue string, data interface{}) error {
	if MQChannel == nil {
		return nil
	}
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return MQChannel.Publish("", queue, false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}

func ConsumeMessage(queue string, handler func([]byte)) {
	if MQChannel == nil {
		return
	}
	msgs, err := MQChannel.Consume(queue, "", false, false, false, false, nil)
	if err != nil {
		log.Println("消费消息失败:", err)
		return
	}
	go func() {
		for msg := range msgs {
			handler(msg.Body)
			msg.Ack(false)
		}
	}()
}
