# voice-agent

### 在本地创建数据库
1. 在config.yaml中配置root和password
2. 在本地数据空新建数据库database：voice_agent
3. 表自动创建

### 配置自己的ASR和TTS
 在core包下面的callOption.go的文件下修改ASR和TTS的配置填入自己的id和key

### 配置大模型
 在项目的config文件中配置llm大模型的配置，填入自己的准备的大模型model、api_key和endpoint

### 启动
1. `go mod tidy`
2. `go run main.go`