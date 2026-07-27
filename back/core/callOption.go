package core

import (
	"github.com/sirupsen/logrus"
	"net/url"
	"os"
	"voice-agent-6/model/asr"
	"voice-agent-6/model/signaling"
	"voice-agent-6/model/tts"
)

func OptionInit() signaling.ClientOption {
	var endpoint string = "ws://175.27.250.177:8080"
	var speaker string = "601003"
	var ttsProvider string = "tencent"
	var asrProvider string = "tencent"
	var asrEndpoint string = "asr.tencentcloudapi.com"
	var asrAppID string = "1371317946"
	var asrSecretID string = "your-asr-secret-id"
	var asrSecretKey string = "your-asr-secret-key"
	var asrModelType string = "16k_zh"
	var ttsEndpoint string = "tts.tencentcloudapi.com"
	var ttsAppID string = "1325558771"
	var ttsSecretID string = "your-tts-secret-id"
	var ttsSecretKey string = "your-tts-secret-key"
	u, err := url.Parse(endpoint)
	if err != nil {
		logrus.Printf("Faigled to parse endpoint: %v", err)
		os.Exit(1)
	}
	endpointHost := u.Host
	//endpointSecurity := strings.ToLower(u.Scheme) == "wss"
	option := signaling.ClientOption{
		Endpoint: endpointHost,
	}

	//RustPBX 客户端配置一次完整的通话参数
	inviteOption := signaling.InviteOption{
		Denoise: true,
		ASR: &asr.ASROption{
			Provider:  asrProvider,
			Endpoint:  asrEndpoint,
			AppID:     asrAppID,
			SecretID:  asrSecretID,
			SecretKey: asrSecretKey,
			ModelType: asrModelType,
		},
		TTS: &tts.TTSOption{
			Provider:  ttsProvider,
			Speaker:   speaker,
			Endpoint:  ttsEndpoint,
			AppID:     ttsAppID,
			SecretID:  ttsSecretID,
			SecretKey: ttsSecretKey,
		},
	}
	option.InviteOption = inviteOption
	return option
}
