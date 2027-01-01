package api

import (
	"fmt"
	"net/http"

	"hands/device"
	"hands/internal/web"
)

// handleGetSensors 获取所有传感器数据
func (s *Server) handleGetSensors(w http.ResponseWriter, r *http.Request) {
	deviceId := r.PathValue("deviceId")

	// 获取设备
	dev, err := s.deviceManager.GetDevice(deviceId)
	if err != nil {
		web.JSON(w, http.StatusNotFound, ApiResponse{
			Status: "error",
			Error:  fmt.Sprintf("设备 %s 不存在", deviceId),
		})
		return
	}

	sensorData, err := dev.ReadSensorData()
	if err != nil {
		web.JSON(w, http.StatusInternalServerError, ApiResponse{
			Status: "error",
			Error:  fmt.Sprintf("读取传感器数据失败：%v", err),
		})
	}

	web.JSON(w, http.StatusOK, ApiResponse{
		Status: "success",
		Data:   sensorData.Values(),
	})
}

// handleGetDeviceStatus 获取设备状态
func (s *Server) handleGetDeviceStatus(w http.ResponseWriter, r *http.Request) {
	deviceId := r.PathValue("deviceId")

	// 获取设备
	dev, err := s.deviceManager.GetDevice(deviceId)
	if err != nil {
		web.JSON(w, http.StatusNotFound, ApiResponse{
			Status: "error",
			Error:  fmt.Sprintf("设备 %s 不存在", deviceId),
		})
		return
	}

	// 获取设备状态
	status, err := dev.GetStatus()
	if err != nil {
		web.JSON(w, http.StatusInternalServerError, ApiResponse{
			Status: "error",
			Error:  fmt.Sprintf("获取设备状态失败：%v", err),
		})
		return
	}

	// 获取动画引擎状态
	animEngine := dev.GetAnimationEngine()
	animationStatus := map[string]any{
		"isRunning": animEngine.IsRunning(),
	}

	// 获取传感器组件数量
	sensorComponents := dev.GetComponents(device.SensorComponent)

	// 构建详细的设备状态响应
	deviceInfo := DeviceInfo{
		ID:       dev.GetID(),
		Model:    dev.GetModel(),
		HandType: dev.GetHandType().String(),
		Status:   status,
	}

	// 扩展状态信息
	extendedStatus := map[string]any{
		"device":      deviceInfo,
		"animation":   animationStatus,
		"sensorCount": len(sensorComponents),
		"lastUpdate":  status.LastUpdate,
	}

	web.JSON(w, http.StatusOK, ApiResponse{
		Status: "success",
		Data:   extendedStatus,
	})
}
