package tts

type TtsCommand struct {
	Command     string     `json:"command"`
	Text        string     `json:"text"`
	Speaker     string     `json:"speaker,omitempty"`
	Speed       float32    `json:"speed,omitempty"`
	PlayID      string     `json:"playId,omitempty"`
	AutoHangup  bool       `json:"autoHangup,omitempty"`
	Streaming   bool       `json:"streaming,omitempty"`
	EndOfStream bool       `json:"endOfStream,omitempty"`
	Option      *TTSOption `json:"option,omitempty"`
}

type TTSOption struct {
	Samplerate int32             `json:"samplerate,omitempty" comment:"tts samplerate, 16000|48000"`
	Provider   string            `json:"provider,omitempty" comment:"tts provider, tencent|aliyun"`
	Speed      float32           `json:"speed,omitempty"`
	AppID      string            `json:"appId,omitempty"`
	SecretID   string            `json:"secretId,omitempty"`
	SecretKey  string            `json:"secretKey,omitempty"`
	Volume     int32             `json:"volume,omitempty"`
	Speaker    string            `json:"speaker,omitempty"`
	Codec      string            `json:"codec,omitempty"`
	Subtitle   bool              `json:"subtitle,omitempty"`
	Emotion    string            `json:"emotion,omitempty"`
	Endpoint   string            `json:"endpoint,omitempty"`
	Extra      map[string]string `json:"extra,omitempty"`
}
