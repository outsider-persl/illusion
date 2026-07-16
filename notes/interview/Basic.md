## 菱形继承问题
C++ 中的多重继承可能导致菱形继承问题，即一个类同时继承自两个父类，而这两个父类又继承自同一个祖先类，导致数据成员和成员函数的二义性。
菱形继承图
```mermaid
classDiagram
    class A {
        +int data
    }
    class B {
        +int data
    }
    class C {
        +int data
    }
    A <|-- B
    A <|-- C
    B <|-- D
    C <|-- D
```
在上图中，类 D 同时继承自 B 和 C，而 B 和 C 都继承自 A。这就导致 D 中存在两个 data 成员，无法确定访问哪个 data 成员，造成二义性问题。

C++ 通过 `虚继承（virtual inheritance)` 来解决菱形继承问题，确保只有一个 A 的实例被创建，避免二义性.
```C++
class A {
public:
    int data;
};
class B : virtual public A {
};
class C : virtual public A {
};
class D : public B, public C {
};
```
在上述代码中，B 和 C 都使用 `virtual` 关键字继承 A，这样在 D 中只有一个 A 的实例，解决了菱形继承问题.

## 精度缺失 & BigDecimal

<span style="color:#007acc;">应用场景</span>：金融、科学计算等对精度要求较高的场景，避免使用 `double` 和 `float` 进行小数运算。

**进度缺失原因**：计算机只能存储二进制，而某些十进制小数（如0.1）在二进制中是无限循环的，无法精确表示。这导致了在使用 `double` 或 `float` 进行计算时出现精度缺失问题。
0.1 转换二进制的运算规则（**乘2取整法**）：  
`0.1 * 2 = 0.2 取整0`  
`0.2 * 2 = 0.4 取整0`  
`0.4 * 2 = 0.8 取整0`  
`0.8 * 2 = 1.6 取整1`  
`0.6 * 2 = 1.2 取整1`  
`0.2 * 2 = 0.4 取整0`  
`0.4 * 2 = 0.8 取整0`  
...

0.1 的二进制表示为：`0.000110011001100...`（无限循环）  
因此，<span style="color:#F53F3F">0.1 在计算机中无法精确表示，导致精度缺失问题。</span>

**BigDecimal底层原理**：  
`BigDecimal` 使用一个整数（BigInteger）和一个小数位数（scale）来表示一个十进制数。它通过将小数部分转换为整数来避免二进制表示的精度问题。

**BigDecimal使用示例**：
```java
BigDecimal a = new BigDecimal("0.1");
BigDecimal b = new BigDecimal("0.2");
BigDecimal sum = a.add(b);
System.out.println(sum); // 输出 0.3

// 使用 compareTo 方法比较数值大小，避免 equals 方法的 scale 影响
assert sum.compareTo(new BigDecimal("0.30")) == 0; // true
assert sum.equals(new BigDecimal("0.30")) == false; // false
```

## ArrayList
- `底层实现`：动态数组，无参构造默认空数组，第一次 add 才初始化容量为 10；后续按 1.5 倍扩容
- `扩容机制`： 当 `size == 容量` 时触发;
      `newCapacity = oldCapacity + (oldCapacity >> 1)`。
      
`执行流程`
1. `add(E e)`：先判断是否需要扩容 → 够则 grow() → 尾插（O (1)）。
2. `get(int index)`：直接下标访问 → O(1)。
3. `remove(int index)`：后面元素整体前移 → O(n)。

## HashMap
- `底层实现`：**数组 + 链表 + 红黑树**；默认容量 **16**，负载因子 **0.75**。
- `哈希冲突`：桶位冲突时用链表存储。
- `树化机制（JDK1.8）`：两个条件同时满足才转红黑树：
链表长度 > 8
数组容量 ≥ 64
（否则只扩容，不树化）
- `扩容机制`：当 size > 容量 × 0.75 时，扩容为 2 倍，并重新哈希分布。

`执行流程`
1. `put(K key, V value)`：
计算 hash → 定位桶位 (n-1)&hash
无冲突直接放；有冲突走链表 / 红黑树
链表太长且容量够 → 树化
达到负载因子 → 扩容
1. `get(Object key)`：
算 hash 定位桶 → 链表 / 红黑树遍历匹配 key → 返回 value。
1. `remove(Object key)`：
定位桶 → 链表 / 红黑树找到节点并删除
***红黑树节点数 ≤ 6 → 退化为链表***。

