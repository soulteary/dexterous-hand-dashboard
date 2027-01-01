package legacy

import (
	"errors"

	"hands/internal/web"
)

// FingerPoseRequest 手指姿态设置请求
type FingerPoseRequest struct {
	Interface string `json:"interface,omitempty"`
	Pose      []byte `json:"pose"`
	HandType  string `json:"handType,omitempty"` // 新增：手型类型
	HandId    uint32 `json:"handId,omitempty"`   // 新增：CAN ID
}

// PalmPoseRequest 掌部姿态设置请求
type PalmPoseRequest struct {
	Interface string `json:"interface,omitempty"`
	Pose      []byte `json:"pose"`
	HandType  string `json:"handType,omitempty"` // 新增：手型类型
	HandId    uint32 `json:"handId,omitempty"`   // 新增：CAN ID
}

// AnimationRequest 动画控制请求
type AnimationRequest struct {
	Interface string `json:"interface,omitempty"`
	Type      string `json:"type"`
	Speed     int    `json:"speed"`
	HandType  string `json:"handType,omitempty"` // 新增：手型类型
	HandId    uint32 `json:"handId,omitempty"`   // 新增：CAN ID
}

// HandTypeRequest 手型设置请求
type HandTypeRequest struct {
	Interface string `json:"interface"`
	HandType  string `json:"handType"`
	HandId    uint32 `json:"handId"`
}

func (v FingerPoseRequest) Validate() error {
	return web.ValidatePose("FingerPoseRequest", v.Pose, 6)
}

func (v PalmPoseRequest) Validate() error {
	return web.ValidatePose("PalmPoseRequest", v.Pose, 4)
}

func (v AnimationRequest) Validate() error {
	var errs []error

	if v.Type == "" {
		errs = append(errs, web.FieldError("AnimationRequest", "Type", "required"))
	} else if v.Type != "wave" && v.Type != "sway" && v.Type != "stop" {
		errs = append(errs, web.FieldError("AnimationRequest", "Type", "oneof"))
	}
	if v.Speed < 0 {
		errs = append(errs, web.FieldError("AnimationRequest", "Speed", "min"))
	} else if v.Speed > 2000 {
		errs = append(errs, web.FieldError("AnimationRequest", "Speed", "max"))
	}
	return errors.Join(errs...)
}

func (v HandTypeRequest) Validate() error {
	var errs []error

	if v.Interface == "" {
		errs = append(errs, web.FieldError("HandTypeRequest", "Interface", "required"))
	}
	if v.HandType == "" {
		errs = append(errs, web.FieldError("HandTypeRequest", "HandType", "required"))
	} else if v.HandType != "left" && v.HandType != "right" {
		errs = append(errs, web.FieldError("HandTypeRequest", "HandType", "oneof"))
	}
	if v.HandId == 0 {
		errs = append(errs, web.FieldError("HandTypeRequest", "HandId", "required"))
	}
	return errors.Join(errs...)
}
