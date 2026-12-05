# RAG 文档切分可视化样例

> 由 `app/aigc/rag` 的自适应切分生成，MaxTokens=60，用于人工校验切分质量。

## sample.md（4 块）

- **#1** type=`paragraph` tokens=22 atomic=false path=`第1章 平台介绍` line=3-3 page=0-0 parent=`e3d7cf272ca61b0a31f8e44f`
  - metadata: `map[contentType:paragraph lineEnd:3 lineStart:3 parentId:e3d7cf272ca61b0a31f8e44f section:第1章 平台介绍 sectionPath:第1章 平台介绍 seq:1 source:sample.md tokens:22]`
  ~~~text
# 第1章 平台介绍
  
  天机学堂是一个在线教育平台。
  ~~~
- **#2** type=`paragraph` tokens=25 atomic=false path=`第1章 平台介绍 > 1.1 售后政策` line=7-7 page=0-0 parent=`d103633afce6898ffc84f1f9`
  - metadata: `map[contentType:paragraph lineEnd:7 lineStart:7 parentId:d103633afce6898ffc84f1f9 section:1.1 售后政策 sectionPath:第1章 平台介绍 > 1.1 售后政策 seq:2 source:sample.md tokens:25]`
  ~~~text
# 第1章 平台介绍
  ## 1.1 售后政策
  
  支持 7 天无理由退款。
  ~~~
- **#3** type=`code` tokens=28 atomic=true path=`第1章 平台介绍 > 1.1 售后政策` line=9-13 page=0-0 parent=`d103633afce6898ffc84f1f9`
  - metadata: `map[contentType:code lineEnd:13 lineStart:9 parentId:d103633afce6898ffc84f1f9 section:1.1 售后政策 sectionPath:第1章 平台介绍 > 1.1 售后政策 seq:3 source:sample.md tokens:28]`
  ~~~text
# 第1章 平台介绍
  ## 1.1 售后政策
  
  ```go
  func refund() bool {
  	return true
  }
  ```
  ~~~
- **#4** type=`table` tokens=35 atomic=true path=`第1章 平台介绍 > 1.1 售后政策` line=15-18 page=0-0 parent=`d103633afce6898ffc84f1f9`
  - metadata: `map[contentType:table lineEnd:18 lineStart:15 parentId:d103633afce6898ffc84f1f9 section:1.1 售后政策 sectionPath:第1章 平台介绍 > 1.1 售后政策 seq:4 source:sample.md tokens:35]`
  ~~~text
# 第1章 平台介绍
  ## 1.1 售后政策
  
  | 场景 | 规则 |
  |---|---|
  | 未学习 | 可退 |
  | 已学习 | 按比例退 |
  ~~~

## sample.txt（2 块）

- **#1** type=`paragraph` tokens=22 atomic=false path=`第一章 平台介绍` line=3-3 page=0-0 parent=`6116626c0bd1aaa47edf8089`
  - metadata: `map[contentType:paragraph lineEnd:3 lineStart:3 parentId:6116626c0bd1aaa47edf8089 section:第一章 平台介绍 sectionPath:第一章 平台介绍 seq:1 source:sample.txt tokens:22]`
  ~~~text
第一章 平台介绍
  
  天机学堂是一个在线教育平台。
  ~~~
- **#2** type=`paragraph` tokens=17 atomic=false path=`1.1 售后政策` line=7-7 page=0-0 parent=`05c7292e384808088a4189c8`
  - metadata: `map[contentType:paragraph lineEnd:7 lineStart:7 parentId:05c7292e384808088a4189c8 section:1.1 售后政策 sectionPath:1.1 售后政策 seq:2 source:sample.txt tokens:17]`
  ~~~text
1.1 售后政策
  
  支持 7 天无理由退款。
  ~~~

## sample.html（2 块）

- **#1** type=`paragraph` tokens=19 atomic=false path=`平台介绍` line=3-3 page=0-0 parent=`c84d042198e4da2cea3eca3c`
  - metadata: `map[contentType:paragraph lineEnd:3 lineStart:3 parentId:c84d042198e4da2cea3eca3c section:平台介绍 sectionPath:平台介绍 seq:1 source:sample.html tokens:19]`
  ~~~text
# 平台介绍
  
  天机学堂是一个在线教育平台。
  ~~~
- **#2** type=`table` tokens=16 atomic=true path=`平台介绍` line=5-6 page=0-0 parent=`c84d042198e4da2cea3eca3c`
  - metadata: `map[contentType:table lineEnd:6 lineStart:5 parentId:c84d042198e4da2cea3eca3c section:平台介绍 sectionPath:平台介绍 seq:2 source:sample.html tokens:16]`
  ~~~text
# 平台介绍
  
  | 场景 | 规则 |
  | 未学习 | 可退 |
  ~~~

## sample.go（2 块）

- **#1** type=`code` tokens=18 atomic=false path=`Refund` line=3-6 page=0-0 parent=`89ccf62dc11af9b275325b21`
  - metadata: `map[contentType:code lineEnd:6 lineStart:3 package:demo parentId:89ccf62dc11af9b275325b21 section:Refund sectionPath:Refund seq:1 source:sample.go tokens:18]`
  ~~~text
