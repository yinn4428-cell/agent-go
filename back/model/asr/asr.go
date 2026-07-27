package asr

type AsrFinalEvent struct {
	TrackID   string  `json:"trackId"`
	Timestamp uint64  `json:"timestamp"`
	Index     uint32  `json:"index"`
	StartTime *uint64 `json:"startTime,omitempty"`
	EndTime   *uint64 `json:"endTime,omitempty"`
	Text      string  `json:"text"`
}

type ASROption struct {
	Provider   string            `json:"provider,omitempty" comment:"asr provider, tencent|aliyun"`
	Model      string            `json:"model,omitempty"`
	Language   string            `json:"language,omitempty"`
	AppID      string            `json:"appId,omitempty"`
	SecretID   string            `json:"secretId,omitempty"`
	SecretKey  string            `json:"secretKey,omitempty"`
	ModelType  string            `json:"modelType,omitempty"`
	BufferSize int               `json:"bufferSize,omitempty"`
	SampleRate uint32            `json:"sampleRate,omitempty"`
	Endpoint   string            `json:"endpoint,omitempty"`
	Extra      map[string]string `json:"extra,omitempty"`
}