## 红黑树
红黑树是一种自平衡二叉搜索树，保证基本操作（插入、删除、查找）的时间复杂度为 O(log n)。
- `性质`：
1. 每个节点要么是红色，要么是黑色。
2. 根节点是黑色。
3. 每个叶子节点（NIL节点）是黑色。
4. 如果一个节点是红色的，则它的两个子节点都是黑色的。
5. 从任一节点到其每个叶子节点的所有路径都包含相同数目的黑色节点。
- `平衡机制`：通过旋转和重新着色来保持树的平衡，确保基本操作（插入、删除、查找）的时间复杂度为 O(log n)。 

## String
 ```Java
 // String 是不可变类，底层使用 char 数组存储字符数据。
 public final class String
    implements java.io.Serializable, Comparable<String>, CharSequence,
               Constable, ConstantDesc 
```
为什么 String 要设计为不可变类？

因为String作为常用的字符串类型，设计为不可变可以带来以下好处：
1. 安全性：不可变对象在多线程环境下是线程安全的，不需要额外的同步措施。
2. 效率：不可变对象可以被共享，减少内存使用和垃圾回收开销。
3. 设计简洁：不可变对象的状态不会改变，代码更易于理解和维护。

`StringBuilder` 中`append()、insert()、delete() `等方法会修改原有字符数组，效率较高，适用于单线程环境；而 `StringBuffer` 是线程安全的，内部方法使用 synchronized 修饰，适用于多线程环境，但性能较低，多线程场景下推荐使用 `StringBuilder`，并通过外部同步机制保证线程安全。

## Zero-Copy

零拷贝（Zero-Copy）是一种计算机操作系统优化技术，核心目标是在数据传输过程中**避免CPU将数据从一个内存区域复制到另一个内存区域**，从而减少CPU的计算开销、内存带宽占用和上下文切换次数，显著提升I/O密集型应用的性能。它广泛应用于文件传输、网络通信、数据库、消息中间件等领域。

**组成**

1. **传统I/O数据传输路径**
   - 磁盘缓冲区（内核态）
   - 应用程序缓冲区（用户态）
   - Socket缓冲区（内核态）
   - 网卡缓冲区（硬件）

2. **零拷贝主要实现技术**
   - **内存映射（mmap+write）**：将文件直接映射到用户态地址空间
   - **sendfile系统调用**：Linux 2.1+支持，直接在内核缓冲区之间传输数据
   - **sendfile+DMA Gather**：Linux 2.4+支持，支持分散-聚集DMA传输
   - **splice系统调用**：Linux 2.6+支持，在两个文件描述符之间传输数据
   - **直接I/O（Direct I/O）**：绕过操作系统页缓存，直接与硬件交互
   - **用户态零拷贝**：DPDK、RDMA等技术，完全绕过内核协议栈

3. **Java中的零拷贝API**
   - `FileChannel.transferTo()`/`transferFrom()`：基于sendfile实现
   - `MappedByteBuffer`：基于mmap实现
   - `DirectByteBuffer`：堆外内存，避免JVM堆与内核之间的拷贝

4. **框架中的零拷贝实现**
   - Netty：CompositeByteBuf、FileRegion、堆外内存池
   - Kafka：使用sendfile实现消息的高效传输
   - RocketMQ：使用mmap+write实现消息存储和传输
   - Nginx：使用sendfile实现静态文件的高效分发

**主要核心**

1. **减少CPU数据拷贝次数**
   - 传统I/O需要4次数据拷贝：磁盘→内核缓冲区→用户缓冲区→Socket缓冲区→网卡
   - 零拷贝将拷贝次数减少到2次甚至1次，完全避免CPU参与数据拷贝

2. **减少上下文切换次数**
   - 传统I/O需要4次用户态与内核态的上下文切换
   - 零拷贝将上下文切换次数减少到2次

3. **利用DMA技术解放CPU**
   - DMA（直接内存访问）控制器负责硬件与内存之间的数据传输
   - CPU只需要初始化传输，不需要参与实际的数据拷贝过程

4. **避免不必要的数据缓存**
   - 直接在内核缓冲区之间传输数据，不需要在用户态缓存
   - 减少了内存的占用和GC的压力

