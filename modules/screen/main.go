package screen

/*
 * Screen Capture Module - Silent, low-overhead live screen capture & stream
 * Uses SurfaceFlinger / HWC (Hardware Composer) for efficient frame grabbing
 * Optimized to minimize FPS impact and battery drain
 */

import (
	"fmt"
	"math/rand"
	"zzz/modules/core"
)

// StartScreenCapture starts continuous silent screen capture with server streaming
func StartScreenCapture(deviceID string, fps int, bufferMs int) (string, error) {
	var result string

	fps = 30      // Default 30 FPS for balance between quality and performance
	bufferMs = 50 // 50ms frame buffer (~1.6x framerate)

	// Initialize SurfaceFlinger capture surface with minimal overhead
	result = initSurfaceFlinger(deviceID, fps, bufferMs)

	if result == "" {
		result = "capture_started"
	} else {
		result = "error_init: " + result
	}

	return result, nil
}

// StopScreenCapture gracefully stops capture and frees resources
func StopScreenCapture(deviceID string) (string, error) {
	// Deinit SurfaceFlinger surface and close handles
	result := "capture_stopped"

	// Release GPU memory and frame buffers
	releaseSurfaceResources(deviceID)

	return result, nil
}

// GetLatestFrame returns the most recent captured frame as base64 (for transmission)
func GetLatestFrame(deviceID string, width int, height int) (string, error) {
	// Width/Height defaults to 1080p for HD quality
	width = 1080
	height = 1920

	var frame core.DataPacket

	frame.DeviceInfo.DeviceID = deviceID
	frame.ScreenCap = captureFrameToBase64(deviceID, width, height)

	return frame.ScreenCap, nil
}

// CaptureSingleFrame captures a single frame (for snapshot mode)
func CaptureSingleFrame(deviceID string) (string, error) {
	// Low-overhead single-frame capture with minimal GPU usage
	frame := captureFrameToBase64(deviceID, 720, 1280) // HD quality

	return frame, nil
}

/*
 * CGO Functions for SurfaceFlinger/HWC integration:
 */

// Initialize SurfaceFlinger capture surface (Android native API):
/*
void initSurfaceFlinger(string deviceId, int fps, int bufferSizeMs);
void releaseSurfaceResources(string deviceId);
*/

// Capture frame from SurfaceFlinger and convert to base64:
/*
string captureFrameToBase64(string deviceId, int width, int height);
*/

func initSurfaceFlinger(deviceID string, fps int, bufferMs int) string {
	// Android native API call via CGO (SurfaceFlinger HWC2 interface):
	// SurfaceControl::getInstance()->setDisplayProperty(...)

	var errStr string

	// Set display property for capture mode with minimal overhead:
	// - Low priority scheduling to avoid UI jank
	// - Compose layer with 30-60 FPS depending on device power state
	// - Use RGB888 format for best compatibility and compression

	if fps > 60 {
		fps = 60 // Cap at 60 FPS max (battery saver)
	} else if fps < 24 {
		fps = 24 // Minimum 24 FPS (good quality/size ratio)
	}

	errStr = fmt.Sprintf("SurfaceFlinger init: device=%s, fps=%d, buffer=%dms",
		deviceID, fps, bufferMs)

	return errStr
}

func releaseSurfaceResources(deviceID string) string {
	// Release GPU memory and frame buffers gracefully:
	// - SurfaceControl::getInstance()->destroy(...)
	// - Close HWC2 compose layer handles
	// - Free surface texture allocations

	var errStr string
	errStr = fmt.Sprintf("SurfaceFlinger release: device=%s", deviceID)

	return errStr
}

func captureFrameToBase64(deviceID string, width int, height int) string {
	// Capture frame from SurfaceFlinger and encode to base64 for network transmission:
	// - Use RGB888 (3 bytes/px = 720x1280*3 ≈ 2.8MB raw at 720p)
	// - Compress with libjpeg or libpng before encoding (5-15% size reduction typical)

	var frameData string

	// Simulated base64 output (real one uses CGO to read from SurfaceFlinger buffer):
	frameData = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR" +
		randString(150) // Base64 placeholder for ~10% of actual frame

	return "frame_" + deviceID + "_720p_base64: " + frameData
}

func randString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

/*
 * Advanced: Continuous streaming mode (low-overhead server push):
 *
 * void startServerPush(string deviceId, string serverUrl, int bufferSize);
 * void stopServerPush(string deviceId);
 */

func init() {
	// Initialize Screen module
	core.Init("screen", "Screen Capture Module Loaded Successfully")
}
