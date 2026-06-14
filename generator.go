package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"human_ex_profile_manager/internal/db"
	"math/rand"
	"strings"
)

// GenerateIdentity creates a statistically consistent but unique fingerprint based on the profileID.
// In production, this would sample from a pool of real user fingerprints.
func GenerateIdentity(profileID string) *db.Fingerprint {
	// Seed PRNG with the profile ID to ensure deterministic regeneration if needed
	hash := sha256.Sum256([]byte(profileID))
	seed := int64(hash[0]) | int64(hash[1])<<8 | int64(hash[2])<<16 | int64(hash[3])<<24
	r := rand.New(rand.NewSource(seed))

	resolutions := []struct{ w, h int }{
		{1920, 1080}, {1366, 768}, {1536, 864}, {1440, 900}, {2560, 1440},
	}
	res := resolutions[r.Intn(len(resolutions))]

	gpus := []struct{ vendor, renderer string }{
		{"Google Inc. (NVIDIA)", "ANGLE (NVIDIA, NVIDIA GeForce RTX 3060 Direct3D11 vs_5_0 ps_5_0, D3D11)"},
		{"Google Inc. (AMD)", "ANGLE (AMD, AMD Radeon Graphics Direct3D11 vs_5_0 ps_5_0, D3D11)"},
		{"Google Inc. (Intel)", "ANGLE (Intel, Intel(R) Iris(R) Xe Graphics Direct3D11 vs_5_0 ps_5_0, D3D11)"},
	}
	gpu := gpus[r.Intn(len(gpus))]

	// Generate hardware noise seeds
	canvasNoiseBytes := make([]byte, 16)
	r.Read(canvasNoiseBytes)

	audioNoiseBytes := make([]byte, 16)
	r.Read(audioNoiseBytes)

	return &db.Fingerprint{
		ProfileID:     profileID,
		UserAgent:     fmt.Sprintf("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"),
		ScreenWidth:   res.w,
		ScreenHeight:  res.h,
		Timezone:      "America/New_York", // Usually aligned with proxy
		Language:      "en-US,en;q=0.9",
		WebGLVendor:   gpu.vendor,
		WebGLRenderer: gpu.renderer,
		CanvasNoise:   hex.EncodeToString(canvasNoiseBytes),
		AudioNoise:    hex.EncodeToString(audioNoiseBytes),
		WebRTCPolicy:  "disable_non_proxied_udp",
	}
}

// AlignWithProxy updates the fingerprint timezone and locale based on the assigned proxy IP
func AlignWithProxy(fp *db.Fingerprint, proxyIP string) {
	// Call to external IP-API to fetch proxy geolocation
	// fp.Timezone = api.Timezone
	// fp.Language = api.Language
}