5. **提高系统整体吞吐量**
   - 降低了CPU的计算开销，让CPU可以处理更多的业务逻辑
   - 减少了内存带宽的消耗，提高了系统的并发处理能力

### read + write
**流程**：
应用 read → 内核缓冲区 → 用户缓冲区 → 内核 socket 缓冲区 → 网卡
**拷贝**： 2 DMA + 2 CPU
**切换**： 4 次
```mermaid
sequenceDiagram
    participant App
    participant OS
    participant DMA
    participant Disk
    participant NetCard

    %% 1. 应用发起 read
    App->>OS: read() 【用户态→内核态】切换1
    %% 2. DMA读磁盘到内核缓冲区
    DMA->>Disk: 读数据
    Disk->>DMA: 返回数据
    DMA->>OS: 写入内核缓冲区【DMA拷贝1】
    %% 3. CPU拷贝到用户空间
    OS->>App: CPU拷贝到用户缓冲区【CPU拷贝1】
    App->>OS: read返回 【内核态→用户态】切换2

    %% 4. 应用发起 write
    App->>OS: write() 【用户态→内核态】切换3
    %% 5. CPU拷贝到socket缓冲区
    App->>OS: CPU拷贝到Socket缓冲区【CPU拷贝2】
    %% 6. DMA发送到网卡
    OS->>DMA: 准备发送
    DMA->>NetCard: 从Socket缓冲区发送【DMA拷贝2】
    OS->>App: write返回 【内核态→用户态】切换4
```

### mmap+write
**流程**：
应用 read → 内核缓冲区 → 用户缓冲区 → 内核 socket 缓冲区 → 网卡
**拷贝**： 2 DMA + 2 CPU
**切换**： 4 次
```mermaid
sequenceDiagram
    participant App
    participant OS
    participant DMA
    participant Disk
    participant NetCard

    %% 1. mmap 建立映射
    App->>OS: mmap() 【用户→内核】切换1
    OS->>App: 映射完成 返回 【内核→用户】切换2

    %% 2. DMA读磁盘
    App->>OS: read() 【用户→内核】切换3
    DMA->>Disk: 读数据
    Disk->>DMA: 数据
    DMA->>OS: 内核缓冲区【DMA拷贝1】
    OS->>App: 返回 【内核→用户】切换4

    %% 3. write 直接操作
    App->>OS: write() 【用户→内核】切换5
    %% CPU 拷贝一次
    OS->>OS: CPU拷贝到Socket缓冲区【CPU拷贝1】
    %% DMA 发送
    DMA->>NetCard: 发送数据【DMA拷贝2】
    OS->>App: 返回 【内核→用户】切换6
```

### sendfile + DMA Gather
真正零拷贝！
**拷贝**：2 DMA（含 Gather） + 0 CPU
**切换**：2 次
```mermaid
sequenceDiagram
    participant App
    participant OS
    participant DMA
    participant Disk
    participant NetCard

    %% 1. sendfile 调用
    App->>OS: sendfile() 【用户→内核】切换1

    %% 2. DMA 读磁盘到内核缓冲区
    DMA->>Disk: 读取数据
    Disk->>DMA: 数据
    DMA->>OS: 内核缓冲区【DMA拷贝1】

    %% 3. DMA Gather 聚合发送（无CPU拷贝）
    OS->>DMA: 传递描述符(地址+长度)
    DMA->>NetCard: DMA Gather 直接发送【DMA拷贝2】

    %% 4. 返回
    OS->>App: 完成返回 【内核→用户】切换2
```

### Direct I/O
**流程**：
应用直接和磁盘 / 网卡交互，完全跳过内核缓冲区
**拷贝**：2 DMA + 0 CPU
**切换**：2 次
```mermaid
sequenceDiagram
    participant App
    participant DMA
    participant Disk
    participant NetCard

    %% Direct IO 读
    App->>DMA: 直接IO读 【用户→内核】切换1
    DMA->>Disk: 读取数据
    Disk->>DMA: 数据
    DMA->>App: 写入应用缓冲区【DMA拷贝1】
    %% 内核返回
    DMA->>App: 完成 【内核→用户】切换2

    %% Direct IO 发送
    App->>DMA: 直接IO写 【用户→内核】切换3
    DMA->>NetCard: 直接发送【DMA拷贝2】
    DMA->>App: 完成 【内核→用户】切换4
```