package main

import (
	"flag"

	"gozerosample/mq/delay/spec11consumer/internal"
)

// 本文件是 Beanstalkd consumer 进程入口。
// 入口保持最小化，只解析参数并调用 internal.RunDelayConsumer。
func main() {
	var configFile = flag.String("f", "mq/delay/spec11consumer/etc/spec11-delay-consumer.yaml", "the config file")
	flag.Parse()
	//启动消费者
	internal.RunDelayConsumer(*configFile)
}
