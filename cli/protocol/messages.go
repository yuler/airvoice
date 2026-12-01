package protocol

import "encoding/json"

type Inbound struct {
	Type      string   `json:"type"`
	Device    string   `json:"device,omitempty"`
	App       string   `json:"app,omitempty"`
	ID        string   `json:"id,omitempty"`
	Content   string   `json:"content,omitempty"`
	Key       string   `json:"key,omitempty"`
	Modifiers []string `json:"modifiers,omitempty"`
	TS        int64    `json:"ts,omitempty"`
}

const (
	ErrCodeAccessibilityPermission = "accessibility_permission"
	ErrCodeQueueFull               = "queue_full"
	ErrCodePasterUnavailable       = "paster_unavailable"
	ErrCodeInvalidKey              = "invalid_key"
)

type Outbound struct {
	Type         string   `json:"type"`
	Host         string   `json:"host,omitempty"`
	Version      string   `json:"version,omitempty"`
	OS           string   `json:"os,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	ID           string   `json:"id,omitempty"`
	OK           bool     `json:"ok,omitempty"`
	Code         string   `json:"code,omitempty"`
	Message      string   `json:"message,omitempty"`
	TS           int64    `json:"ts,omitempty"`
}

func ParseInbound(data []byte) (Inbound, error) {
	var m Inbound
	return m, json.Unmarshal(data, &m)
}

func (o Outbound) Bytes() ([]byte, error) { return json.Marshal(o) }
