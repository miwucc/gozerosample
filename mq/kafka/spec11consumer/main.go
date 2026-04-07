package main

import (
	"flag"

	"gozerosample/mq/kafka/spec11consumer/internal"
)

// 本文件是 Kafka consumer 进程入口。
// 入口只负责解析配置路径并启动 internal.RunKafkaConsumer，保持 main 包简洁。
func main() {
	var configFile = flag.String("f", "mq/kafka/spec11consumer/etc/spec11-kafka-consumer.yaml", "the config file")
	flag.Parse()

	internal.RunKafkaConsumer(*configFile)
}
