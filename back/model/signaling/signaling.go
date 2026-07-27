package signaling

import (
	"voice-agent-6/model/asr"
	"voice-agent-6/model/tts"
)

type OfferEvent struct {
	RobotAssistantId int    `json:"robotAssistantId"`
	SessionId        int    `json:"sessionId"`
	Type             string `json:"type"`
	SDP              string `json:"SDP"`
}

type AnswerEvent struct {
	Event string `json:"event"`
	SDP   string `json:"sdp"`
}

type InviteCommand struct {
	Command string       `json:"command"`
	Option  InviteOption `json:"option"`
}

type InterruptCommand struct {
	Command string `json:"command"`
}

type HangupCommand struct {
	Command string `json:"command"`
	Reason  string `json:"reason,omitempty"`
}

type ClientOption struct {
	Endpoint     string
	InviteOption InviteOption
}

type InviteOption struct {
	Denoise          bool           `json:"denoise,omitempty"`
	Offer            string         `json:"offer,omitempty"`
	ASR              *asr.ASROption `json:"asr,omitempty"`
	TTS              *tts.TTSOption `json:"tts,omitempty"`
	HandshakeTimeout string         `json:"handshakeTimeout,omitempty"`
}