// Refund 判断是否可退。
  func Refund() bool {
  	return true
  }
  ~~~
- **#2** type=`code` tokens=9 atomic=false path=`Pay` line=8-10 page=0-0 parent=`69de7ceac37024b32127b2da`
  - metadata: `map[contentType:code lineEnd:10 lineStart:8 package:demo parentId:69de7ceac37024b32127b2da section:Pay sectionPath:Pay seq:2 source:sample.go tokens:9]`
  ~~~text
func Pay() bool {
  	return false
  }
  ~~~

## sample.csv（1 块）

- **#1** type=`table` tokens=19 atomic=true path=`csv` line=2-3 page=0-0 parent=`f7e6c9305c4466429b91c68d`
  - metadata: `map[contentType:table header:| 场景 | 规则 | lineEnd:3 lineStart:2 parentId:f7e6c9305c4466429b91c68d section:csv sectionPath:csv seq:1 sheet:csv source:sample.csv tokens:19]`
  ~~~text
| 场景 | 规则 |
  | --- | --- |
  | 未学习 | 可退 |
  | 已学习 | 按比例退 |
  ~~~

## sample.json（1 块）

- **#1** type=`json` tokens=22 atomic=false path=`$` line=0-0 page=0-0 parent=`38724673fb49e75d20103683`
  - metadata: `map[contentType:json keyPath:$ parentId:38724673fb49e75d20103683 section:$ sectionPath:$ seq:1 source:sample.json tokens:22]`
  ~~~text
键路径: $
  {"course":{"id":1,"name":"Go 微服务"},"list":[1,2,3,4,5],"tags":["Go","Java"]}
  ~~~

## sample.yaml（3 块）

- **#1** type=`yaml` tokens=7 atomic=false path=`name` line=1-1 page=0-0 parent=`3da13d5c198c97a2664546cd`
  - metadata: `map[contentType:yaml keyPath:$.name lineEnd:1 lineStart:1 parentId:3da13d5c198c97a2664546cd section:name sectionPath:name seq:1 source:sample.yaml tokens:7]`
  ~~~text
name:
  name: 天机学堂
  ~~~
- **#2** type=`yaml` tokens=7 atomic=false path=`version` line=2-2 page=0-0 parent=`13189464161a197902472f8f`
  - metadata: `map[contentType:yaml keyPath:$.version lineEnd:2 lineStart:2 parentId:13189464161a197902472f8f section:version sectionPath:version seq:2 source:sample.yaml tokens:7]`
  ~~~text
version:
  version: 1.0
  ~~~
- **#3** type=`yaml` tokens=13 atomic=false path=`server` line=3-6 page=0-0 parent=`657ccace5ebffef9e3b6cc02`
  - metadata: `map[contentType:yaml keyPath:$.server lineEnd:6 lineStart:3 parentId:657ccace5ebffef9e3b6cc02 section:server sectionPath:server seq:3 source:sample.yaml tokens:13]`
  ~~~text
server:
  server:
    port: 8094
    host: localhost
  ~~~

## sample.docx（2 块）

- **#1** type=`paragraph` tokens=9 atomic=false path=`第一章` line=2-2 page=0-0 parent=`a82dd71a6265b610517b0cfe`
  - metadata: `map[contentType:paragraph lineEnd:2 lineStart:2 parentId:a82dd71a6265b610517b0cfe section:第一章 sectionPath:第一章 seq:1 source:sample.docx tokens:9]`
  ~~~text
# 第一章
  
  这是正文。
  ~~~
- **#2** type=`table` tokens=7 atomic=true path=`第一章` line=3-3 page=0-0 parent=`a82dd71a6265b610517b0cfe`
  - metadata: `map[contentType:table lineEnd:3 lineStart:3 parentId:a82dd71a6265b610517b0cfe section:第一章 sectionPath:第一章 seq:2 source:sample.docx tokens:7]`
  ~~~text
# 第一章
  
  | A | B |
  ~~~

## sample.xlsx（1 块）

- **#1** type=`table` tokens=6 atomic=true path=`课程` line=2-2 page=0-0 parent=`785dee112621c7a925141d62`
  - metadata: `map[contentType:table header:| id | name | lineEnd:2 lineStart:2 parentId:785dee112621c7a925141d62 section:课程 sectionPath:课程 seq:1 sheet:课程 source:sample.xlsx tokens:6]`
  ~~~text
| id | name |
  | --- | --- |
  | 1 | Go |
  ~~~

## sample.pdf（1 块）

- **#1** type=`pdf` tokens=23 atomic=true path=`` line=0-0 page=0-0 parent=`80a50e76aff7500bbc3af4ce`
  - metadata: `map[contentType:pdf needsOcr:true parentId:80a50e76aff7500bbc3af4ce seq:1 source:sample.pdf tokens:23]`
  ~~~text
[PDF 无可抽取文本层，已按整篇占位并标记需要 OCR] sample.pdf
  ~~~

