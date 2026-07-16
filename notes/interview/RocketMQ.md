## RocketMQ
<span style="color:#007acc;">应用场景</span>：异步解耦、流量削峰、分布式事务、最终一致性、日志收集、事件驱动架构；Java后端主流消息中间件。

### 核心组件
1. **Producer 生产者**：发送消息，支持同步/异步/单向发送。
2. **Consumer 消费者**：消费消息，分为**Push推模式、Pull拉模式**。
3. **NameServer**：轻量级注册中心；存储Topic路由信息，无状态集群；Broker定时上报路由，生产者/消费者从NameServer拉取路由。
4. **Broker**：消息存储节点；分为Master/Slave主从架构。
    - Master：可读写；
    - Slave：只读，负责数据备份、分担读请求。

### 核心基础概念
- **Topic**：消息一级分类，业务区分（订单Topic、支付Topic）。
- **Message Queue（队列）**：Topic内部分片，消息实际存储单元；并发吞吐依托队列数量。
- **Tag**：消息二级过滤标签，同一Topic内区分不同业务消息。
- **Message Key**：业务唯一标识，方便消息追溯查询。
- **Offset**：消息在Queue内的顺序编号，消费位点。
- **ConsumerGroup 消费组**：一组消费者实例；同一个消费组共享消费位点。

### 消息发送模式
1. **同步发送 Sync**
等待Broker返回确认结果；可靠性最高，适合支付订单等强可靠场景。
2. **异步发送 Async**
回调接收发送结果；高吞吐，适合允许异步响应业务。
3. **单向发送 OneWay**
不等待响应，不关心发送结果；极致吞吐，日志采集场景。

### 消息类型
1. **普通消息**：默认，无顺序要求。
2. **顺序消息**
全局顺序 / 分区顺序；保证同一个队列内消息FIFO；
⚠️ 顺序消息会降低并发，慎用。
3. **延时消息**
发送时指定延时等级，消息不会立即投递，到期后可见；支持固定延时档位，不支持任意时间。
4. **事务消息**
实现分布式事务（半消息机制+回查），保证本地事务与消息发送原子性。
5. **批量消息**
多条消息打包发送，减少网络IO，提升吞吐；单批报文不超过4MB。

### 消费模式
#### 1. 消费集群模式（Clustering，默认）
同一个消费组内多条实例，消息**负载均衡**，一条消息只会被组内一个实例消费。

#### 2. 广播模式（Broadcasting）
同一个消费组所有实例**全部接收同一条消息**；
⚠️ 广播模式不支持重试，消费失败消息直接丢失。

### 消息可靠性机制
1. **持久化**
消息写入CommitLog磁盘文件，同步刷盘/异步刷盘；支持宕机不丢消息。
2. **消息重试**
集群模式下消费异常，消息进入重试队列，按延时阶梯重试；超过最大重试次数进入死信队列DLQ。
3. **死信队列 DLQ**
多次重试仍然消费失败，消息转移至死信Topic；人工排查处理。
4. **主从复制**
Broker Master同步数据到Slave，Master宕机可切换Slave提供服务。

### 存储模型（重点 Java 面试）
RocketMQ三大文件：
1. **CommitLog**：所有Topic消息统一顺序写入，真正存储消息实体；**顺序写磁盘，性能极高**。
2. **ConsumeQueue**：逻辑消费队列；CommitLog索引，存储offset、消息长度、tag哈希；消费者读消息先查ConsumeQueue。
3. **IndexFile**：索引文件，根据MessageKey快速检索消息。

> 设计优势：所有消息追加写入同一个CommitLog，充分利用磁盘顺序写，避免随机IO。

### 零拷贝落地
RocketMQ 使用 **mmap（内存映射）** 操作CommitLog文件；
减少内核态、用户态之间数据拷贝，提升消息读写性能。

### 负载均衡机制
- 生产者：发送消息轮询投递到Topic下各个MessageQueue。
- 消费者：客户端主动负载均衡；定时分配Queue给当前消费者实例。

### Java 简单示例
#### 同步生产者
```java
DefaultMQProducer producer = new DefaultMQProducer("producer_group");
producer.setNamesrvAddr("127.0.0.1:9876");
producer.start();

Message msg = new Message("order_topic", "pay_tag", "订单消息内容".getBytes(StandardCharsets.UTF_8));
SendResult result = producer.send(msg);
System.out.println("发送结果：" + result.getSendStatus());
producer.shutdown();DefaultMQPushConsumer consumer = new DefaultMQPushConsumer("consumer_group");
consumer.setNamesrvAddr("127.0.0.1:9876");
consumer.subscribe("order_topic", "*");

consumer.registerMessageListener((MessageListenerConcurrently) (msgs, context) -> {
    for (MessageExt msg : msgs) {
        System.out.println("收到消息：" + new String(msg.getBody()));
    }
    // 返回CONSUME_SUCCESS代表消费成功
    return ConsumeConcurrentlyStatus.CONSUME_SUCCESS;
});
consumer.start();
```